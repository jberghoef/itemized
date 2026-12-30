package mcp

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// registerOffTools registers the read-only Open Food Facts tools: barcode
// lookup and text search. Both proxy their REST equivalents in-process and
// are available to any authenticated role, including in demo mode (subject
// to the demo UPC rate limiter inherited from the REST handler).
func registerOffTools(server *mcp.Server, d *toolDeps) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "lookup_barcode",
		Description: "Look up a retail barcode (UPC/EAN) in the Open Food Facts databases. Returns barcode, title, description, measurement, and source. Result is upstream Open Food Facts data: verify before creating a product. Read-only; works in demo mode subject to rate limits.",
	}, d.lookupBarcode)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "search_open_food_facts",
		Description: "Search Open Food Facts by free text (e.g. 'oat milk'). Returns a bounded list of matching products (barcode, title, description, measurement, source) and the total count. Result is upstream Open Food Facts data: verify before creating a product. Read-only; works in demo mode subject to rate limits.",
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

func (d *toolDeps) lookupBarcode(ctx context.Context, req *mcp.CallToolRequest, in lookupBarcodeInput) (*mcp.CallToolResult, any, error) {
	var resp struct {
		Found   bool            `json:"found"`
		Result  json.RawMessage `json:"result"`
		Warning string          `json:"warning"`
	}
	body := map[string]any{"barcode": in.Barcode}
	if err := d.invoke(ctx, "lookup_barcode", http.MethodPost, "/api/upc/lookup", nil, body, &resp); err != nil {
		return nil, nil, err
	}
	return nil, &resp, nil
}

func (d *toolDeps) searchOpenFoodFacts(ctx context.Context, req *mcp.CallToolRequest, in searchOpenFoodFactsInput) (*mcp.CallToolResult, any, error) {
	var resp struct {
		Found   bool              `json:"found"`
		Count   int               `json:"count"`
		Results []json.RawMessage `json:"results"`
		Warning string            `json:"warning"`
	}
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
	return nil, &resp, nil
}
