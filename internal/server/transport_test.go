package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/giantswarm/mcp-toolkit/httpx"
	mcpsrv "github.com/mark3labs/mcp-go/server"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func mustBuildMCPMux(t *testing.T, auth *Auth, origins httpx.OriginPolicy) http.Handler {
	t.Helper()
	handler, err := BuildMCPMux(TransportStreamableHTTP, mcpsrv.NewMCPServer("test", "0"), auth, origins)
	require.NoError(t, err)
	return handler
}

// A body beyond the bound is refused, and the endpoint keeps answering.
func TestMCPBodyIsBounded(t *testing.T) {
	ts := httptest.NewServer(mustBuildMCPMux(t, nil, httpx.OriginPolicy{}))
	defer ts.Close()
	post := func(body string) int {
		req, err := http.NewRequest(http.MethodPost, ts.URL+"/mcp", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		return resp.StatusCode
	}

	big := `{"jsonrpc":"2.0","id":1,"method":"ping","params":{"pad":"` + strings.Repeat("x", MaxBodyBytes) + `"}}`
	if got := post(big); got < 400 {
		t.Errorf("oversized body: status %d, want an error", got)
	}
	if got := post(`{"jsonrpc":"2.0","id":2,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"t","version":"0"}}}`); got != http.StatusOK {
		t.Errorf("initialize: status %d, want 200", got)
	}
}

func postInitialize(t *testing.T, url string, header http.Header) *http.Response {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, url+"/mcp",
		strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"t","version":"0"}}}`))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	for name, values := range header {
		req.Header[name] = values
	}
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	t.Cleanup(func() { _ = resp.Body.Close() })
	return resp
}

// The streamable-HTTP endpoint keeps no session: initialize hands out no
// Mcp-Session-Id, so any replica answers the next request.
func TestStreamableHTTPIsStateless(t *testing.T) {
	ts := httptest.NewServer(mustBuildMCPMux(t, nil, httpx.OriginPolicy{}))
	defer ts.Close()

	resp := postInitialize(t, ts.URL, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Empty(t, resp.Header.Get("Mcp-Session-Id"))
}

// A browser on another origin is refused; a client without browser headers
// and a same-origin request are served.
func TestMCPRefusesCrossOriginRequests(t *testing.T) {
	ts := httptest.NewServer(mustBuildMCPMux(t, nil, httpx.OriginPolicy{}))
	defer ts.Close()

	for _, testCase := range []struct {
		name   string
		header http.Header
		want   int
	}{
		{name: "no browser headers", want: http.StatusOK},
		{name: "same origin", header: http.Header{"Origin": {ts.URL}}, want: http.StatusOK},
		{name: "other origin", header: http.Header{"Origin": {"https://attacker.example"}}, want: http.StatusForbidden},
		{name: "cross-site fetch", header: http.Header{"Sec-Fetch-Site": {"cross-site"}}, want: http.StatusForbidden},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			require.Equal(t, testCase.want, postInitialize(t, ts.URL, testCase.header).StatusCode)
		})
	}
}

// A proxy in the same pod forwards to the loopback listener with the public
// Host: refused until MCP_ALLOWED_HOSTS lists it, by the origin check and by
// mcp-go's own DNS rebinding check alike.
func TestMCPAllowedHostsBehindLoopbackProxy(t *testing.T) {
	const publicHost = "mcp.example.test"
	header := http.Header{}
	for _, testCase := range []struct {
		name    string
		origins httpx.OriginPolicy
		want    int
	}{
		{name: "not listed", want: http.StatusForbidden},
		{name: "listed", origins: httpx.OriginPolicy{AllowedHosts: []string{publicHost}}, want: http.StatusOK},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			ts := httptest.NewServer(mustBuildMCPMux(t, nil, testCase.origins))
			defer ts.Close()
			req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, ts.URL+"/mcp",
				strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"t","version":"0"}}}`))
			require.NoError(t, err)
			req.Host = publicHost
			req.Header = header.Clone()
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Accept", "application/json, text/event-stream")
			resp, err := http.DefaultClient.Do(req)
			require.NoError(t, err)
			require.NoError(t, resp.Body.Close())
			require.Equal(t, testCase.want, resp.StatusCode)
		})
	}
}

// A browser application on a trusted origin is served; others are refused.
func TestMCPTrustedOrigins(t *testing.T) {
	ts := httptest.NewServer(mustBuildMCPMux(t, nil, httpx.OriginPolicy{TrustedOrigins: []string{"https://portal.example.test"}}))
	defer ts.Close()
	require.Equal(t, http.StatusOK, postInitialize(t, ts.URL, http.Header{"Origin": {"https://portal.example.test"}}).StatusCode)
	require.Equal(t, http.StatusForbidden, postInitialize(t, ts.URL, http.Header{"Origin": {"https://attacker.example.test"}}).StatusCode)
}

func TestMCPRefusesInvalidOriginPolicy(t *testing.T) {
	_, err := BuildMCPMux(TransportStreamableHTTP, mcpsrv.NewMCPServer("test", "0"), nil, httpx.OriginPolicy{TrustedOrigins: []string{"portal.example.test"}})
	require.Error(t, err)
}

func TestSignInCallbackSpanHidesTheCodeAndState(t *testing.T) {
	exporter := tracetest.NewInMemoryExporter()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
	previous := otel.GetTracerProvider()
	otel.SetTracerProvider(provider)
	t.Cleanup(func() { otel.SetTracerProvider(previous) })

	req := httptest.NewRequest(http.MethodGet, "/oauth/callback?code=one-time-code&state=sealed-state&iss=dex", nil)
	mustBuildMCPMux(t, nil, httpx.OriginPolicy{}).ServeHTTP(httptest.NewRecorder(), req)

	spans := exporter.GetSpans()
	require.Len(t, spans, 1)
	require.Equal(t, "GET /oauth/callback", spans[0].Name)
	require.Contains(t, spans[0].Attributes, attribute.String("url.query", "code=REDACTED&state=REDACTED&iss=dex"))
}
