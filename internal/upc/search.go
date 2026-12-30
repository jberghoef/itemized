package upc

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"itemized/internal/domain"
)

// searchFields is the fixed field projection requested from the Open Food
// Facts search endpoint, keeping upstream payloads and LLM context small.
const searchFields = "code,product_name,brands,generic_name,quantity,categories,product_type"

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

// SearchWithLanguage queries Open Food Facts for products matching the given
// free-text query, preferring localized product_name_<lang> and
// generic_name_<lang> fields when lang normalizes to a supported Tier 1
// language code. page is clamped to at least 1; pageSize is clamped to
// 1..maxSearchPageSize, falling back to defaultSearchPageSize when below 1.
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

	base := strings.TrimRight(c.BaseURL, "/")
	if base == "" {
		base = DefaultOpenFoodFactsURL
	}
	endpoint := fmt.Sprintf("%s/api/v2/search?search_terms=%s&fields=%s&page=%d&page_size=%d",
		base, url.QueryEscape(query), url.QueryEscape(searchFields), page, pageSize)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Itemized/1.0 (self-hosted inventory)")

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

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("openfoodfacts returned %s", resp.Status)
	}

	var parsed offSearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, err
	}

	normLang := ""
	if strings.TrimSpace(lang) != "" {
		if code, err := domain.NormalizeLanguageCode(lang); err == nil {
			normLang = code
		}
	}

	results := make([]LookupResult, 0, len(parsed.Products))
	for _, raw := range parsed.Products {
		var prod offSearchProduct
		if err := json.Unmarshal(raw, &prod); err != nil {
			continue
		}
		var rawProd map[string]any
		if normLang != "" {
			_ = json.Unmarshal(raw, &rawProd)
		}

		title := ""
		desc := ""
		if normLang != "" {
			candidates := openFoodFactsLangCandidates(normLang)
			title = firstLocalizedString(rawProd, "product_name_", candidates)
			desc = firstLocalizedString(rawProd, "generic_name_", candidates)
		}
		if title == "" {
			title = strings.TrimSpace(prod.ProductName)
		}
		brands := strings.TrimSpace(prod.Brands)
		if brands != "" && title != "" && !strings.Contains(strings.ToLower(title), strings.ToLower(brands)) {
			title = brands + " " + title
		} else if title == "" {
			title = brands
		}
		if title == "" {
			continue
		}

		if desc == "" {
			desc = strings.TrimSpace(prod.GenericName)
		}
		if desc == "" {
			desc = strings.TrimSpace(prod.Categories)
		}

		barcode := strings.TrimSpace(prod.Code)

		source := sourceFromProductType(prod.ProductType)
		if source == "" && resp.Request != nil && resp.Request.URL != nil {
			source = sourceFromHost(resp.Request.URL.Hostname())
		}

		results = append(results, LookupResult{
			Barcode:     barcode,
			Title:       title,
			Description: desc,
			Measurement: strings.TrimSpace(prod.Quantity),
			Source:      source,
		})
	}

	return &SearchResult{Count: parsed.Count, Results: results}, nil
}
