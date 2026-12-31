package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"itemized/internal/upc"
)

// registerOffTools registers the read-only Open Food Facts tools: barcode
// lookup and full-text search. Both proxy their REST equivalents in-process
// and are available to any authenticated role, including in demo mode
// (subject to the demo UPC rate limiter inherited from the REST handler).
func registerOffTools(server *mcp.Server, d *toolDeps) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "lookup_barcode",
		Description: "Look up a retail barcode (EAN-8, UPC-A, EAN-13 or GTIN-14) in the Open Food Facts databases. Returns found=true plus the product with separate barcode, title, brand, name, description, measurement, quantity_value, quantity_unit and source fields. quantity_unit uses the units create_product/create_variant accept; when it is \"ct\" the quantity is a piece count, so fill in count_value and count_unit (not weight/volume) when creating a product or variant. Returns found=false with invalid_barcode=true and a reason when the barcode fails length/digit/check-digit validation, and found=false with in_store_barcode=true and a reason for shop-assigned codes (13 digits starting with 20-29, 12 digits starting with 2); both make no upstream request, so ask for a new scan or describe the product instead. Returns a tool error when Open Food Facts is unavailable or rate limited (a server error or timeout is retried once automatically; rate limiting is not). Result is upstream Open Food Facts data: verify before creating a product. Read-only; works in demo mode subject to rate limits.",
	}, d.lookupBarcode)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "search_open_food_facts",
		Description: "Full-text search of Open Food Facts (e.g. 'hagelslag puur' or 'Albert Heijn halfvolle melk'). Returns found, the total count, and a page of matching products with barcode, title, brand, name, description, measurement, quantity_value, quantity_unit and source; the barcode is left empty for shop-assigned in-store codes, which Open Food Facts cannot resolve. quantity_unit uses the units create_product/create_variant accept; \"ct\" means a piece count, so fill in count_value and count_unit (not weight/volume) when creating a product or variant. found=false only when Open Food Facts answered with no matches; results is then an empty list. Accepts query (required), page (default 1) and page_size (default 20, max 50). Open Food Facts intermittently refuses anonymous searches with a server error; such errors and timeouts are retried once automatically (the retry counts towards OFF's limit of about 10 searches per minute per IP), while rate limiting is reported without a retry. Returns a tool error when Open Food Facts is unavailable or rate limited. Result is upstream Open Food Facts data: verify before creating a product. Read-only; works in demo mode subject to rate limits.",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"query":     map[string]any{"type": "string", "description": "Search query (required)"},
				"page":      map[string]any{"type": "integer", "description": "Page number (default 1, minimum 1)", "default": 1, "minimum": 1},
				"page_size": map[string]any{"type": "integer", "description": "Results per page (default 20, clamped to 1-50)", "default": 20, "minimum": 1, "maximum": 50},
			},
			"required":             []string{"query"},
			"additionalProperties": false,
		},
	}, d.searchOpenFoodFacts)
}

type lookupBarcodeInput struct {
	Barcode string `json:"barcode" jsonschema:"Retail barcode (UPC/EAN) to look up"`
}

type searchOpenFoodFactsInput struct {
	Query    string `json:"query" jsonschema:"Search query (required)"`
	Page     int    `json:"page,omitempty" jsonschema:"Page number (default 1, minimum 1)"`
	PageSize int    `json:"page_size,omitempty" jsonschema:"Results per page (default 20, clamped to 1-50)"`
}

// offLookupOutput is the lookup_barcode tool result. Invalid and in-store
// barcodes are normal results (not tool errors) so the assistant can ask for
// a new scan or describe the product.
type offLookupOutput struct {
	Found          bool            `json:"found"`
	Result         json.RawMessage `json:"result,omitempty"`
	InvalidBarcode bool            `json:"invalid_barcode,omitempty"`
	InStoreBarcode bool            `json:"in_store_barcode,omitempty"`
	Barcode        string          `json:"barcode,omitempty"`
	Reason         string          `json:"reason,omitempty"`
}

// offSearchOutput is the search_open_food_facts tool result; Results is always
// a list, never null.
type offSearchOutput struct {
	Found   bool              `json:"found"`
	Count   int               `json:"count"`
	Results []json.RawMessage `json:"results"`
}

// offRESTResponse is the shared shape of the /api/upc REST responses,
// including the error_kind the handlers add on upstream failure.
type offRESTResponse struct {
	Found     bool              `json:"found"`
	Result    json.RawMessage   `json:"result"`
	Count     int               `json:"count"`
	Results   []json.RawMessage `json:"results"`
	Warning   string            `json:"warning"`
	ErrorKind string            `json:"error_kind"`
}

// offUnavailableError builds the tool error returned when Open Food Facts
// could not answer, distinguishing "too many requests" (wait, do not retry
// now) from a plain outage (trying again later makes sense).
func offUnavailableError(tool, errorKind string) error {
	if errorKind == "rate_limited" {
		return fmt.Errorf("%s failed: Open Food Facts is rate limiting requests right now (about 15 lookups and 10 searches per minute per IP, automatic retries included); wait about a minute and try again", tool)
	}
	return fmt.Errorf("%s failed: Open Food Facts is unavailable right now (server error or timeout, also after one automatic retry); trying again in a few minutes may work", tool)
}

func (d *toolDeps) lookupBarcode(ctx context.Context, req *mcp.CallToolRequest, in lookupBarcodeInput) (*mcp.CallToolResult, any, error) {
	barcode := strings.TrimSpace(in.Barcode)
	if err := upc.ValidateBarcode(barcode); err != nil {
		return nil, &offLookupOutput{Found: false, InvalidBarcode: true, Barcode: barcode, Reason: err.Error()}, nil
	}
	if upc.IsInStoreBarcode(barcode) {
		// Shop-assigned code: OFF may hold an unrelated product under the
		// same code, so never ask upstream; the shop decides what it means.
		return nil, &offLookupOutput{
			Found:          false,
			InStoreBarcode: true,
			Barcode:        barcode,
			Reason:         "in-store barcode: 13-digit codes starting with 20-29 and 12-digit codes starting with 2 are assigned by individual shops (e.g. on weighed products), so Open Food Facts cannot identify the product; describe the product instead",
		}, nil
	}
	var resp offRESTResponse
	body := map[string]any{"barcode": barcode}
	if err := d.invoke(ctx, "lookup_barcode", http.MethodPost, "/api/upc/lookup", nil, body, &resp); err != nil {
		return nil, nil, err
	}
	if resp.Warning != "" {
		return nil, nil, offUnavailableError("lookup_barcode", resp.ErrorKind)
	}
	return nil, &offLookupOutput{Found: resp.Found, Result: resp.Result}, nil
}

func (d *toolDeps) searchOpenFoodFacts(ctx context.Context, req *mcp.CallToolRequest, in searchOpenFoodFactsInput) (*mcp.CallToolResult, any, error) {
	var resp offRESTResponse
	body := map[string]any{"query": in.Query}
	if in.Page > 0 {
		body["page"] = in.Page
	}
	if in.PageSize > 0 {
		body["page_size"] = in.PageSize
	}
	if err := d.invoke(ctx, "search_open_food_facts", http.MethodPost, "/api/upc/search", nil, body, &resp); err != nil {
		return nil, nil, err
	}
	if resp.Warning != "" {
		return nil, nil, offUnavailableError("search_open_food_facts", resp.ErrorKind)
	}
	if resp.Results == nil {
		resp.Results = []json.RawMessage{}
	}
	// Shop-assigned in-store codes can show up in search results; they mean
	// nothing outside their shop, so leave the barcode out but keep the
	// product.
	for i, raw := range resp.Results {
		var res upc.LookupResult
		if err := json.Unmarshal(raw, &res); err != nil {
			continue
		}
		if upc.IsInStoreBarcode(res.Barcode) {
			res.Barcode = ""
			if buf, err := json.Marshal(res); err == nil {
				resp.Results[i] = buf
			}
		}
	}
	return nil, &offSearchOutput{Found: resp.Found, Count: resp.Count, Results: resp.Results}, nil
}
