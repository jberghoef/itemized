# Spec Delta: upc-and-classification

## ADDED Requirements

### Requirement: Open Food Facts text search via REST
Authenticated users SHALL search Open Food Facts by free text via `POST /api/upc/search`, which SHALL accept a required non-empty `query` and optional `page` (default 1, minimum 1) and `page_size` (default 20, clamped to 1-50), SHALL query the configured base URL with the same HTTP client, user agent, timeout, and trusted-redirect policy as the barcode lookup, and SHALL return matches in the lookup-result shape as `{found, count, results}`.

#### Scenario: Successful text search returns matching products
- **WHEN** an authenticated user sends `POST /api/upc/search` with `{"query": "oat milk", "page_size": 10}` and the upstream returns matches
- **THEN** the system returns HTTP 200 with `found: true`, the upstream `count`, and up to 10 results requested with a bounded fixed field projection (code, product name, brands, generic name, quantity, categories, product type); each result carries barcode (from `code`), title, description, measurement, and `source` when determinable

#### Scenario: Search with no matches
- **WHEN** an authenticated user sends `POST /api/upc/search` with a query that matches nothing upstream
- **THEN** the system returns HTTP 200 with `found: false` and an empty `results` list

#### Scenario: Blank query is rejected
- **WHEN** an authenticated user sends `POST /api/upc/search` with an empty or missing `query`
- **THEN** the system returns HTTP 400 with an error message

#### Scenario: Page and page size are clamped to sane bounds
- **WHEN** an authenticated user sends `POST /api/upc/search` with `page_size` greater than 50, `page_size` below 1, or `page` below 1
- **THEN** the system clamps `page_size` to at most 50 (falling back to the default 20 when below 1) and clamps `page` to at least 1 before calling upstream

#### Scenario: Search degrades gracefully when upstream is unavailable
- **WHEN** the Open Facts search endpoint is unreachable or returns an error
- **THEN** the system returns HTTP 200 with `found: false` and a generic warning, without exposing upstream error details

#### Scenario: Search uses the caller's language for localized names
- **WHEN** an authenticated user whose default language is German sends `POST /api/upc/search` and the upstream product has a `product_name_de`
- **THEN** the result title uses the German product name, as the barcode lookup does

#### Scenario: Demo mode rate limits search like lookup
- **WHEN** demo mode is active and a client exceeds the demo UPC rate limit via `POST /api/upc/search`
- **THEN** the system returns HTTP 429 with the rate limit error message
