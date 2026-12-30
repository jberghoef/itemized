# Design

## Context

The MCP server (`internal/mcp`) registers tools that invoke REST handlers
in-process via `toolDeps.invoke` -> `ServeAuthed`, so a tool call runs as the
authenticated user with the same validation, role checks, and rate limiters
as REST. The Open Facts barcode lookup already exists end to end:
`upc.Client.LookupWithLanguage` (`internal/upc/upc.go`) with a
trusted-redirect HTTP client, 8s timeout, and `POST /api/upc/lookup`
(`internal/api/workflows.go`) with demo-mode rate limiting and graceful
degradation. There is no text-search path yet. See proposal.md for why.

## Goals / Non-Goals

**Goals:**
- `lookup_barcode` MCP tool proxying `POST /api/upc/lookup` unchanged.
- New `POST /api/upc/search` REST endpoint plus a `search_open_food_facts` MCP
  tool proxying it, both read-only.
- Same upstream safety (trusted redirects, timeout, bounded payload) and same
  rate limiting as the existing lookup.

**Non-Goals:**
- LLM classification over MCP (stays excluded by the mcp-server spec).
- Web UI search box; the REST endpoint is added so the UI could reuse it later.
- Writing products from search results; agents compose `search_*` with the
  existing `create_product` / `create_barcode` tools.
- New rate limiters for self-hosted (non-demo) mode; search is limited exactly
  like lookup is today.

## Decisions

- **D1: Add a REST endpoint, then proxy it from MCP.** The mcp-server pattern
  is "tools invoke REST handlers in-process", which gives auth, role checks, rate
  limiting, and error mapping for free, and keeps one upstream code path.
  Alternative considered: MCP tool calling `upc.Client` directly — rejected
  because it bypasses the REST contract (rate limiter, graceful-degradation
  shape, language resolution) and duplicates handler logic.
- **D2: Search implementation reuses the lookup client.** A `Search`
  method on `upc.Client` (new file `internal/upc/search.go`) calls
  `/api/v2/search?search_terms=...&fields=<fixed projection>&page=...&page_size=...`
  on the configured base URL using the same `HTTPClient` (so the
  trusted-redirect policy, timeout, and User-Agent apply) and maps each hit
  to the existing `LookupResult` shape (`Barcode` from `code`), including the
  same language-aware title selection. Alternative: a separate client —
  rejected; one client keeps the SSRF policy in one place.
- **D3: Bounded projection and page size.** Fixed `fields` list and
  `page_size` clamped to 50 keep upstream payloads and LLM context small and
  avoid passing raw Open Facts JSON through. Upstream errors are logged and
  surfaced as a generic warning, matching the lookup handler.
- **D4: Read-only tools, no demo-mode mutation gate.** Neither tool calls
  `checkDemoMode`; in demo mode they work but inherit the demo UPC rate
  limiter through the REST handler (429 maps to a JSON-RPC error via the
  existing `mapRouteError`).
- **D5: Fork-detached layout (see AGENTS.md "Keeping changes detached from
  upstream").** New behavior lives in new files: `internal/upc/search.go`,
  `internal/api/upc_search.go` (handler), `internal/mcp/off_tools.go` (tool
  registration + handlers), and new `*_test.go` files. Existing files get
  exactly one additive line each: the route in `internal/api/server.go` and the
  `registerOffTools(server, s)` call in `registerTools`. Spec deltas amend
  only the `mcp-server` requirement text that must change. This keeps
  rebases against upstream to single-line conflicts at most.

## Risks / Trade-offs

- [Upstream search ranking/relevance is controlled by Open Food Facts, not us]
  -> tool descriptions tell agents to verify results before creating products.
- [Search covers Open Food Facts only (`world.openfoodfacts.org`); OFF does not
  redirect `/api/v2/search` to the sibling Open Facts databases the way the
  product endpoint does, so beauty/pet-food products are not found by
  search (barcode lookup still reaches them via redirects)] -> tool name,
  descriptions, and docs say Open Food Facts; the trusted-redirect policy still
  covers any redirect OFF does issue, and each result carries `source` when
  determinable.
- [Demo rate limit can throttle chatty agents, and for MCP it is one global
  bucket: in-process tool calls are built with `http.NewRequestWithContext`,
  which leaves `RemoteAddr` empty, so `clientIP` returns "" and every MCP call
  in demo mode shares the single 5/min `"ip:"` bucket (browser users keep
  per-IP buckets)] -> accepted for v1: the limiter still protects the demo's
  upstream quota and surfaces a clear JSON-RPC error; keying by user instead
  of IP is the upgrade path if demo MCP usage makes the tools feel
  unavailable. Documented in the tool descriptions.
- [8s upstream timeout may be short for broad queries] -> same timeout as
  lookup; page_size cap keeps responses small. Raise later if measurements
  say otherwise.

## Migration Plan

No data migration. Deployment is additive: new route and tools appear with the
release; rollback is deleting the three new files and the two registration
lines.

## Open Questions

- None blocking. Whether the web UI gets a search box on top of the new REST
  endpoint is deliberately deferred.
