package upc

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// searchFields is the fixed field projection requested from the Open Food
// Facts search endpoint, keeping upstream payloads and LLM context small.
// Localized name fields are included so Dutch names can be preferred.
const searchFields = "code,product_name,product_name_nl,product_name_en,brands,generic_name,generic_name_nl,generic_name_en,quantity,categories,product_type"

// maxSearchPageSize caps the page_size sent upstream.
const maxSearchPageSize = 50

// defaultSearchPageSize is used when page_size is below 1.
const defaultSearchPageSize = 20

type offSearchResponse struct {
	Count    int               `json:"count"`
	Products []json.RawMessage `json:"products"`
}

// offSearchProduct embeds offProduct and adds the code field that search
// results carry but barcode lookups take from the URL path instead.
type offSearchProduct struct {
	offProduct
	Code string `json:"code"`
}

// SearchResult holds the outcome of a text search: the upstream total count
// and the page of results mapped to the LookupResult shape.
type SearchResult struct {
	Count   int            `json:"count"`
	Results []LookupResult `json:"results"`
}

// Search queries Open Food Facts for products matching the given free-text
// query using default fields.
func (c *Client) Search(ctx context.Context, query string, page, pageSize int) (*SearchResult, error) {
	return c.SearchWithLanguage(ctx, query, page, pageSize, "")
}

// SearchWithLanguage performs a full-text search against Open Food Facts via
// /cgi/search.pl (the /api/v2/search endpoint only supports structured
// filters, not free text). Names prefer localized product_name_<lang> fields
// when lang normalizes to a supported language, then Dutch, the
// unlocalized field, then English. page is clamped to at least 1; pageSize is
// clamped to 1..maxSearchPageSize, falling back to defaultSearchPageSize when
// below 1. Successful responses (including empty ones) are cached; failures
// are not.
func (c *Client) SearchWithLanguage(ctx context.Context, query string, page, pageSize int, lang string) (*SearchResult, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, nil
	}
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = defaultSearchPageSize
	}
	if pageSize > maxSearchPageSize {
		pageSize = maxSearchPageSize
	}
	normLang := normalizeLang(lang)

	cacheKey := fmt.Sprintf("search:%s:%d:%d:%s", normLang, page, pageSize, query)
	if cached, ok := c.cache.get(cacheKey); ok {
		res, _ := cached.(*SearchResult)
		return res, nil
	}

	base := strings.TrimRight(c.BaseURL, "/")
	if base == "" {
		base = DefaultOpenFoodFactsURL
	}
	endpoint := fmt.Sprintf("%s/cgi/search.pl?action=process&json=1&search_terms=%s&fields=%s&page=%d&page_size=%d",
		base, url.QueryEscape(query), url.QueryEscape(searchFields), page, pageSize)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", c.userAgent())

	httpClient := c.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{
			Timeout:       8 * time.Second,
			CheckRedirect: checkRedirect(base),
		}
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusTooManyRequests {
		return nil, fmt.Errorf("%w: %s", ErrRateLimited, resp.Status)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("openfoodfacts returned %s", resp.Status)
	}

	var parsed offSearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, err
	}

	source := ""
	if resp.Request != nil && resp.Request.URL != nil {
		source = sourceFromHost(resp.Request.URL.Hostname())
	}

	results := make([]LookupResult, 0, len(parsed.Products))
	for _, raw := range parsed.Products {
		var prod offSearchProduct
		if err := json.Unmarshal(raw, &prod); err != nil {
			continue
		}
		var rawProd map[string]any
		_ = json.Unmarshal(raw, &rawProd)

		prodSource := sourceFromProductType(prod.ProductType)
		if prodSource == "" {
			prodSource = source
		}

		if res := mapOffProduct(rawProd, prod.offProduct, normLang, strings.TrimSpace(prod.Code), prodSource); res != nil {
			results = append(results, *res)
		}
	}

	result := &SearchResult{Count: parsed.Count, Results: results}
	if parsed.Count == 0 {
		c.cache.set(cacheKey, result, searchMissTTL)
	} else {
		c.cache.set(cacheKey, result, searchHitTTL)
	}
	return result, nil
}
