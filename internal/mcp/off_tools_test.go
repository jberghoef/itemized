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

// Recorded Open Food Facts /api/v2/product responses (fields trimmed to what
// the client reads), captured 2026-12-31 from world.openfoodfacts.org.
const offColaProduct = `{
	"status": 1,
	"product": {
		"code": "0049000006346",
		"product_name": "Coca cola can cokes LG",
		"product_name_en": "Coca cola can cokes LG",
		"brands": "Coca-Cola",
		"quantity": "355g",
		"categories": "Colas, Sweetened beverages",
		"product_type": "food"
	}
}`

const offNutella350Product = `{
	"status": 1,
	"product": {
		"code": "80177173",
		"product_name": "Nutella",
		"product_name_en": "Nutella",
		"brands": "Ferrero",
		"quantity": "350 g",
		"categories": "en:Cocoa and hazelnuts spreads, en:Hazelnut spread with cocoa",
		"product_type": "food"
	}
}`

const offAhMilkProduct = `{
	"status": 1,
	"product": {
		"code": "8710400003601",
		"product_name": "Verse Halfvolle Melk",
		"product_name_en": "AH Halfvolle melk",
		"product_name_nl": "Verse Halfvolle Melk",
		"brands": "Albert Heijn",
		"quantity": "1 l",
		"categories": "Halfvolle melken, en:Halfvolle melk, en:Melk, en:Zuivel, en:eieren",
		"product_type": "food"
	}
}`

const offEggsProduct = `{
	"status": 1,
	"product": {
		"code": "8718796106081",
		"product_name": "Vrije uitloop eieren M",
		"product_name_en": "Ah eggs uitloop",
		"product_name_nl": "Vrije uitloop eieren M",
		"brands": "Albert Heijn",
		"quantity": "15 x",
		"categories": "Kippeneieren, Verse eieren",
		"product_type": "food"
	}
}`

const offHagelslagProduct = `{
	"status": 1,
	"product": {
		"code": "8710496979125",
		"product_name": "Chocoladehagel puur",
		"product_name_en": "Chocoladehagel puur",
		"product_name_nl": "Chocoladehagel puur",
		"brands": "De Ruijter",
		"generic_name": "Hagelslag",
		"generic_name_nl": "Hagelslag",
		"quantity": "390unknown",
		"product_type": "food"
	}
}`

func offLookupHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch {
	case strings.Contains(r.URL.Path, "012345678905"):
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
	case strings.Contains(r.URL.Path, "049000006346"):
		_, _ = w.Write([]byte(offColaProduct))
	case strings.Contains(r.URL.Path, "80177173"):
		_, _ = w.Write([]byte(offNutella350Product))
	case strings.Contains(r.URL.Path, "8710400003601"):
		_, _ = w.Write([]byte(offAhMilkProduct))
	case strings.Contains(r.URL.Path, "8718796106081"):
		_, _ = w.Write([]byte(offEggsProduct))
	case strings.Contains(r.URL.Path, "8710496979125"):
		_, _ = w.Write([]byte(offHagelslagProduct))
	default:
		_, _ = w.Write([]byte(`{"status":0}`))
	}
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
	if strings.Contains(r.URL.Path, "/cgi/search.pl") {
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
	resp := out.(*offLookupOutput)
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
	if result.Brand != "Planters" || result.Name != "Whole Cashews" {
		t.Fatalf("unexpected brand/name: %+v", result)
	}
	if result.QuantityValue == nil || *result.QuantityValue != 16 || result.QuantityUnit != "oz" {
		t.Fatalf("unexpected quantity fields: %+v", result)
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
	resp := out.(*offLookupOutput)
	if resp.Found {
		t.Fatal("expected found=false for unknown barcode")
	}
	if resp.InvalidBarcode {
		t.Fatal("a well-formed unknown barcode must not be reported invalid")
	}
}

func TestLookupBarcodeToolOutageIsError(t *testing.T) {
	srv, user := setupOFFTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	d := &toolDeps{server: srv}
	ctx := authCtx(user)

	_, out, err := d.lookupBarcode(ctx, nil, lookupBarcodeInput{Barcode: "012345678905"})
	if err == nil {
		t.Fatalf("expected a tool error on upstream outage, got out=%+v", out)
	}
	if !strings.Contains(err.Error(), "trying again") {
		t.Fatalf("error should say whether retrying makes sense, got %v", err)
	}
}

func TestLookupBarcodeToolRateLimitedIsError(t *testing.T) {
	srv, user := setupOFFTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	d := &toolDeps{server: srv}
	ctx := authCtx(user)

	_, _, err := d.lookupBarcode(ctx, nil, lookupBarcodeInput{Barcode: "012345678905"})
	if err == nil || !strings.Contains(err.Error(), "wait about a minute") {
		t.Fatalf("expected rate-limit tool error with retry hint, got %v", err)
	}
}

func TestLookupBarcodeToolInvalidBarcode(t *testing.T) {
	requests := 0
	srv, user := setupOFFTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		offMuxHandler(w, r)
	}))
	d := &toolDeps{server: srv}
	ctx := authCtx(user)

	for _, barcode := range []string{"abc", "3017620422004"} {
		_, out, err := d.lookupBarcode(ctx, nil, lookupBarcodeInput{Barcode: barcode})
		if err != nil {
			t.Fatalf("invalid barcode %q should be a result, not a tool error: %v", barcode, err)
		}
		resp := out.(*offLookupOutput)
		if resp.Found || !resp.InvalidBarcode || resp.Barcode != barcode || resp.Reason == "" {
			t.Fatalf("barcode %q: expected invalid_barcode result, got %+v", barcode, resp)
		}
	}
	if requests != 0 {
		t.Fatalf("invalid barcodes must not trigger an OFF request, got %d requests", requests)
	}

	// A valid UPC-A with leading zeros still works.
	_, out, err := d.lookupBarcode(ctx, nil, lookupBarcodeInput{Barcode: "049000006346"})
	if err != nil {
		t.Fatalf("lookupBarcode 049000006346: %v", err)
	}
	if out.(*offLookupOutput).InvalidBarcode {
		t.Fatal("049000006346 must be treated as valid")
	}
	if requests != 1 {
		t.Fatalf("expected exactly 1 upstream request for the valid barcode, got %d", requests)
	}
}

func TestLookupBarcodeToolInStoreBarcode(t *testing.T) {
	requests := 0
	srv, user := setupOFFTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		offMuxHandler(w, r)
	}))
	d := &toolDeps{server: srv}
	ctx := authCtx(user)

	// Shop-assigned codes: 13-digit starting with 20-29, 12-digit starting
	// with 2. No request to OFF may be made for these.
	for _, barcode := range []string{"2000000000008", "2900000000001", "201234567899"} {
		_, out, err := d.lookupBarcode(ctx, nil, lookupBarcodeInput{Barcode: barcode})
		if err != nil {
			t.Fatalf("in-store barcode %q should be a result, not a tool error: %v", barcode, err)
		}
		resp := out.(*offLookupOutput)
		if resp.Found || !resp.InStoreBarcode || resp.InvalidBarcode || resp.Barcode != barcode || resp.Reason == "" {
			t.Fatalf("barcode %q: expected in_store_barcode result, got %+v", barcode, resp)
		}
	}
	if requests != 0 {
		t.Fatalf("in-store barcodes must not trigger an OFF request, got %d requests", requests)
	}

	// An invalid check digit in the in-store range stays invalid_barcode.
	_, out, err := d.lookupBarcode(ctx, nil, lookupBarcodeInput{Barcode: "2000000000001"})
	if err != nil {
		t.Fatalf("lookupBarcode 2000000000001: %v", err)
	}
	resp := out.(*offLookupOutput)
	if !resp.InvalidBarcode || resp.InStoreBarcode || resp.Found {
		t.Fatalf("2000000000001 has a bad check digit: expected invalid_barcode only, got %+v", resp)
	}
	if requests != 0 {
		t.Fatalf("invalid barcodes must not trigger an OFF request, got %d requests", requests)
	}
}

func TestLookupBarcodeToolRecordedProducts(t *testing.T) {
	srv, user := setupOFFTestServer(t, http.HandlerFunc(offMuxHandler))
	d := &toolDeps{server: srv}
	ctx := authCtx(user)

	cases := map[string]string{
		"049000006346":  "Coca-Cola Coca cola can cokes LG",
		"80177173":      "Ferrero Nutella",
		"8710400003601": "Albert Heijn Verse Halfvolle Melk",
	}
	for barcode, wantTitle := range cases {
		_, out, err := d.lookupBarcode(ctx, nil, lookupBarcodeInput{Barcode: barcode})
		if err != nil {
			t.Fatalf("lookupBarcode %s: %v", barcode, err)
		}
		resp := out.(*offLookupOutput)
		if !resp.Found || resp.InvalidBarcode || resp.InStoreBarcode {
			t.Fatalf("barcode %s: expected a found product, got %+v", barcode, resp)
		}
		var result upc.LookupResult
		if err := json.Unmarshal(resp.Result, &result); err != nil {
			t.Fatalf("unmarshal result for %s: %v", barcode, err)
		}
		if result.Barcode != barcode || result.Title != wantTitle {
			t.Errorf("barcode %s: got barcode=%q title=%q, want %q", barcode, result.Barcode, result.Title, wantTitle)
		}
	}
}

func TestLookupBarcodeToolEggsCountUnit(t *testing.T) {
	srv, user := setupOFFTestServer(t, http.HandlerFunc(offMuxHandler))
	d := &toolDeps{server: srv}
	ctx := authCtx(user)

	_, out, err := d.lookupBarcode(ctx, nil, lookupBarcodeInput{Barcode: "8718796106081"})
	if err != nil {
		t.Fatalf("lookupBarcode 8718796106081: %v", err)
	}
	resp := out.(*offLookupOutput)
	if !resp.Found {
		t.Fatalf("expected found=true, got %+v", resp)
	}
	var result upc.LookupResult
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		t.Fatalf("unmarshal result: %v", err)
	}
	if result.QuantityValue == nil || *result.QuantityValue != 15 {
		t.Fatalf("quantity_value = %v, want 15", result.QuantityValue)
	}
	if result.QuantityUnit != "ct" {
		t.Fatalf("quantity_unit = %q, want %q for measurement %q", result.QuantityUnit, "ct", result.Measurement)
	}
	if result.Measurement != "15 x" {
		t.Fatalf("measurement = %q, want raw %q", result.Measurement, "15 x")
	}
}

func TestLookupBarcodeToolHagelslagNoUnit(t *testing.T) {
	srv, user := setupOFFTestServer(t, http.HandlerFunc(offMuxHandler))
	d := &toolDeps{server: srv}
	ctx := authCtx(user)

	_, out, err := d.lookupBarcode(ctx, nil, lookupBarcodeInput{Barcode: "8710496979125"})
	if err != nil {
		t.Fatalf("lookupBarcode 8710496979125: %v", err)
	}
	var result upc.LookupResult
	if err := json.Unmarshal(out.(*offLookupOutput).Result, &result); err != nil {
		t.Fatalf("unmarshal result: %v", err)
	}
	if result.QuantityValue == nil || *result.QuantityValue != 390 {
		t.Fatalf("quantity_value = %v, want 390", result.QuantityValue)
	}
	if result.QuantityUnit != "" {
		t.Fatalf("quantity_unit = %q, want empty for %q", result.QuantityUnit, result.Measurement)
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
	resp := out.(*offSearchOutput)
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

func TestSearchOpenFoodFactsToolNoMatchesEmptyList(t *testing.T) {
	srv, user := setupOFFTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"count": 0, "products": []}`))
	}))
	d := &toolDeps{server: srv}
	ctx := authCtx(user)

	_, out, err := d.searchOpenFoodFacts(ctx, nil, searchOpenFoodFactsInput{Query: "zzz-no-match"})
	if err != nil {
		t.Fatalf("searchOpenFoodFacts: %v", err)
	}
	resp := out.(*offSearchOutput)
	if resp.Found {
		t.Fatal("expected found=false when OFF answered with no matches")
	}
	if resp.Results == nil {
		t.Fatal("results must be an empty list, not null")
	}
	if marshaled := mustJSON(t, resp); !strings.Contains(marshaled, `"results":[]`) {
		t.Fatalf("results must serialize as [], got %s", marshaled)
	}
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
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

func TestSearchOpenFoodFactsToolOutageIsError(t *testing.T) {
	requests := 0
	srv, user := setupOFFTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.WriteHeader(http.StatusInternalServerError)
	}))
	d := &toolDeps{server: srv}
	ctx := authCtx(user)

	_, out, err := d.searchOpenFoodFacts(ctx, nil, searchOpenFoodFactsInput{Query: "cashews"})
	if err == nil {
		t.Fatalf("expected a tool error on upstream outage, got out=%+v", out)
	}
	if !strings.Contains(err.Error(), "trying again") {
		t.Fatalf("error should say whether retrying makes sense, got %v", err)
	}
	// Two failures in a row: the server error is retried exactly once.
	if requests != 2 {
		t.Fatalf("expected 2 upstream attempts (one retry) after repeated 500s, got %d", requests)
	}
}

func TestSearchOpenFoodFactsToolRetriesOnceOnServerError(t *testing.T) {
	requests := 0
	srv, user := setupOFFTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if requests == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		offMuxHandler(w, r)
	}))
	d := &toolDeps{server: srv}
	ctx := authCtx(user)

	_, out, err := d.searchOpenFoodFacts(ctx, nil, searchOpenFoodFactsInput{Query: "cashews"})
	if err != nil {
		t.Fatalf("search should succeed after one retry, got error %v", err)
	}
	resp := out.(*offSearchOutput)
	if !resp.Found || len(resp.Results) != 2 {
		t.Fatalf("unexpected result after retry: %+v", resp)
	}
	if requests != 2 {
		t.Fatalf("expected 2 upstream attempts (one retry), got %d", requests)
	}
}

func TestSearchOpenFoodFactsToolRateLimitIsNotRetried(t *testing.T) {
	requests := 0
	srv, user := setupOFFTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	d := &toolDeps{server: srv}
	ctx := authCtx(user)

	_, _, err := d.searchOpenFoodFacts(ctx, nil, searchOpenFoodFactsInput{Query: "cashews"})
	if err == nil || !strings.Contains(err.Error(), "wait about a minute") {
		t.Fatalf("expected rate-limit tool error with retry hint, got %v", err)
	}
	if requests != 1 {
		t.Fatalf("a rate-limited request must not be retried, got %d upstream requests", requests)
	}
}

func TestSearchOpenFoodFactsToolStripsInStoreBarcodes(t *testing.T) {
	srv, user := setupOFFTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"count": 2,
			"products": [
				{"code": "2000000000008", "product_name": "Pecorino biologico", "product_type": "food"},
				{"code": "012345678905", "product_name": "Whole Cashews", "brands": "Planters", "quantity": "16 oz", "product_type": "food"}
			]
		}`))
	}))
	d := &toolDeps{server: srv}
	ctx := authCtx(user)

	_, out, err := d.searchOpenFoodFacts(ctx, nil, searchOpenFoodFactsInput{Query: "pecorino"})
	if err != nil {
		t.Fatalf("searchOpenFoodFacts: %v", err)
	}
	resp := out.(*offSearchOutput)
	if !resp.Found || len(resp.Results) != 2 {
		t.Fatalf("in-store-coded product must be kept, got %+v", resp)
	}
	var first upc.LookupResult
	if err := json.Unmarshal(resp.Results[0], &first); err != nil {
		t.Fatalf("unmarshal first result: %v", err)
	}
	if first.Barcode != "" {
		t.Fatalf("in-store barcode must be left out of the result, got %q", first.Barcode)
	}
	if first.Title != "Pecorino biologico" {
		t.Fatalf("product must be kept, got title %q", first.Title)
	}
	var second upc.LookupResult
	if err := json.Unmarshal(resp.Results[1], &second); err != nil {
		t.Fatalf("unmarshal second result: %v", err)
	}
	if second.Barcode != "012345678905" {
		t.Fatalf("regular barcode must be kept, got %q", second.Barcode)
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

// TestOFFToolsProtocolErrorSemantics drives the tools over the MCP protocol:
// an OFF outage must be a tool error (IsError), while an invalid barcode is a
// normal structured result.
func TestOFFToolsProtocolErrorSemantics(t *testing.T) {
	conn, err := db.Open(":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer conn.Close()

	srv := api.NewServer(conn, nil)
	srv.MCPHandler = NewHandler(srv)

	upcStub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer upcStub.Close()
	srv.UPC = &upc.Client{BaseURL: upcStub.URL, HTTPClient: upcStub.Client()}

	srv.Handler()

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

	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "1.0"}, nil)
	transport := &mcp.StreamableClientTransport{
		Endpoint: ts.URL + "/mcp",
		HTTPClient: &http.Client{
			Transport: &bearerRoundTripper{token: raw, base: http.DefaultTransport},
		},
	}
	session, err := client.Connect(context.Background(), transport, nil)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer session.Close()

	// Outage: both tools must return IsError, not found:false.
	for _, call := range []mcp.CallToolParams{
		{Name: "lookup_barcode", Arguments: map[string]any{"barcode": "012345678905"}},
		{Name: "search_open_food_facts", Arguments: map[string]any{"query": "nutella"}},
	} {
		res, err := session.CallTool(context.Background(), &call)
		if err != nil {
			t.Fatalf("call %s: %v", call.Name, err)
		}
		if !res.IsError {
			t.Fatalf("%s during outage: expected IsError, got %s", call.Name, res.StructuredContent)
		}
	}

	// Invalid barcode: a normal result carrying invalid_barcode, no upstream call.
	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "lookup_barcode",
		Arguments: map[string]any{"barcode": "abc"},
	})
	if err != nil {
		t.Fatalf("call lookup_barcode: %v", err)
	}
	if res.IsError {
		t.Fatalf("invalid barcode should not be a tool error: %s", res.StructuredContent)
	}
	got := structuredJSON(t, res)
	if !strings.Contains(got, `"invalid_barcode":true`) || !strings.Contains(got, `"found":false`) {
		t.Fatalf("expected invalid_barcode result, got %s", got)
	}
}
