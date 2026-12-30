package mcp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"itemized/internal/api"
	"itemized/internal/auth"
	"itemized/internal/db"
	"itemized/internal/demo"
	"itemized/internal/upc"
)

// setupOFFTestServer creates an api.Server with a stubbed UPC upstream.
func setupOFFTestServer(t *testing.T, upcHandler http.Handler) (*api.Server, *auth.User) {
	t.Helper()
	conn, err := db.Open(":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	srv := api.NewServer(conn, nil)

	upcStub := httptest.NewServer(upcHandler)
	t.Cleanup(upcStub.Close)
	srv.UPC = &upc.Client{BaseURL: upcStub.URL, HTTPClient: upcStub.Client()}

	srv.Handler()

	user, err := srv.Auth.SetupAdmin(context.Background(), "admin@test.local", "password123")
	if err != nil {
		t.Fatalf("setup admin: %v", err)
	}
	return srv, user
}

func offLookupHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if strings.Contains(r.URL.Path, "012345678905") {
		_, _ = w.Write([]byte(`{
			"status": 1,
			"product": {
				"product_name": "Whole Cashews",
				"brands": "Planters",
				"generic_name": "Roasted cashews",
				"quantity": "16 oz",
				"product_type": "food"
			}
		}`))
		return
	}
	_, _ = w.Write([]byte(`{"status":0}`))
}

func offSearchHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{
		"count": 2,
		"products": [
			{"code": "012345678905", "product_name": "Whole Cashews", "brands": "Planters", "generic_name": "Roasted cashews", "quantity": "16 oz", "product_type": "food"},
			{"code": "000111222333", "product_name": "Salted Cashews", "brands": "Planters", "quantity": "8 oz"}
		]
	}`))
}

func offMuxHandler(w http.ResponseWriter, r *http.Request) {
	if strings.Contains(r.URL.Path, "/api/v2/search") {
		offSearchHandler(w, r)
		return
	}
	offLookupHandler(w, r)
}

func TestLookupBarcodeToolFound(t *testing.T) {
	srv, user := setupOFFTestServer(t, http.HandlerFunc(offMuxHandler))
	d := &toolDeps{server: srv}
	ctx := authCtx(user)

	_, out, err := d.lookupBarcode(ctx, nil, lookupBarcodeInput{Barcode: "012345678905"})
	if err != nil {
		t.Fatalf("lookupBarcode: %v", err)
	}
	resp := out.(*struct {
		Found   bool            `json:"found"`
		Result  json.RawMessage `json:"result"`
		Warning string          `json:"warning"`
	})
	if !resp.Found {
		t.Fatal("expected found=true")
	}
	var result upc.LookupResult
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		t.Fatalf("unmarshal result: %v", err)
	}
	if result.Title != "Planters Whole Cashews" || result.Barcode != "012345678905" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestLookupBarcodeToolNotFound(t *testing.T) {
	srv, user := setupOFFTestServer(t, http.HandlerFunc(offMuxHandler))
	d := &toolDeps{server: srv}
	ctx := authCtx(user)

	_, out, err := d.lookupBarcode(ctx, nil, lookupBarcodeInput{Barcode: "000000000000"})
	if err != nil {
		t.Fatalf("lookupBarcode: %v", err)
	}
	resp := out.(*struct {
		Found   bool            `json:"found"`
		Result  json.RawMessage `json:"result"`
		Warning string          `json:"warning"`
	})
	if resp.Found {
		t.Fatal("expected found=false for unknown barcode")
	}
}

func TestLookupBarcodeToolGracefulWarning(t *testing.T) {
	srv, user := setupOFFTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	d := &toolDeps{server: srv}
	ctx := authCtx(user)

	_, out, err := d.lookupBarcode(ctx, nil, lookupBarcodeInput{Barcode: "012345678905"})
	if err != nil {
		t.Fatalf("lookupBarcode should not error on upstream failure: %v", err)
	}
	resp := out.(*struct {
		Found   bool            `json:"found"`
		Result  json.RawMessage `json:"result"`
		Warning string          `json:"warning"`
	})
	if resp.Found {
		t.Fatal("expected found=false on upstream error")
	}
	if resp.Warning == "" {
		t.Fatal("expected warning on upstream error")
	}
}

func TestSearchOpenFoodFactsToolFound(t *testing.T) {
	srv, user := setupOFFTestServer(t, http.HandlerFunc(offMuxHandler))
	d := &toolDeps{server: srv}
	ctx := authCtx(user)

	_, out, err := d.searchOpenFoodFacts(ctx, nil, searchOpenFoodFactsInput{Query: "cashews"})
	if err != nil {
		t.Fatalf("searchOpenFoodFacts: %v", err)
	}
	resp := out.(*struct {
		Found   bool              `json:"found"`
		Count   int               `json:"count"`
		Results []json.RawMessage `json:"results"`
		Warning string            `json:"warning"`
	})
	if !resp.Found {
		t.Fatal("expected found=true")
	}
	if resp.Count != 2 {
		t.Fatalf("expected count=2, got %d", resp.Count)
	}
	if len(resp.Results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(resp.Results))
	}
}

func TestSearchOpenFoodFactsToolEmptyQuery(t *testing.T) {
	srv, user := setupOFFTestServer(t, http.HandlerFunc(offMuxHandler))
	d := &toolDeps{server: srv}
	ctx := authCtx(user)

	// Empty query string passes schema validation but the REST handler
	// rejects it with 400, which surfaces as a tool error carrying the
	// REST message.
	_, _, err := d.searchOpenFoodFacts(ctx, nil, searchOpenFoodFactsInput{Query: ""})
	if err == nil || !strings.Contains(err.Error(), "query is required") {
		t.Fatalf("expected 'query is required' tool error, got %v", err)
	}
}

func TestSearchOpenFoodFactsToolGracefulWarning(t *testing.T) {
	srv, user := setupOFFTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	d := &toolDeps{server: srv}
	ctx := authCtx(user)

	_, out, err := d.searchOpenFoodFacts(ctx, nil, searchOpenFoodFactsInput{Query: "cashews"})
	if err != nil {
		t.Fatalf("searchOpenFoodFacts should not error on upstream failure: %v", err)
	}
	resp := out.(*struct {
		Found   bool              `json:"found"`
		Count   int               `json:"count"`
		Results []json.RawMessage `json:"results"`
		Warning string            `json:"warning"`
	})
	if resp.Found {
		t.Fatal("expected found=false on upstream error")
	}
	if resp.Warning == "" {
		t.Fatal("expected warning on upstream error")
	}
}

func TestSearchOpenFoodFactsToolPageClamping(t *testing.T) {
	var gotQuery string
	srv, user := setupOFFTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"count": 0, "products": []}`))
	}))
	d := &toolDeps{server: srv}
	ctx := authCtx(user)

	// page_size above 50 clamps to 50
	_, _, err := d.searchOpenFoodFacts(ctx, nil, searchOpenFoodFactsInput{Query: "x", PageSize: 100})
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if !strings.Contains(gotQuery, "page_size=50") {
		t.Fatalf("expected page_size=50, got %q", gotQuery)
	}

	// page below 1 clamps to 1
	_, _, err = d.searchOpenFoodFacts(ctx, nil, searchOpenFoodFactsInput{Query: "x", Page: 0, PageSize: 10})
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if !strings.Contains(gotQuery, "page=1") {
		t.Fatalf("expected page=1, got %q", gotQuery)
	}
}

func TestOFFToolsDemoModeAllowed(t *testing.T) {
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

	srv := api.NewServer(conn, nil)
	srv.EnableDemoMode(mgr)

	upcStub := httptest.NewServer(http.HandlerFunc(offMuxHandler))
	defer upcStub.Close()
	srv.UPC = &upc.Client{BaseURL: upcStub.URL, HTTPClient: upcStub.Client()}

	srv.Handler()

	// In demo mode, auth context carries the demo user.
	demoUser, err := srv.Auth.GetUserByEmail(context.Background(), demo.DemoAdminEmail)
	if err != nil {
		t.Fatalf("demo user: %v", err)
	}
	d := &toolDeps{server: srv}
	ctx := authCtx(demoUser)

	// Both tools should work in demo mode (within rate limit).
	_, _, err = d.lookupBarcode(ctx, nil, lookupBarcodeInput{Barcode: "012345678905"})
	if err != nil {
		t.Fatalf("lookupBarcode in demo mode: %v", err)
	}
	_, _, err = d.searchOpenFoodFacts(ctx, nil, searchOpenFoodFactsInput{Query: "cashews"})
	if err != nil {
		t.Fatalf("searchOpenFoodFacts in demo mode: %v", err)
	}
}

func TestOFFToolsDemoModeRateLimit(t *testing.T) {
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

	srv := api.NewServer(conn, nil)
	srv.EnableDemoMode(mgr)

	upcStub := httptest.NewServer(http.HandlerFunc(offMuxHandler))
	defer upcStub.Close()
	srv.UPC = &upc.Client{BaseURL: upcStub.URL, HTTPClient: upcStub.Client()}

	srv.Handler()

	demoUser, err := srv.Auth.GetUserByEmail(context.Background(), demo.DemoAdminEmail)
	if err != nil {
		t.Fatalf("demo user: %v", err)
	}
	d := &toolDeps{server: srv}
	ctx := authCtx(demoUser)

	// Exhaust the 5/min demo UPC rate limit (shared across lookup and search).
	for i := 0; i < 5; i++ {
		_, _, _ = d.lookupBarcode(ctx, nil, lookupBarcodeInput{Barcode: "012345678905"})
	}
	// 6th call should hit the rate limit and surface as a tool error.
	_, _, err = d.lookupBarcode(ctx, nil, lookupBarcodeInput{Barcode: "012345678905"})
	if err == nil || !strings.Contains(err.Error(), "rate limit") {
		t.Fatalf("expected rate limit error, got %v", err)
	}
}

func TestOFFToolsMemberRole(t *testing.T) {
	srv, _ := setupOFFTestServer(t, http.HandlerFunc(offMuxHandler))

	// Create a member user.
	member, err := srv.Auth.CreateUser(context.Background(), "member@test.local", "password123", auth.RoleMember)
	if err != nil {
		t.Fatalf("create member: %v", err)
	}

	d := &toolDeps{server: srv}
	ctx := authCtx(member)

	_, _, err = d.lookupBarcode(ctx, nil, lookupBarcodeInput{Barcode: "012345678905"})
	if err != nil {
		t.Fatalf("lookupBarcode as member: %v", err)
	}
	_, _, err = d.searchOpenFoodFacts(ctx, nil, searchOpenFoodFactsInput{Query: "cashews"})
	if err != nil {
		t.Fatalf("searchOpenFoodFacts as member: %v", err)
	}
}

func TestOFFToolsListInclusion(t *testing.T) {
	conn, err := db.Open(":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer conn.Close()

	srv := api.NewServer(conn, nil)
	srv.MCPHandler = NewHandler(srv)

	_, err = srv.Auth.SetupAdmin(context.Background(), "admin@test.local", "password123")
	if err != nil {
		t.Fatalf("setup admin: %v", err)
	}
	raw, _, err := srv.Auth.CreateSession(context.Background(), 1, auth.SessionKindBearer, "test", "127.0.0.1", auth.DefaultSessionTTL)
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	ctx := context.Background()
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "1.0"}, nil)
	transport := &mcp.StreamableClientTransport{
		Endpoint: ts.URL + "/mcp",
		HTTPClient: &http.Client{
			Transport: &bearerRoundTripper{token: raw, base: http.DefaultTransport},
		},
	}
	session, err := client.Connect(ctx, transport, nil)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer session.Close()

	result, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatalf("list tools: %v", err)
	}

	found := map[string]bool{"lookup_barcode": false, "search_open_food_facts": false}
	for _, tool := range result.Tools {
		if _, ok := found[tool.Name]; ok {
			found[tool.Name] = true
			if tool.Name == "lookup_barcode" && tool.Description == "" {
				t.Error("lookup_barcode missing description")
			}
			if tool.Name == "search_open_food_facts" {
				if tool.Description == "" {
					t.Error("search_open_food_facts missing description")
				}
				if tool.InputSchema == nil {
					t.Error("search_open_food_facts missing input schema")
				}
			}
		}
	}
	for name, ok := range found {
		if !ok {
			t.Errorf("missing tool in tools/list: %s", name)
		}
	}
	if len(result.Tools) != 37 {
		t.Fatalf("expected 37 tools, got %d", len(result.Tools))
	}
}
