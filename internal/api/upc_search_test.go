package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"itemized/internal/db"
	"itemized/internal/demo"
	"itemized/internal/upc"
)

func newUPCSearchTestServer(t *testing.T, upcHandler http.Handler) (*Server, http.Handler, string) {
	t.Helper()
	conn, err := db.Open(":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	srv := NewServer(conn, nil)

	upcStub := httptest.NewServer(upcHandler)
	t.Cleanup(upcStub.Close)
	srv.UPC = &upc.Client{BaseURL: upcStub.URL, HTTPClient: upcStub.Client()}

	h := srv.Handler()

	setupRec := doReq(t, h, http.MethodPost, "/api/auth/setup", map[string]any{
		"email": "admin@example.com", "password": "password123",
	}, "")
	if setupRec.Code != http.StatusCreated {
		t.Fatalf("setup = %d: %s", setupRec.Code, setupRec.Body.String())
	}
	tok := loginBearer(t, h, "admin@example.com", "password123")

	return srv, h, tok
}

func TestUPCSearchSuccess(t *testing.T) {
	_, h, tok := newUPCSearchTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/cgi/search.pl" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"count": 2,
			"products": [
				{"code": "012345678905", "product_name": "Whole Cashews", "brands": "Planters", "generic_name": "Roasted cashews", "quantity": "16 oz", "product_type": "food"},
				{"code": "000111222333", "product_name": "Salted Cashews", "brands": "Planters", "quantity": "8 oz"}
			]
		}`))
	}))

	rec := doReq(t, h, http.MethodPost, "/api/upc/search", map[string]any{"query": "cashews", "page_size": 10}, tok)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp map[string]any
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp["found"] != true {
		t.Fatalf("expected found=true, got %v", resp["found"])
	}
	if resp["count"].(float64) != 2 {
		t.Fatalf("expected count=2, got %v", resp["count"])
	}
	results, ok := resp["results"].([]any)
	if !ok || len(results) != 2 {
		t.Fatalf("expected 2 results, got %v", resp["results"])
	}
	first := results[0].(map[string]any)
	if first["barcode"] != "012345678905" || first["title"] != "Planters Whole Cashews" {
		t.Fatalf("unexpected first result: %v", first)
	}
}

func TestUPCSearchBlankQuery(t *testing.T) {
	_, h, tok := newUPCSearchTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("should not reach upstream for blank query")
	}))

	for _, body := range []map[string]any{
		{"query": ""},
		{"query": "   "},
		{},
	} {
		rec := doReq(t, h, http.MethodPost, "/api/upc/search", body, tok)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("body %v: expected 400, got %d: %s", body, rec.Code, rec.Body.String())
		}
		if !strings.Contains(rec.Body.String(), "query is required") {
			t.Fatalf("body %v: expected 'query is required', got %s", body, rec.Body.String())
		}
	}
}

func TestUPCSearchNoMatches(t *testing.T) {
	_, h, tok := newUPCSearchTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"count": 0, "products": []}`))
	}))

	rec := doReq(t, h, http.MethodPost, "/api/upc/search", map[string]any{"query": "nonexistent"}, tok)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp map[string]any
	_ = json.NewDecoder(rec.Body).Decode(&resp)
	if resp["found"] != false {
		t.Fatalf("expected found=false, got %v", resp["found"])
	}
}

func TestUPCSearchFoundWhenCountPositiveButPageEmpty(t *testing.T) {
	_, h, tok := newUPCSearchTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		// Page beyond available results: total count is positive but this page is empty.
		_, _ = w.Write([]byte(`{"count": 500, "products": []}`))
	}))

	rec := doReq(t, h, http.MethodPost, "/api/upc/search", map[string]any{"query": "milk", "page": 999}, tok)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp map[string]any
	_ = json.NewDecoder(rec.Body).Decode(&resp)
	if resp["found"] != true {
		t.Fatalf("expected found=true when count>0 even with empty page, got %v", resp["found"])
	}
	if resp["count"].(float64) != 500 {
		t.Fatalf("expected count=500, got %v", resp["count"])
	}
}

func TestUPCSearchUpstreamErrorGraceful(t *testing.T) {
	_, h, tok := newUPCSearchTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`internal error`))
	}))

	rec := doReq(t, h, http.MethodPost, "/api/upc/search", map[string]any{"query": "cashews"}, tok)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp map[string]any
	_ = json.NewDecoder(rec.Body).Decode(&resp)
	if resp["found"] != false {
		t.Fatalf("expected found=false, got %v", resp["found"])
	}
	if resp["warning"] == nil {
		t.Fatal("expected warning field")
	}
	if strings.Contains(rec.Body.String(), "internal error") {
		t.Fatal("upstream error details leaked")
	}
}

func TestUPCSearchPageClamping(t *testing.T) {
	var gotQuery string
	_, h, tok := newUPCSearchTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"count": 0, "products": []}`))
	}))

	// page_size above 50 clamps to 50
	doReq(t, h, http.MethodPost, "/api/upc/search", map[string]any{"query": "x", "page_size": 100}, tok)
	if !strings.Contains(gotQuery, "page_size=50") {
		t.Fatalf("expected page_size=50, got %q", gotQuery)
	}

	// page_size below 1 falls back to 20
	doReq(t, h, http.MethodPost, "/api/upc/search", map[string]any{"query": "x", "page_size": 0}, tok)
	if !strings.Contains(gotQuery, "page_size=20") {
		t.Fatalf("expected page_size=20, got %q", gotQuery)
	}

	// page below 1 clamps to 1
	doReq(t, h, http.MethodPost, "/api/upc/search", map[string]any{"query": "x", "page": 0}, tok)
	if !strings.Contains(gotQuery, "page=1") {
		t.Fatalf("expected page=1, got %q", gotQuery)
	}
}

func TestUPCSearchCallerLanguage(t *testing.T) {
	_, h, tok := newUPCSearchTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"count": 1,
			"products": [
				{"code": "4001234567890", "product_name": "Organic Whole Milk", "product_name_de": "Bio Vollmilch", "brands": "Hof", "generic_name": "Whole milk", "generic_name_de": "Vollmilch", "quantity": "1 l", "product_type": "food"}
			]
		}`))
	}))

	// Set household language to German via the settings API.
	rec := doReq(t, h, http.MethodPatch, "/api/settings", map[string]any{"default_language": "de"}, tok)
	if rec.Code != http.StatusOK {
		t.Fatalf("set language = %d: %s", rec.Code, rec.Body.String())
	}

	rec = doReq(t, h, http.MethodPost, "/api/upc/search", map[string]any{"query": "milk"}, tok)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp map[string]any
	_ = json.NewDecoder(rec.Body).Decode(&resp)
	results := resp["results"].([]any)
	first := results[0].(map[string]any)
	if first["title"] != "Hof Bio Vollmilch" {
		t.Fatalf("expected German title, got %q", first["title"])
	}
}

func TestUPCSearchDemoRateLimit(t *testing.T) {
	conn, err := db.Open(":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer conn.Close()

	mgr, err := demo.NewManagerWithClock(conn, time.Hour, func() time.Time {
		return time.Date(2026, 11, 25, 17, 15, 0, 0, time.UTC)
	})
	if err != nil {
		t.Fatalf("new demo manager: %v", err)
	}

	srv := NewServer(conn, nil)
	srv.EnableDemoMode(mgr)

	upcStub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"count": 0, "products": []}`))
	}))
	defer upcStub.Close()
	srv.UPC = &upc.Client{BaseURL: upcStub.URL, HTTPClient: upcStub.Client()}

	h := srv.Handler()

	// 5 requests succeed, 6th is rate-limited.
	for i := 1; i <= 5; i++ {
		rec := doReq(t, h, http.MethodPost, "/api/upc/search", map[string]any{"query": "cashews"}, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("search #%d expected 200, got %d: %s", i, rec.Code, rec.Body.String())
		}
	}
	rec := doReq(t, h, http.MethodPost, "/api/upc/search", map[string]any{"query": "cashews"}, "")
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("6th search expected 429, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestUPCSearchUpstreamErrorKindAndEmptyResults(t *testing.T) {
	for _, tc := range []struct {
		status int
		kind   string
	}{
		{http.StatusInternalServerError, "unavailable"},
		{http.StatusTooManyRequests, "rate_limited"},
		{http.StatusBadGateway, "unavailable"},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			_, h, tok := newUPCSearchTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
			}))
			rec := doReq(t, h, http.MethodPost, "/api/upc/search", map[string]any{"query": "cashews"}, tok)
			if rec.Code != http.StatusOK {
				t.Fatalf("expected graceful 200, got %d: %s", rec.Code, rec.Body.String())
			}
			var resp map[string]any
			if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
				t.Fatal(err)
			}
			if resp["found"] != false || resp["warning"] == nil {
				t.Fatalf("expected found=false with warning, got %v", resp)
			}
			if resp["error_kind"] != tc.kind {
				t.Fatalf("expected error_kind=%q, got %v", tc.kind, resp["error_kind"])
			}
			results, ok := resp["results"].([]any)
			if !ok || len(results) != 0 {
				t.Fatalf("expected results to be an empty list, got %v", resp["results"])
			}
		})
	}
}
