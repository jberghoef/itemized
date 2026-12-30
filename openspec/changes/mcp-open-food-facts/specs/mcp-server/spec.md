# Spec Delta: mcp-server

## MODIFIED Requirements

### Requirement: MCP tool surface
The MCP server SHALL expose tools for the common inventory operations and for creating, updating and deleting products, variants, barcodes, categories, locations and items. Tools SHALL invoke their corresponding REST API handlers in-process. Browser-only authentication flows, SSE events, binary image endpoints, label printing, store layouts, LLM/AI classification, settings management, notification management, custom field definition management and user administration SHALL NOT be included. UPC lookup and Open Food Facts search SHALL be included as read-only tools (see "MCP Open Food Facts tools").

#### Scenario: List tools returns available tools
- **WHEN** an authenticated client sends `tools/list` to the MCP endpoint
- **THEN** the system returns all tools available to the authenticated user's role, each with a name, description, and input schema

#### Scenario: Tool call executes shared business logic
- **WHEN** an authenticated client sends `tools/call` with a valid tool name and arguments
- **THEN** the system invokes the corresponding REST API handler in-process and returns the result as MCP tool output

#### Scenario: Unknown tool name returns error
- **WHEN** a client sends `tools/call` with an unrecognized tool name
- **THEN** the system returns a JSON-RPC error with code -32602 (invalid params)

#### Scenario: Invalid tool arguments return error
- **WHEN** a client sends `tools/call` with arguments that fail schema validation
- **THEN** the system returns a JSON-RPC error with code -32602 (invalid params) describing the validation failure

### Requirement: Demo mode supports read-only MCP tools
In demo mode, the MCP endpoint SHALL auto-authenticate as the demo user (same as REST endpoints via `requireAuthMiddleware`). Read-only MCP tools (list_products, get_product, list_categories, list_locations, search_products, list_items, list_shopping_list, get_summary, get_category, get_location, lookup_barcode, search_open_food_facts) SHALL work normally. Mutating MCP tools (consume_item, purchase_item, add_to_shopping_list, remove_from_shopping_list, create_product, update_product, delete_product, consume_next_item, consume_all_items, create_variant, update_variant, delete_variant, create_barcode, delete_barcode, create_category, update_category, delete_category, create_location, update_location, delete_location, create_items, update_item, delete_item, open_item, transfer_item) SHALL return a JSON-RPC error saying the operation is disabled in demo mode. This is deliberately stricter than REST, which allows catalog writes in demo mode.

#### Scenario: Read-only MCP tool works in demo mode
- **WHEN** demo mode is active and a client calls `list_products` via MCP
- **THEN** the system returns the demo inventory data

#### Scenario: Mutating MCP tool is rejected in demo mode
- **WHEN** demo mode is active and a client calls `consume_item` via MCP
- **THEN** the system returns a JSON-RPC error indicating the operation is disabled in demo mode

#### Scenario: New mutating MCP tool is rejected in demo mode
- **WHEN** demo mode is active and a client calls `create_product` via MCP
- **THEN** the system returns a JSON-RPC error indicating the operation is disabled in demo mode

### Requirement: Rate limiting on external-API MCP tools
MCP tools that call external APIs (UPC lookup, Open Food Facts search, LLM classification) SHALL respect the same rate limits as their REST API equivalents. In demo mode, the demo-mode rate limiters SHALL apply.

#### Scenario: MCP UPC lookup respects rate limits
- **WHEN** a client calls an external-API MCP tool (`lookup_barcode` or `search_open_food_facts`) exceeding the rate limit
- **THEN** the system returns a JSON-RPC error indicating rate limiting

## ADDED Requirements

### Requirement: MCP Open Food Facts tools
The MCP server SHALL expose two read-only tools, `lookup_barcode` and `search_open_food_facts`, that invoke the `POST /api/upc/lookup` and `POST /api/upc/search` REST handlers in-process with the caller's context. Both SHALL be available to any authenticated role, SHALL work in demo mode subject to the demo rate limiters, SHALL NOT mutate inventory, and SHALL return the REST response as tool output.

#### Scenario: Lookup barcode via MCP returns product data
- **WHEN** an authenticated client calls `lookup_barcode` with a barcode that exists in Open Food Facts
- **THEN** the system returns the lookup result with barcode, title, description, measurement, and source

#### Scenario: Lookup unknown barcode via MCP is not an error
- **WHEN** an authenticated client calls `lookup_barcode` with a barcode unknown to Open Food Facts or while the upstream is unavailable
- **THEN** the system returns the REST `{found: false}` result (with a warning when the upstream was unavailable) rather than a JSON-RPC error

#### Scenario: Search Open Food Facts via MCP returns bounded results
- **WHEN** an authenticated client calls `search_open_food_facts` with a query
- **THEN** the system returns the search results (each with barcode, title, description, measurement, and source) and the total count, with at most `page_size` entries per call

#### Scenario: Missing query fails schema validation
- **WHEN** a client calls `search_open_food_facts` without a `query` field
- **THEN** the system returns a JSON-RPC error with code -32602 (invalid params)

#### Scenario: Empty query string is rejected by the REST handler
- **WHEN** a client calls `search_open_food_facts` with `query: ""`
- **THEN** the system returns a tool error carrying the "query is required" message from `POST /api/upc/search` (HTTP 400), not a -32602 schema error

#### Scenario: Search page size and page are clamped
- **WHEN** a client calls `search_open_food_facts` with `page_size` greater than 50, `page_size` below 1, or `page` below 1
- **THEN** the system clamps `page_size` to at most 50 (default 20 when below 1) and `page` to at least 1, as the REST handler does

#### Scenario: Open Food Facts tools work in demo mode
- **WHEN** demo mode is active and a client calls `lookup_barcode` or `search_open_food_facts` within the rate limit
- **THEN** the system performs the upstream lookup or search and returns the result

#### Scenario: Open Food Facts tools respect the demo rate limit
- **WHEN** demo mode is active and a client exceeds the demo UPC rate limit via `lookup_barcode` or `search_open_food_facts`
- **THEN** the system returns a JSON-RPC error indicating rate limiting

#### Scenario: Member role can use Open Food Facts tools
- **WHEN** a member-role user calls `lookup_barcode` or `search_open_food_facts`
- **THEN** the system performs the operation and returns the result

#### Scenario: Open Food Facts tools are listed with their input schemas
- **WHEN** an authenticated client sends `tools/list`
- **THEN** the result includes `lookup_barcode` (required `barcode` string) and `search_open_food_facts` (required `query` string, optional `page` default 1 minimum 1 and `page_size` default 20 clamped to 1-50), and both descriptions state the result is upstream Open Food Facts data to verify before creating a product
