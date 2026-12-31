package upc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"itemized/internal/domain"
)

const DefaultOpenFoodFactsURL = "https://world.openfoodfacts.org"

// DefaultUserAgent identifies the app to Open Food Facts, as its API etiquette
// asks; cmd/itemized overrides it with the build version.
const DefaultUserAgent = "Itemized (self-hosted inventory; https://github.com/jberghoef/itemized)"

// ErrRateLimited marks Open Food Facts 429 (too many requests) responses so
// callers can tell "slow down and retry" apart from a plain outage.
var ErrRateLimited = errors.New("openfoodfacts rate limited")

// IsRateLimited reports whether err is (or wraps) an OFF rate-limit error.
func IsRateLimited(err error) bool { return errors.Is(err, ErrRateLimited) }

// maxLookupRedirects bounds how many redirect hops a lookup may follow.
const maxLookupRedirects = 5

var trustedOpenFactsDomains = []string{
	"openfoodfacts.org",
	"openbeautyfacts.org",
	"openproductsfacts.org",
	"openpetfoodfacts.org",
}

type LookupResult struct {
	Barcode     string `json:"barcode"`
	Title       string `json:"title"`
	Brand       string `json:"brand,omitempty"`
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
	Measurement string `json:"measurement,omitempty"`
	// QuantityValue and QuantityUnit are the parsed quantity; QuantityUnit
	// uses units accepted by create_product/create_variant and is empty when
	// unknown. Measurement keeps the raw upstream string.
	QuantityValue *float64 `json:"quantity_value,omitempty"`
	QuantityUnit  string   `json:"quantity_unit,omitempty"`
	Source        string   `json:"source,omitempty"`
}

type Client struct {
	BaseURL    string
	HTTPClient *http.Client
	// UserAgent is sent to Open Food Facts; empty falls back to DefaultUserAgent.
	UserAgent string
	// cache holds successful responses and short-lived "not found" entries.
	// nil disables caching (struct-literal clients in tests).
	cache *responseCache
}

func NewClient() *Client {
	return &Client{
		BaseURL: DefaultOpenFoodFactsURL,
		HTTPClient: &http.Client{
			Timeout:       8 * time.Second,
			CheckRedirect: checkRedirect(DefaultOpenFoodFactsURL),
		},
		cache: newResponseCache(),
	}
}

func (c *Client) userAgent() string {
	if ua := strings.TrimSpace(c.UserAgent); ua != "" {
		return ua
	}
	return DefaultUserAgent
}

// checkRedirect builds a redirect policy that follows at most maxLookupRedirects
// hops and only permits the configured base host or HTTPS hosts within the
// trusted Open Facts family.
func checkRedirect(baseURL string) func(*http.Request, []*http.Request) error {
	baseHost := ""
	if u, err := url.Parse(baseURL); err == nil {
		baseHost = strings.ToLower(u.Hostname())
	}
	return func(req *http.Request, via []*http.Request) error {
		if len(via) >= maxLookupRedirects {
			return fmt.Errorf("stopped after %d redirects", maxLookupRedirects)
		}
		if req == nil || req.URL == nil {
			return fmt.Errorf("redirect to invalid URL")
		}
		host := strings.ToLower(req.URL.Hostname())
		if host == "" {
			return fmt.Errorf("redirect to empty host")
		}
		if baseHost != "" && host == baseHost {
			return nil
		}
		if req.URL.Scheme == "https" && isTrustedOpenFactsHost(host) {
			return nil
		}
		return fmt.Errorf("redirect to untrusted host %q", host)
	}
}

func isTrustedOpenFactsHost(host string) bool {
	for _, domain := range trustedOpenFactsDomains {
		if host == domain || strings.HasSuffix(host, "."+domain) {
			return true
		}
	}
	return false
}

func sourceFromProductType(productType string) string {
	switch strings.ToLower(strings.TrimSpace(productType)) {
	case "food":
		return "OpenFoodFacts"
	case "beauty":
		return "OpenBeautyFacts"
	case "product":
		return "OpenProductsFacts"
	case "petfood":
		return "OpenPetFoodFacts"
	default:
		return ""
	}
}

func sourceFromHost(host string) string {
	host = strings.ToLower(host)
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	for _, domain := range trustedOpenFactsDomains {
		if host == domain || strings.HasSuffix(host, "."+domain) {
			switch domain {
			case "openfoodfacts.org":
				return "OpenFoodFacts"
			case "openbeautyfacts.org":
				return "OpenBeautyFacts"
			case "openproductsfacts.org":
				return "OpenProductsFacts"
			case "openpetfoodfacts.org":
				return "OpenPetFoodFacts"
			}
		}
	}
	return ""
}

type offResponse struct {
	Status  int             `json:"status"`
	Product json.RawMessage `json:"product"`
}

func normalizeLang(lang string) string {
	if code, err := domain.NormalizeLanguageCode(strings.TrimSpace(lang)); err == nil {
		return code
	}
	return ""
}

// Lookup queries OpenFoodFacts for the given retail barcode using default fields.
// Returns (nil, nil) when the barcode is not found.
func (c *Client) Lookup(ctx context.Context, barcode string) (*LookupResult, error) {
	return c.LookupWithLanguage(ctx, barcode, "")
}

// LookupWithLanguage queries OpenFoodFacts for the given retail barcode,
// preferring localized product_name_<lang> fields when lang normalizes to a
// supported language, then Dutch, the unlocalized field, then English.
// Successful results and "not found" answers are cached; failures are not.
func (c *Client) LookupWithLanguage(ctx context.Context, barcode, lang string) (*LookupResult, error) {
	barcode = strings.TrimSpace(barcode)
	if barcode == "" {
		return nil, nil
	}
	normLang := normalizeLang(lang)
	cacheKey := "lookup:" + normLang + ":" + barcode
	if cached, ok := c.cache.get(cacheKey); ok {
		res, _ := cached.(*LookupResult)
		return res, nil
	}
	base := strings.TrimRight(c.BaseURL, "/")
	if base == "" {
		base = DefaultOpenFoodFactsURL
	}
	endpoint := fmt.Sprintf("%s/api/v2/product/%s.json?product_type=all", base, url.PathEscape(barcode))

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

	if resp.StatusCode == http.StatusNotFound {
		c.cache.set(cacheKey, (*LookupResult)(nil), lookupMissTTL)
		return nil, nil
	}
	if resp.StatusCode == http.StatusTooManyRequests {
		return nil, fmt.Errorf("%w: %s", ErrRateLimited, resp.Status)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("openfoodfacts returned %s", resp.Status)
	}

	var parsed offResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, err
	}
	if parsed.Status != 1 {
		c.cache.set(cacheKey, (*LookupResult)(nil), lookupMissTTL)
		return nil, nil
	}

	var prod offProduct
	var rawProd map[string]any
	if len(parsed.Product) > 0 {
		if err := json.Unmarshal(parsed.Product, &prod); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(parsed.Product, &rawProd)
	}

	source := sourceFromProductType(prod.ProductType)
	if source == "" && resp.Request != nil && resp.Request.URL != nil {
		source = sourceFromHost(resp.Request.URL.Hostname())
	}

	res := mapOffProduct(rawProd, prod, normLang, barcode, source)
	if res == nil {
		c.cache.set(cacheKey, (*LookupResult)(nil), lookupMissTTL)
		return nil, nil
	}
	c.cache.set(cacheKey, res, lookupHitTTL)
	return res, nil
}

func openFoodFactsLangCandidates(normLang string) []string {
	primary := domain.PrimaryLanguageSubtag(normLang)
	if primary == "" {
		return nil
	}
	if normLang == "nb" {
		return []string{"nb", "no"}
	}
	return []string{primary}
}
