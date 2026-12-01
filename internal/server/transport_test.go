package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	mcpsrv "github.com/mark3labs/mcp-go/server"
	"github.com/stretchr/testify/require"
)

// A body beyond the bound is refused, and the endpoint keeps answering.
func TestMCPBodyIsBounded(t *testing.T) {
	ts := httptest.NewServer(BuildMCPMux(TransportStreamableHTTP, mcpsrv.NewMCPServer("test", "0"), nil))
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
	ts := httptest.NewServer(BuildMCPMux(TransportStreamableHTTP, mcpsrv.NewMCPServer("test", "0"), nil))
	defer ts.Close()

	resp := postInitialize(t, ts.URL, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Empty(t, resp.Header.Get("Mcp-Session-Id"))
}

// A browser on another origin is refused; a client without browser headers
// and a same-origin request are served.
func TestMCPRefusesCrossOriginRequests(t *testing.T) {
	ts := httptest.NewServer(BuildMCPMux(TransportStreamableHTTP, mcpsrv.NewMCPServer("test", "0"), nil))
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
