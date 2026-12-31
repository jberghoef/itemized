package upc

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

// newCountingClient returns a cached production-style client (NewClient) whose
// transport counts requests and delegates to handler.
func newCountingClient(t *testing.T, handler roundTripFunc) (*Client, *int) {
	t.Helper()
	calls := 0
	client := NewClient()
	client.BaseURL = "https://off.test"
	client.HTTPClient = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			calls++
			return handler(r)
		}),
	}
	return client, &calls
}

func errorResponse(status int) *http.Response {
	return &http.Response{
		StatusCode: status,
		Status:     fmt.Sprintf("%d %s", status, http.StatusText(status)),
		Body:       io.NopCloser(strings.NewReader(`error`)),
	}
}

func TestLookupCachesHits(t *testing.T) {
	client, calls := newCountingClient(t, func(r *http.Request) (*http.Response, error) {
		return jsonResponse(`{"status":1,"product":{"product_name":"Whole Cashews","brands":"Planters","quantity":"16 oz","product_type":"food"}}`), nil
	})
	first, err := client.Lookup(context.Background(), "012345678905")
	if err != nil || first == nil {
		t.Fatalf("first lookup: %+v err=%v", first, err)
	}
	second, err := client.Lookup(context.Background(), "012345678905")
	if err != nil || second == nil || second.Title != first.Title {
		t.Fatalf("second lookup: %+v err=%v", second, err)
	}
	if *calls != 1 {
		t.Fatalf("expected 1 upstream call for 2 cached lookups, got %d", *calls)
	}
}

func TestLookupCachesNotFoundShorter(t *testing.T) {
	client, calls := newCountingClient(t, func(r *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusNotFound,
			Body:       io.NopCloser(strings.NewReader(`{"status":0}`)),
		}, nil
	})
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	client.cache.now = func() time.Time { return now }

	for i := 0; i < 2; i++ {
		res, err := client.Lookup(context.Background(), "000000000000")
		if err != nil || res != nil {
			t.Fatalf("lookup %d: res=%+v err=%v", i, res, err)
		}
	}
	if *calls != 1 {
		t.Fatalf("expected not-found to be cached, got %d calls", *calls)
	}

	// After the short miss TTL the barcode is looked up upstream again.
	now = now.Add(lookupMissTTL + time.Second)
	if _, err := client.Lookup(context.Background(), "000000000000"); err != nil {
		t.Fatalf("lookup after miss TTL: %v", err)
	}
	if *calls != 2 {
		t.Fatalf("expected re-lookup after miss TTL, got %d calls", *calls)
	}

	// But a hit is still cached well past the miss TTL.
	client2, calls2 := newCountingClient(t, func(r *http.Request) (*http.Response, error) {
		return jsonResponse(`{"status":1,"product":{"product_name":"Whole Cashews","product_type":"food"}}`), nil
	})
	now2 := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	client2.cache.now = func() time.Time { return now2 }
	if _, err := client2.Lookup(context.Background(), "012345678905"); err != nil {
		t.Fatal(err)
	}
	now2 = now2.Add(lookupMissTTL + time.Hour)
	if _, err := client2.Lookup(context.Background(), "012345678905"); err != nil {
		t.Fatal(err)
	}
	if *calls2 != 1 {
		t.Fatalf("expected hit to stay cached past miss TTL, got %d calls", *calls2)
	}
}

func TestLookupNeverCachesFailures(t *testing.T) {
	client, calls := newCountingClient(t, func(r *http.Request) (*http.Response, error) {
		return errorResponse(http.StatusInternalServerError), nil
	})
	for i := 0; i < 2; i++ {
		if _, err := client.Lookup(context.Background(), "012345678905"); err == nil {
			t.Fatalf("lookup %d: expected error", i)
		}
	}
	// Each failed lookup makes maxAttempts transport calls (one retry) and
	// is still not cached, so the second lookup hits upstream again.
	if *calls != 2*maxAttempts {
		t.Fatalf("expected failures not to be cached (%d attempts per lookup), got %d calls", maxAttempts, *calls)
	}
}

func TestSearchCachesResults(t *testing.T) {
	client, calls := newCountingClient(t, func(r *http.Request) (*http.Response, error) {
		return searchJSONResponse(`{"count":1,"products":[{"code":"012345678905","product_name":"Whole Cashews","product_type":"food"}]}`), nil
	})
	for i := 0; i < 2; i++ {
		res, err := client.Search(context.Background(), "cashews", 1, 10)
		if err != nil || res == nil || res.Count != 1 {
			t.Fatalf("search %d: %+v err=%v", i, res, err)
		}
	}
	if *calls != 1 {
		t.Fatalf("expected 1 upstream call for 2 cached searches, got %d", *calls)
	}
	// A different page is a different cache entry.
	if _, err := client.Search(context.Background(), "cashews", 2, 10); err != nil {
		t.Fatal(err)
	}
	if *calls != 2 {
		t.Fatalf("expected page 2 to be a separate cache entry, got %d calls", *calls)
	}
}

func TestRateLimitError(t *testing.T) {
	client, _ := newCountingClient(t, func(r *http.Request) (*http.Response, error) {
		return errorResponse(http.StatusTooManyRequests), nil
	})
	_, err := client.Lookup(context.Background(), "012345678905")
	if !IsRateLimited(err) {
		t.Fatalf("expected ErrRateLimited, got %v", err)
	}
	_, err = client.Search(context.Background(), "cashews", 1, 10)
	if !IsRateLimited(err) {
		t.Fatalf("search: expected ErrRateLimited, got %v", err)
	}
	if !errors.Is(err, ErrRateLimited) {
		t.Fatal("errors.Is failed")
	}
}

func TestUserAgentSent(t *testing.T) {
	var gotUA string
	client := &Client{
		BaseURL: "https://off.test",
		HTTPClient: &http.Client{
			Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				gotUA = r.Header.Get("User-Agent")
				return jsonResponse(`{"status":1,"product":{"product_name":"X","product_type":"food"}}`), nil
			}),
		},
	}
	if _, err := client.Lookup(context.Background(), "012345678905"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(gotUA, "Itemized") {
		t.Fatalf("default User-Agent %q does not identify the app", gotUA)
	}
	client.UserAgent = "Itemized/1.2.3 (test)"
	if _, err := client.Search(context.Background(), "x", 1, 5); err != nil {
		t.Fatal(err)
	}
	if gotUA != "Itemized/1.2.3 (test)" {
		t.Fatalf("custom User-Agent not sent, got %q", gotUA)
	}
}

func TestCachePurgesExpiredWhenFull(t *testing.T) {
	client, _ := newCountingClient(t, func(r *http.Request) (*http.Response, error) {
		return jsonResponse(`{"status":0}`), nil
	})
	cache := client.cache
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	cache.now = func() time.Time { return now }

	for i := 0; i < maxCacheEntries; i++ {
		cache.set(fmt.Sprintf("lookup::%012d", i), (*LookupResult)(nil), lookupMissTTL)
	}
	if len(cache.m) != maxCacheEntries {
		t.Fatalf("cache len = %d, want %d", len(cache.m), maxCacheEntries)
	}

	// All entries expire; one more set must purge them instead of growing.
	now = now.Add(lookupMissTTL + time.Second)
	cache.set("lookup::999999999999", (*LookupResult)(nil), lookupMissTTL)
	if len(cache.m) != 1 {
		t.Fatalf("expected expired entries to be purged, cache len = %d", len(cache.m))
	}

	// Fresh entries are kept: refill, then add within the TTL window. The purge
	// only removes expired entries, so the map may sit just above the cap.
	for i := 0; i < maxCacheEntries; i++ {
		cache.set(fmt.Sprintf("lookup::%012d", i), (*LookupResult)(nil), lookupHitTTL)
	}
	cache.set("lookup::888888888888", (*LookupResult)(nil), lookupHitTTL)
	if len(cache.m) != maxCacheEntries+2 {
		t.Fatalf("fresh entries must be kept, cache len = %d", len(cache.m))
	}
	if _, ok := cache.get("lookup::000000000000"); !ok {
		t.Fatal("fresh entry was purged")
	}
}

func TestSearchNonJSONBodyIsErrorAndNotCached(t *testing.T) {
	// OFF occasionally answers 200 with an HTML "account required" page
	// during request bursts; that must surface as an error and never be cached.
	client, calls := newCountingClient(t, func(r *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Status:     "200 OK",
			Header:     http.Header{"Content-Type": []string{"text/html"}},
			Body:       io.NopCloser(strings.NewReader(`<html>Page accessible to users with an Open Food Facts account</html>`)),
		}, nil
	})
	for i := 0; i < 2; i++ {
		if _, err := client.Search(context.Background(), "hagelslag puur", 1, 20); err == nil {
			t.Fatalf("search %d: expected decode error for HTML body", i)
		}
	}
	if *calls != 2 {
		t.Fatalf("HTML-body responses must not be cached, got %d calls", *calls)
	}
	if _, err := client.Lookup(context.Background(), "3017620422003"); err == nil {
		t.Fatal("lookup: expected decode error for HTML body")
	}
}
