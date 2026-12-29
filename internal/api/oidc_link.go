package api

import (
	"errors"
	"log"
	"net/http"
	"os"
	"strings"

	"itemized/internal/auth"
	"itemized/internal/basepath"
)

// oidcForceActive is ForceActive with the OIDC_RECOVERY lockout override.
func (s *Server) oidcForceActive(cfg auth.OIDCConfig) bool {
	return cfg.ForceActive() && !strings.EqualFold(os.Getenv("OIDC_RECOVERY"), "true")
}

// handleOIDCLink starts linking the signed-in account to an identity. It asks
// for the password so that a stolen session cannot add a lasting way in.
func (s *Server) handleOIDCLink(w http.ResponseWriter, r *http.Request) {
	if s.isHomeAssistantMode() || s.DemoMode {
		writeError(w, http.StatusForbidden, "single sign-on linking is not available in this mode")
		return
	}
	sess := auth.SessionFromContext(r.Context())
	if sess == nil || sess.Kind != auth.SessionKindCookie || auth.IsAPITokenAuth(r.Context()) {
		writeError(w, http.StatusForbidden, "linking requires a browser session")
		return
	}
	cfg := s.oidcConfig(r.Context(), r)
	if !cfg.Enabled() {
		writeError(w, http.StatusNotFound, "oidc not configured")
		return
	}
	if s.LoginLimiter != nil && !s.LoginLimiter.Allow("ip:"+s.clientIP(r)) {
		writeError(w, http.StatusTooManyRequests, "too many attempts, please try again later")
		return
	}
	var req struct {
		CurrentPassword string `json:"current_password"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	u := auth.UserFromContext(r.Context())
	ok, err := s.Auth.VerifyPassword(r.Context(), u.ID, req.CurrentPassword)
	if err != nil {
		writeInternalError(w, "oidc link verify password", err)
		return
	}
	if !ok {
		writeError(w, http.StatusUnprocessableEntity, "current password is incorrect")
		return
	}
	authURL, err := s.OIDC.BeginLink(r.Context(), cfg, u.ID, "/settings")
	if err != nil {
		log.Printf("oidc begin link: %v", err)
		writeError(w, http.StatusBadGateway, "oidc provider unavailable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"url": authURL})
}

// completeOIDCLink finishes handleOIDCLink. The browser must still hold a
// session of the user who started it, so a forwarded callback URL does nothing.
func (s *Server) completeOIDCLink(w http.ResponseWriter, r *http.Request, res *auth.OIDCResult) {
	u, sess, err := s.Auth.ValidateToken(r.Context(), auth.ExtractToken(r))
	if err != nil || u == nil || sess == nil || sess.Kind != auth.SessionKindCookie || u.ID != res.LinkUserID {
		writeError(w, http.StatusForbidden, "sign in to the account you are linking and try again")
		return
	}
	err = s.Auth.LinkOIDC(r.Context(), u.ID, res.Issuer, res.Subject)
	if errors.Is(err, auth.ErrOIDCAlreadyLinked) {
		writeError(w, http.StatusConflict, "this identity is already linked to another account")
		return
	}
	if err != nil {
		writeInternalError(w, "oidc link", err)
		return
	}
	http.Redirect(w, r, basepath.Join(basepath.BasePathFromContext(r.Context()), auth.SanitizeNextPath(res.Next)), http.StatusFound)
}
