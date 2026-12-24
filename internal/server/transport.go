package server

import (
	"net/http"

	"github.com/giantswarm/mcp-oauth/handler"
	"github.com/giantswarm/mcp-toolkit/httpx"
	"github.com/giantswarm/mcp-toolkit/telemetry/tracing"
	mcpsrv "github.com/mark3labs/mcp-go/server"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

// Transport constants. mcp-go does not export these.
const (
	TransportStdio          = "stdio"
	TransportSSE            = "sse"
	TransportStreamableHTTP = "streamable-http"
)

// MaxBodyBytes bounds a request body. mcp-go reads a POST body whole before
// validating it (CVE-2026-108859); the bound keeps that read small.
const MaxBodyBytes = 1 << 20

// BuildMCPMux wires the OAuth flow + discovery routes (when auth != nil) and
// the transport-specific MCP handler, then wraps the result in otelhttp so
// inbound W3C traceparents become server spans. Every request body is bounded
// at MaxBodyBytes, and the MCP endpoints refuse cross-origin browser requests
// (httpx.ProtectOrigin, the specification's DNS rebinding protection). The
// streamable-HTTP endpoint is stateless: every request stands alone, so any
// replica can answer it. origins (httpx.OriginPolicyFromEnv) names the hosts a
// proxy forwards and the browser origins to trust; its hosts also go to
// mcp-go's own DNS rebinding check. transport must be SSE or streamable-HTTP —
// stdio servers do not have an HTTP mux.
func BuildMCPMux(transport string, mcp *mcpsrv.MCPServer, auth *Auth, origins httpx.OriginPolicy) (http.Handler, error) {
	mux := http.NewServeMux()
	protect := func(h http.Handler) (http.Handler, error) {
		return httpx.ProtectOriginWith(gateWithAuth(auth, h), origins)
	}

	if auth != nil {
		resourcePath := "/mcp"
		if transport == TransportSSE {
			resourcePath = "/sse"
		}
		auth.Handler.RegisterOAuthRoutes(mux, handler.OAuthRoutesOptions{
			MCPPath:         resourcePath,
			IncludeMetadata: true,
		})
	}

	switch transport {
	case TransportStreamableHTTP:
		h := mcpsrv.NewStreamableHTTPServer(
			mcp,
			mcpsrv.WithEndpointPath("/mcp"),
			mcpsrv.WithStateLess(true),
			mcpsrv.WithAllowedHosts(origins.AllowedHosts...),
			mcpsrv.WithHTTPContextFunc(PromoteOAuthCaller),
		)
		protected, err := protect(h)
		if err != nil {
			return nil, err
		}
		mux.Handle("/mcp", protected)
	case TransportSSE:
		h := mcpsrv.NewSSEServer(
			mcp,
			mcpsrv.WithSSEEndpoint("/sse"),
			mcpsrv.WithMessageEndpoint("/message"),
			mcpsrv.WithSSEAllowedHosts(origins.AllowedHosts...),
			mcpsrv.WithSSEContextFunc(PromoteOAuthCaller),
		)
		protected, err := protect(h)
		if err != nil {
			return nil, err
		}
		mux.Handle("/sse", protected)
		mux.Handle("/message", protected)
	}

	return tracing.HTTPHandler(http.MaxBytesHandler(mux, MaxBodyBytes), "mcp",
		otelhttp.WithSpanNameFormatter(func(_ string, r *http.Request) string {
			return r.Method + " " + r.URL.Path
		}),
	), nil
}

// gateWithAuth wraps h with mcp-oauth's ValidateToken middleware when auth
// is non-nil; otherwise returns h unchanged.
func gateWithAuth(auth *Auth, h http.Handler) http.Handler {
	if auth == nil {
		return h
	}
	return auth.Handler.ValidateToken(h)
}
