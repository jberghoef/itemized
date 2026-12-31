package api

import (
	"log"
	"net/http"
	"strings"

	"itemized/internal/upc"
)

// upcErrorKind classifies an upstream UPC client error for API consumers:
// "rate_limited" when Open Food Facts throttled us, "unavailable" otherwise.
func upcErrorKind(err error) string {
	if upc.IsRateLimited(err) {
		return "rate_limited"
	}
	return "unavailable"
}

// handleUPCSearch handles POST /api/upc/search: free-text search across Open
// Food Facts with the same demo rate limiting, language resolution, and
// graceful degradation as the barcode lookup.
func (s *Server) handleUPCSearch(w http.ResponseWriter, r *http.Request) {
	if s.DemoMode && s.DemoUPCLimiter != nil {
		if !s.DemoUPCLimiter.Allow("ip:" + s.clientIP(r)) {
			writeError(w, http.StatusTooManyRequests, "UPC lookup rate limit exceeded (5 per minute in demo mode)")
			return
		}
	}
	var req struct {
		Query    string `json:"query"`
		Page     int    `json:"page"`
		PageSize int    `json:"page_size"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if strings.TrimSpace(req.Query) == "" {
		writeError(w, http.StatusBadRequest, "query is required")
		return
	}
	lang := s.resolveDefaultLanguage(r.Context()).Language
	res, err := s.UPC.SearchWithLanguage(r.Context(), req.Query, req.Page, req.PageSize, lang)
	if err != nil {
		log.Printf("upc search warning: %v", err)
		// Graceful degradation for the app: 200 with found=false and a
		// machine-readable error_kind so MCP tools can surface a real error.
		writeJSON(w, http.StatusOK, map[string]any{
			"found":      false,
			"count":      0,
			"results":    []any{},
			"warning":    "upc search unavailable",
			"error_kind": upcErrorKind(err),
		})
		return
	}
	if res == nil {
		writeJSON(w, http.StatusOK, map[string]any{"found": false, "count": 0, "results": []any{}})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"found":   res.Count > 0,
		"count":   res.Count,
		"results": res.Results,
	})
}
