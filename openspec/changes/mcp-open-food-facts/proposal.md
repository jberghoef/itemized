# Proposal

## Why

MCP clients can manage inventory but cannot identify products: the Open Food
Facts lookup exists only as a REST endpoint used by the web scanner, so an
agent handed a barcode or a product name has to ask the user. Exposing Open
Food Facts over MCP lets agents resolve barcodes and search Open Food Facts
before creating catalog entries. Why now: the `mcp-server` spec
already anticipates this ("a UPC-related MCP tool (if added in a future
change)" in the rate-limiting requirement), and the upstream HTTP client with
its trusted-redirect policy already exists.

## What Changes

- Add a read-only MCP tool `lookup_barcode` that invokes `POST /api/upc/lookup`
  in-process and returns barcode, title, description, measurement, and source.
- Add a new REST endpoint `POST /api/upc/search` for Open Food Facts text
  search, and a read-only MCP tool `search_open_food_facts` that invokes it
  in-process and returns a bounded list of matching products in the same shape.
- Both tools are read-only: available to any authenticated role, allowed in
  demo mode, and rate-limited exactly like their REST equivalents.
- Amend the `mcp-server` spec: the tool-surface exclusion drops UPC lookup /
  Open Food Facts search (LLM classification stays excluded), the demo-mode
  read-only list gains the two tools, and the external-API rate-limit scenario
  no longer says "if added in a future change".

## Capabilities

### New Capabilities

- (none)

### Modified Capabilities

- `mcp-server`: tool-surface requirement amended; new requirement for the two
  Open Food Facts tools; demo-mode read-only list and rate-limit scenario updated.
- `upc-and-classification`: new requirement for the `POST /api/upc/search`
  REST endpoint behavior (query handling, bounded results, language-aware
  names, graceful degradation, demo rate limiting).

## Impact

- `internal/upc`: new search method in a new file, reusing the existing client's
  trusted-redirect HTTP policy, timeout, and user agent.
- `internal/api`: new `POST /api/upc/search` route and handler in a new file
  (one additive route registration line in `server.go`).
- `internal/mcp`: two new tools registered from a new file (one additive line
  in `registerTools`).
- Tests: new test files for the upc search, the REST handler, and the MCP
  tools; no edits to existing test files.
- Docs: `docs/mcp-tools.md`, `docs/configure/mcp-server.md`, `docs/api.md`,
  `docs/configure/upc-and-ai.md`; changelog fragment under `changelog.d/Added/`.
- Fork hygiene (see AGENTS.md "Keeping changes detached from upstream"): the
  implementation is additive new files wherever possible so rebases against
  upstream stay clean; the only edits to existing upstream-touched files are
  single-line registrations.
