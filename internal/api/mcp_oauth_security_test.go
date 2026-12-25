package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestOAuthAccessTokenExpiryAndAudience(t *testing.T) {
	t.Run("expired", func(t *testing.T) {
		srv, handler, cookie, _ := newOAuthAPITestServer(t, "https://itemized.example.com", "/")
		secret, client := createOAuthAPIClient(t, srv, "https://client.example.com/callback")
		access, _, _ := approveOAuthAPI(t, handler, "https://itemized.example.com", client, secret, cookie, "expiry-verifier-expiry-verifier-expiry")
		info, err := srv.OAuth.ValidateAccessToken(context.Background(), "https://itemized.example.com", access)
		if err != nil {
			t.Fatalf("validate access token: %v", err)
		}
		if _, err := srv.DB.Exec(`UPDATE oauth_access_tokens SET expires_at = ? WHERE request_id = ?`, time.Now().Add(-time.Minute).UTC().Format(time.RFC3339Nano), info.RequestID); err != nil {
			t.Fatal(err)
		}
		response := oauthFormRequest(handler, http.MethodGet, "/mcp", nil, "", access, "")
		if response.Code != http.StatusUnauthorized {
			t.Fatalf("expired token status = %d, body %s", response.Code, response.Body.String())
		}
	})

	t.Run("wrong audience", func(t *testing.T) {
		srv, handler, cookie, _ := newOAuthAPITestServer(t, "https://itemized.example.com", "/")
		secret, client := createOAuthAPIClient(t, srv, "https://client.example.com/callback")
		access, _, _ := approveOAuthAPI(t, handler, "https://itemized.example.com", client, secret, cookie, "audience-verifier-audience-verifier-audience")
		info, err := srv.OAuth.ValidateAccessToken(context.Background(), "https://itemized.example.com", access)
		if err != nil {
			t.Fatalf("validate access token: %v", err)
		}
		var payload map[string]any
		var raw string
		if err := srv.DB.QueryRow(`SELECT request_data FROM oauth_access_tokens WHERE request_id = ?`, info.RequestID).Scan(&raw); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal([]byte(raw), &payload); err != nil {
			t.Fatal(err)
		}
		payload["grantedResource"] = []string{"https://other.example.com/mcp"}
		payload["grantedAudience"] = []string{"https://other.example.com/mcp"}
		encoded, err := json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := srv.DB.Exec(`UPDATE oauth_access_tokens SET request_data = ? WHERE request_id = ?`, string(encoded), info.RequestID); err != nil {
			t.Fatal(err)
		}
		response := oauthFormRequest(handler, http.MethodGet, "/mcp", nil, "", access, "")
		if response.Code != http.StatusUnauthorized {
			t.Fatalf("wrong-audience token status = %d, body %s", response.Code, response.Body.String())
		}
	})
}

func TestOAuthMCPSensitiveFieldsStayRestricted(t *testing.T) {
	srv, handler, cookie, bearer, _ := setupCustomFieldsTestServer(t)
	create := func(path string, body any, target any) {
		t.Helper()
		response := doReq(t, handler, http.MethodPost, path, body, bearer)
		if response.Code != http.StatusCreated {
			t.Fatalf("POST %s = %d %s", path, response.Code, response.Body.String())
		}
		if err := json.Unmarshal(response.Body.Bytes(), target); err != nil {
			t.Fatalf("decode %s: %v", path, err)
		}
	}
	var category struct{ Category Category }
	create("/api/categories", map[string]any{"name": "OAuth sensitive"}, &category)
	var field struct{ Field CategoryCustomField }
	create(fmt.Sprintf("/api/categories/%d/fields", category.Category.ID), map[string]any{
		"name": "PIN", "scope": "product", "field_type": "text", "sensitive": true,
	}, &field)
	var location struct{ Location Location }
	create("/api/locations", map[string]any{"name": "OAuth location"}, &location)
	var product struct{ Product Product }
	create("/api/products", map[string]any{
		"name": "OAuth secret product", "category_id": category.Category.ID, "default_location_id": location.Location.ID,
		"label_print_mode": "none", "custom_fields": map[string]any{"pin": "topsecret"},
	}, &product)

	srv.DisableEnvFallback = true
	srv.MCPOAuthEnabled = true
	srv.BaseURLOverride = "https://itemized.example.com"
	productPath := fmt.Sprintf("/api/products/%d", product.Product.ID)
	srv.MCPHandler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		forwarded := r.Clone(r.Context())
		forwarded.URL.Path = productPath
		forwarded.URL.RawPath = ""
		forwarded.URL.RawQuery = r.URL.RawQuery
		srv.ServeAuthed(w, forwarded)
	})
	handler = srv.Handler()
	secret, client := createOAuthAPIClient(t, srv, "https://client.example.com/callback")
	access, _, _ := approveOAuthAPI(t, handler, "https://itemized.example.com", client, secret, cookie.Value, "sensitive-verifier-sensitive-verifier-sensitive")

	response := oauthFormRequest(handler, http.MethodGet, "/mcp", nil, "", access, "")
	if response.Code != http.StatusOK || strings.Contains(response.Body.String(), "topsecret") || !strings.Contains(response.Body.String(), "sensitive_fields_set") {
		t.Fatalf("OAuth sensitive response = %d %s", response.Code, response.Body.String())
	}
	response = oauthFormRequest(handler, http.MethodGet, "/mcp?include_sensitive=true", nil, "", access, "")
	if response.Code != http.StatusForbidden || strings.Contains(response.Body.String(), "topsecret") {
		t.Fatalf("OAuth include_sensitive response = %d %s", response.Code, response.Body.String())
	}
}
