# Tasks

## 1. Open Food Facts search in the UPC client

- [x] 1.1 Add `Search`/`SearchWithLanguage` on `upc.Client` in a new file `internal/upc/search.go` (fixed field projection, page/page_size with the 50 cap, same HTTP client and language-aware title mapping to `LookupResult`); verify with a new `internal/upc/search_test.go` using an httptest server — `go test ./internal/upc/`
- [x] 1.2 Cover edge cases in `search_test.go`: empty query, upstream 404/500, redirect to untrusted host, localized `product_name_<lang>`, and clamping of `page`/`page_size` (above 50, below 1); verify `go test ./internal/upc/ -run Search -v`

## 2. REST search endpoint

- [x] 2.1 Add the `POST /api/upc/search` handler in a new file `internal/api/upc_search.go` (400 on blank query, clamp page_size, demo `DemoUPCLimiter`, graceful `{found:false, warning}` on upstream error, caller language) plus the single route registration line in `internal/api/server.go`; verify with a new `internal/api/upc_search_test.go` — `go test ./internal/api/ -run UPCSearch`
- [x] 2.2 Document `POST /api/upc/search` in `docs/api.md` and mention it in `docs/configure/upc-and-ai.md`; verify `make docs-build` and `make docs-check` pass

## 3. MCP tools

- [x] 3.1 Register `lookup_barcode` and `search_open_food_facts` with input schemas and descriptions from a new file `internal/mcp/off_tools.go`, called by one added line in `registerTools` (`internal/mcp/mcp.go`); both read-only, no `checkDemoMode`; verify with a new `internal/mcp/off_tools_test.go` covering found/not-found/graceful-warning, missing query -32602, empty-query tool error (REST 400 message), page/page_size clamping, demo allowed, demo 429 rate-limit error, member role, and `tools/list` inclusion — `go test ./internal/mcp/`
- [x] 3.2 Update `docs/mcp-tools.md` (tool count and tables) and `docs/configure/mcp-server.md`; verify `make docs-build` and `make docs-check` pass

## 4. Changelog

- [x] 4.1 Add `changelog.d/Added/mcp-open-food-facts.md` following `.agents/rules/changelog.md`; verify `make release-check` passes

## 5. Verification

- [x] 5.1 Run `go test ./...`, `go vet ./...`, `gopls check` on Go files (resolve `gopls` from `PATH` or `$(go env GOPATH)/bin/gopls`), `make docs-build`, `make docs-check`, and `make build`; fix all reported diagnostics and errors

## Workflow follow-up

- Archive the change after review requirements are satisfied.
- Verify the archived specs landed in `openspec/specs/`.
