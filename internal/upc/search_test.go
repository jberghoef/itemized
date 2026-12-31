package upc

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

func searchJSONResponse(body string) *http.Response {
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func TestSearch(t *testing.T) {
	var gotPath, gotQuery string
	httpClient := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			gotPath = r.URL.Path
			gotQuery = r.URL.RawQuery
			return searchJSONResponse(`{
				"count": 2,
				"products": [
					{
						"code": "012345678905",
						"product_name": "Whole Cashews",
						"brands": "Planters",
						"generic_name": "Roasted cashews",
						"quantity": "16 oz",
						"product_type": "food"
					},
					{
						"code": "000111222333",
						"product_name": "Salted Cashews",
						"brands": "Planters",
						"quantity": "8 oz"
					}
				]
			}`), nil
		}),
	}
	client := &Client{BaseURL: "https://off.test", HTTPClient: httpClient}

	res, err := client.Search(context.Background(), "cashews", 1, 10)
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}
	if res == nil {
		t.Fatal("expected result")
	}
	if gotPath != "/cgi/search.pl" {
		t.Fatalf("expected /cgi/search.pl path, got %q", gotPath)
	}
	if !strings.Contains(gotQuery, "action=process") || !strings.Contains(gotQuery, "json=1") {
		t.Fatalf("expected action=process and json=1 in query, got %q", gotQuery)
	}
	if !strings.Contains(gotQuery, "search_terms=cashews") {
		t.Fatalf("expected search_terms in query, got %q", gotQuery)
	}
	if !strings.Contains(gotQuery, "page=1") || !strings.Contains(gotQuery, "page_size=10") {
		t.Fatalf("expected page/page_size in query, got %q", gotQuery)
	}
	if !strings.Contains(gotQuery, "fields=") {
		t.Fatalf("expected fields projection in query, got %q", gotQuery)
	}
	if res.Count != 2 {
		t.Fatalf("expected count 2, got %d", res.Count)
	}
	if len(res.Results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(res.Results))
	}
	if res.Results[0].Barcode != "012345678905" || res.Results[0].Title != "Planters Whole Cashews" || res.Results[0].Measurement != "16 oz" || res.Results[0].Source != "OpenFoodFacts" {
		t.Fatalf("unexpected first result: %+v", res.Results[0])
	}
	if res.Results[1].Barcode != "000111222333" || res.Results[1].Title != "Planters Salted Cashews" {
		t.Fatalf("unexpected second result: %+v", res.Results[1])
	}
}

func TestSearchEmptyQuery(t *testing.T) {
	client := &Client{BaseURL: "https://off.test", HTTPClient: &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			t.Fatal("should not make HTTP request for empty query")
			return nil, nil
		}),
	}}
	res, err := client.Search(context.Background(), "   ", 1, 10)
	if err != nil || res != nil {
		t.Fatalf("expected (nil, nil) for empty query, got (%+v, %v)", res, err)
	}
}

func TestSearchUpstreamErrors(t *testing.T) {
	for _, status := range []int{http.StatusNotFound, http.StatusInternalServerError} {
		httpClient := &http.Client{
			Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: status,
					Status:     "error",
					Body:       io.NopCloser(strings.NewReader(`error`)),
				}, nil
			}),
		}
		client := &Client{BaseURL: "https://off.test", HTTPClient: httpClient}
		if _, err := client.Search(context.Background(), "cashews", 1, 10); err == nil {
			t.Fatalf("expected error on status %d", status)
		}
	}
}

func TestSearchRejectsUntrustedRedirect(t *testing.T) {
	httpClient := &http.Client{
		CheckRedirect: checkRedirect("https://world.openfoodfacts.org"),
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusFound,
				Header:     http.Header{"Location": []string{"https://evil.example.com/steal"}},
				Body:       io.NopCloser(strings.NewReader("")),
			}, nil
		}),
	}
	client := &Client{BaseURL: "https://world.openfoodfacts.org", HTTPClient: httpClient}
	if _, err := client.Search(context.Background(), "cashews", 1, 10); err == nil {
		t.Fatal("expected error when redirect targets an untrusted host")
	}
}

func TestSearchWithLanguage(t *testing.T) {
	httpClient := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return searchJSONResponse(`{
				"count": 1,
				"products": [
					{
						"code": "4001234567890",
						"product_name": "Organic Whole Milk",
						"product_name_de": "Bio Vollmilch",
						"brands": "Hof",
						"generic_name": "Whole milk",
						"generic_name_de": "Vollmilch",
						"quantity": "1 l",
						"product_type": "food"
					}
				]
			}`), nil
		}),
	}
	client := &Client{BaseURL: "https://off.test", HTTPClient: httpClient}

	resDE, err := client.SearchWithLanguage(context.Background(), "milk", 1, 10, "de-DE")
	if err != nil || resDE == nil || len(resDE.Results) != 1 {
		t.Fatalf("de search failed: res=%+v err=%v", resDE, err)
	}
	if resDE.Results[0].Title != "Hof Bio Vollmilch" || resDE.Results[0].Description != "Vollmilch" {
		t.Fatalf("de search got title=%q desc=%q", resDE.Results[0].Title, resDE.Results[0].Description)
	}

	resEN, err := client.SearchWithLanguage(context.Background(), "milk", 1, 10, "")
	if err != nil || resEN == nil || len(resEN.Results) != 1 {
		t.Fatalf("default search failed: res=%+v err=%v", resEN, err)
	}
	if resEN.Results[0].Title != "Hof Organic Whole Milk" || resEN.Results[0].Description != "Whole milk" {
		t.Fatalf("default search got title=%q desc=%q", resEN.Results[0].Title, resEN.Results[0].Description)
	}
}

func TestSearchClampsPageAndPageSize(t *testing.T) {
	var gotQuery string
	httpClient := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			gotQuery = r.URL.RawQuery
			return searchJSONResponse(`{"count": 0, "products": []}`), nil
		}),
	}
	client := &Client{BaseURL: "https://off.test", HTTPClient: httpClient}

	// page_size above 50 clamps to 50
	if _, err := client.Search(context.Background(), "x", 1, 100); err != nil {
		t.Fatalf("search failed: %v", err)
	}
	if !strings.Contains(gotQuery, "page_size=50") {
		t.Fatalf("expected page_size clamped to 50, got %q", gotQuery)
	}

	// page_size below 1 falls back to default 20
	if _, err := client.Search(context.Background(), "x", 1, 0); err != nil {
		t.Fatalf("search failed: %v", err)
	}
	if !strings.Contains(gotQuery, "page_size=20") {
		t.Fatalf("expected page_size default 20, got %q", gotQuery)
	}

	// page below 1 clamps to 1
	if _, err := client.Search(context.Background(), "x", 0, 10); err != nil {
		t.Fatalf("search failed: %v", err)
	}
	if !strings.Contains(gotQuery, "page=1") {
		t.Fatalf("expected page clamped to 1, got %q", gotQuery)
	}
}

func TestSearchNoMatches(t *testing.T) {
	httpClient := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return searchJSONResponse(`{"count": 0, "products": []}`), nil
		}),
	}
	client := &Client{BaseURL: "https://off.test", HTTPClient: httpClient}
	res, err := client.Search(context.Background(), "nonexistent", 1, 10)
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}
	if res == nil || res.Count != 0 || len(res.Results) != 0 {
		t.Fatalf("expected empty result, got %+v", res)
	}
}
