package server

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/giantswarm/mcp-oauth/handler"
	"github.com/giantswarm/mcp-oauth/oauthconfig"
	"github.com/giantswarm/mcp-oauth/providers"
	oauthserver "github.com/giantswarm/mcp-oauth/server"
)

// Auth bundles the mcp-oauth Server + Handler with their teardown. nil Auth
// means OAuth is disabled — callers branch on cfg.OAuthEnabled before
// constructing.
//
// The Handler / Server fields are exposed so a server author can reach for
// any mcp-oauth method we don't pre-wire (custom rate limiters, audit hooks,
// session handlers, etc.) without forking this package.
type Auth struct {
	Server  *oauthserver.Server
	Handler *handler.Handler
	close   func(context.Context) error
}

// NewAuth builds the OAuth resource server from the OAUTH_* environment
// variables that mcp-oauth's oauthconfig.SettingsFromEnv reads (provider,
// storage, encryption, trusted issuers) and returns an *Auth ready to mount
// on the MCP mux. See the README for the variables.
// OAUTH_ALLOW_PRIVATE_IP_JWKS is deprecated and has no effect.
func NewAuth(_ context.Context, logger *slog.Logger) (*Auth, error) {
	allowPrivate, err := AllowPrivateIPJWKSFromEnv()
	if err != nil {
		return nil, fmt.Errorf("oauth: %w", err)
	}
	if allowPrivate {
		logger.Warn(EnvAllowPrivateIPJWKS + " (Helm oauth.allowPrivateIPJWKS) has no effect and will be removed; the JWKS of the configured issuer host may resolve to a private address without it")
	}

	settings, err := oauthSettingsFromEnv()
	if err != nil {
		return nil, fmt.Errorf("oauth settings from env: %w", err)
	}
	settings.Logger = logger

	if settings.Valkey == nil && os.Getenv("KUBERNETES_SERVICE_HOST") != "" {
		logger.Warn("OAUTH_STORAGE_BACKEND=memory in a Kubernetes deployment — OAuth state is lost on pod restart and NOT shared across replicas; set OAUTH_STORAGE_BACKEND=valkey for production")
	}

	runtime, cleanup, err := oauthconfig.Setup(settings)
	if err != nil {
		return nil, fmt.Errorf("oauth: %w", err)
	}
	return &Auth{
		Server:  runtime.Server,
		Handler: runtime.Handler,
		close:   cleanup,
	}, nil
}

// Shutdown closes the storage backend.
func (a *Auth) Shutdown(ctx context.Context) error {
	if a == nil || a.close == nil {
		return nil
	}
	return a.close(ctx)
}

// PromoteOAuthCaller lifts the UserInfo attached by mcp-oauth's
// ValidateToken middleware onto the context mcp-go passes to tool handlers.
// Pass it to mcpsrv.WithHTTPContextFunc / WithSSEContextFunc so tool
// handlers can resolve the caller via CallerFromContext.
//
// This is the bridge between mcp-oauth's HTTP layer and mcp-go's tool
// handler context. If/when mcp-oauth ships an upstream bridge package,
// swap this function for a re-export.
func PromoteOAuthCaller(ctx context.Context, r *http.Request) context.Context {
	if ui, ok := handler.UserInfoFromContext(r.Context()); ok {
		return context.WithValue(ctx, callerKey{}, ui)
	}
	return ctx
}

// Caller is the identity tools see. Subject is the OIDC sub claim (stable,
// non-spoofable); Email is the human-facing handle. The raw UserInfo is
// available for advanced use.
type Caller struct {
	Subject string
	Email   string
	Groups  []string
	Raw     *providers.UserInfo
}

// Empty reports whether no identifying fields were set.
func (c Caller) Empty() bool { return c.Subject == "" && c.Email == "" }

// CallerFromContext extracts the caller from a tool handler's context.
// Returns (zero, false) when no caller is attached (e.g., stdio transport
// or pre-auth middleware).
func CallerFromContext(ctx context.Context) (Caller, bool) {
	ui, ok := ctx.Value(callerKey{}).(*providers.UserInfo)
	if !ok || ui == nil {
		return Caller{}, false
	}
	return Caller{
		Subject: ui.ID,
		Email:   ui.Email,
		Groups:  ui.Groups,
		Raw:     ui,
	}, true
}

// callerKey is unexported so external packages cannot overwrite the value.
type callerKey struct{}

// ContextWithCaller attaches a caller to ctx the same way PromoteOAuthCaller
// does, for tests and for code paths that run without the OAuth HTTP layer.
func ContextWithCaller(ctx context.Context, c Caller) context.Context {
	ui := c.Raw
	if ui == nil {
		ui = &providers.UserInfo{ID: c.Subject, Email: c.Email, Groups: c.Groups}
	}
	return context.WithValue(ctx, callerKey{}, ui)
}

// oauthSettingsFromEnv reads mcp-oauth's settings. Client ID Metadata
// Documents are on unless OAUTH_ENABLE_CLIENT_ID_METADATA_DOCUMENTS says
// otherwise: MCP clients register that way from revision 2025-11-25 on.
func oauthSettingsFromEnv() (oauthconfig.Settings, error) {
	settings, err := oauthconfig.SettingsFromEnv()
	if err != nil {
		return oauthconfig.Settings{}, err
	}
	if os.Getenv("OAUTH_ENABLE_CLIENT_ID_METADATA_DOCUMENTS") == "" {
		settings.Server.EnableClientIDMetadataDocuments = true
	}
	return settings, nil
}
