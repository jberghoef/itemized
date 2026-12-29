package api

import (
	"net/http"
	"strings"

	"itemized/internal/auth"
)

// registerMCPRoutes adds the MCP, OAuth and SSO-linking routes. public is the
// outer mux; authed is the table behind requireAuthMiddleware.
func (s *Server) registerMCPRoutes(public, authed *http.ServeMux) {
	// OAuth 2.1 authorization server for MCP clients
	public.HandleFunc("GET /.well-known/", s.handleOAuthWellKnown)
	public.HandleFunc("GET /oauth/authorize", s.handleOAuthAuthorize)
	public.HandleFunc("POST /oauth/token", s.handleOAuthToken)
	public.HandleFunc("POST /oauth/revoke", s.handleOAuthRevoke)
	public.HandleFunc("GET /oauth/consent", s.handleOAuthConsentPage)
	public.HandleFunc("POST /oauth/approve", s.handleOAuthApprove)
	public.HandleFunc("POST /oauth/deny", s.handleOAuthDeny)
	public.HandleFunc("POST /oauth/consent", s.handleOAuthConsentDecision)

	// MCP server endpoint (streamable HTTP), behind the same auth middleware.
	if s.MCPHandler != nil {
		public.Handle("/mcp", s.requireAuthMiddleware(s.MCPHandler))
	}

	authed.HandleFunc("POST /api/auth/oidc/link", s.handleOIDCLink)
	authed.HandleFunc("GET /api/oauth/consent", s.handleOAuthConsentDetails)

	// OAuth client management (browser sessions only; enforced by the handlers).
	authed.HandleFunc("GET /api/oauth/clients", s.handleListOAuthClients)
	authed.HandleFunc("POST /api/oauth/clients", s.handleCreateOAuthClient)
	authed.HandleFunc("DELETE /api/oauth/clients/{id}", s.handleDeleteOAuthClient)
	authed.Handle("GET /api/admin/oauth/clients", auth.RequireAdmin(http.HandlerFunc(s.handleAdminListOAuthClients)))
	authed.Handle("DELETE /api/admin/oauth/clients/{id}", auth.RequireAdmin(http.HandlerFunc(s.handleAdminDeleteOAuthClient)))
}

// consentCSP is the SPA policy with framing of the consent screen forbidden.
var consentCSP = strings.Replace(spaContentSecurityPolicy, "frame-ancestors 'self'", "frame-ancestors 'none'", 1)
