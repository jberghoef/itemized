package upc

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
)

const cashewsSearchBody = `{
	"count": 1,
	"products": [
		{"code": "012345678905", "product_name": "Whole Cashews", "brands": "Planters", "quantity": "16 oz", "product_type": "food"}
	]
}`

// TestSearchRetriesOnceOnServerError: a 5xx is retried once after a short
// pause and the retry's answer is used.
func TestSearchRetriesOnceOnServerError(t *testing.T) {
	requests := 0
	httpClient := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			requests++
			if requests == 1 {
				return errorResponse(http.StatusServiceUnavailable), nil
			}
			return searchJSONResponse(cashewsSearchBody), nil
		}),
	}
	client := &Client{BaseURL: "https://off.test", HTTPClient: httpClient}
	res, err := client.Search(context.Background(), "cashews", 1, 10)
	if err != nil {
		t.Fatalf("Search after retry failed: %v", err)
	}
	if requests != 2 {
		t.Fatalf("expected 2 attempts (one retry), got %d", requests)
	}
	if res == nil || len(res.Results) != 1 || res.Results[0].Title != "Planters Whole Cashews" {
		t.Fatalf("unexpected result after retry: %+v", res)
	}
}

// TestSearchTwoServerErrorsInARowFail: two 5xx in a row are an error that
// carries the status code and attempt duration, after exactly one retry.
func TestSearchTwoServerErrorsInARowFail(t *testing.T) {
	requests := 0
	httpClient := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			requests++
			return errorResponse(http.StatusInternalServerError), nil
		}),
	}
	client := &Client{BaseURL: "https://off.test", HTTPClient: httpClient}
	_, err := client.Search(context.Background(), "cashews", 1, 10)
	if err == nil {
		t.Fatal("expected error after two 500s")
	}
	if requests != maxAttempts {
		t.Fatalf("expected %d attempts (one retry), got %d", maxAttempts, requests)
	}
	if !strings.Contains(err.Error(), "500") {
		t.Errorf("error should carry the status code, got %v", err)
	}
	if !strings.Contains(err.Error(), "after") {
		t.Errorf("error should carry the attempt duration, got %v", err)
	}
}

// TestSearchRateLimitIsNeverRetried: a 429 is OFF limiting us, so it is
// reported immediately without a retry.
func TestSearchRateLimitIsNeverRetried(t *testing.T) {
	requests := 0
	httpClient := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			requests++
			return errorResponse(http.StatusTooManyRequests), nil
		}),
	}
	client := &Client{BaseURL: "https://off.test", HTTPClient: httpClient}
	_, err := client.Search(context.Background(), "cashews", 1, 10)
	if !IsRateLimited(err) {
		t.Fatalf("expected rate-limit error, got %v", err)
	}
	if requests != 1 {
		t.Fatalf("a rate-limited request must not be retried, got %d requests", requests)
	}
}

// TestSearchRetriesOnceOnTransportError: a timeout (transport error) is
// retried once; the retry counts towards OFF's per-minute search limit like
// any other request.
func TestSearchRetriesOnceOnTransportError(t *testing.T) {
	requests := 0
	httpClient := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			requests++
			if requests == 1 {
				return nil, context.DeadlineExceeded // simulates our timeout
			}
			return searchJSONResponse(cashewsSearchBody), nil
		}),
	}
	client := &Client{BaseURL: "https://off.test", HTTPClient: httpClient}
	res, err := client.Search(context.Background(), "cashews", 1, 10)
	if err != nil {
		t.Fatalf("Search after timeout retry failed: %v", err)
	}
	if requests != 2 {
		t.Fatalf("expected 2 attempts (one retry), got %d", requests)
	}
	if res == nil || len(res.Results) != 1 {
		t.Fatalf("unexpected result after retry: %+v", res)
	}
}

// TestLookupRetriesOnceOnServerError: the lookup path gets the same single
// retry for server errors.
func TestLookupRetriesOnceOnServerError(t *testing.T) {
	requests := 0
	httpClient := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			requests++
			if requests == 1 {
				return errorResponse(http.StatusBadGateway), nil
			}
			return productResponse("food"), nil
		}),
	}
	client := &Client{BaseURL: "https://off.test", HTTPClient: httpClient}
	res, err := client.Lookup(context.Background(), "012345678905")
	if err != nil {
		t.Fatalf("Lookup after retry failed: %v", err)
	}
	if requests != 2 {
		t.Fatalf("expected 2 attempts (one retry), got %d", requests)
	}
	if res == nil || res.Title != "Planters Whole Cashews" {
		t.Fatalf("unexpected result after retry: %+v", res)
	}
}

// TestLookupRateLimitIsNeverRetriedAndWrapsErrRateLimited keeps the 429 path
// intact for lookups.
func TestLookupRateLimitIsNeverRetried(t *testing.T) {
	requests := 0
	httpClient := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			requests++
			return errorResponse(http.StatusTooManyRequests), nil
		}),
	}
	client := &Client{BaseURL: "https://off.test", HTTPClient: httpClient}
	_, err := client.Lookup(context.Background(), "012345678905")
	if !errors.Is(err, ErrRateLimited) {
		t.Fatalf("expected ErrRateLimited, got %v", err)
	}
	if requests != 1 {
		t.Fatalf("a rate-limited request must not be retried, got %d requests", requests)
	}
}
