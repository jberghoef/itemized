# Graph Report - itemized  (2026-12-24)

## Corpus Check
- 380 files · ~586,743 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 12 file(s) not represented in the graph (top: (none) 11, .toml 1)

## Summary
- 3713 nodes · 14007 edges · 177 communities (158 shown, 19 thin omitted)
- Extraction: 82% EXTRACTED · 18% INFERRED · 0% AMBIGUOUS · INFERRED: 2544 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `db749406`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- HTTP Handlers & Responses
- Classifier
- go_pkg_context
- Users & Auth Service
- .publishInventoryChanged
- App Entrypoint & API Docs Tests
- context.Context
- Server Construction & Demo Mode
- Catalog & Item Naming
- .handleCheckShoppingListProduct
- NowUTC
- Store
- Domain Model & Measurements
- ProductDetailPage.test.tsx
- Server
- Action Menus & Bulk Bars
- .loadShoppingState
- time.Time
- testing.T
- Release Tooling
- Web Package Dependencies
- ProductsPage
- CI Deploy Workflows
- barcodeOverlay.ts
- ScannerDrawer.tsx
- Scanner Drawer & Due Dates
- Shopping Page & Label Printing
- upc_test.go
- Stores & Event Brokers
- Currency & Price History
- Shopping List Tests
- Update Checker
- Settings Panels & Help
- Label Rendering
- Update Metrics Worker
- Docs Check & Generation
- Products Page & Scroll Restore
- Web API Types
- net/http.Handler
- ParseHAConfig
- main
- itemized_patch
- .Render
- ref_vitest
- .BeginAuth
- BarcodeScanner.tsx
- @tanstack/react-query
- a11y.ts
- pairingStore
- HelpPage.tsx
- mcp_test.go
- useHelp
- RenderedLabel
- compilerOptions
- api/shopping.go
- llm/receipt.go
- with
- database/sql.DB
- ThemeContext.tsx
- .ClassifyWithContext
- .ParseReceipt
- QrActionPage.tsx
- Architecture overview
- updates/package.json
- Message
- mcp-tools.md
- release
- shared.go
- RenderLabel
- lib.ts
- LabelPrintingPanel.tsx
- Layout.tsx
- UPC lookup and AI classification
- NumberInput.tsx
- react
- ProductDetailPage
- itemized README
- search.go
- CustomFieldImageInputs.test.tsx
- .MediaReady
- store_price.go
- basepath_test.go
- itemized Changelog
- MeasurementFields.tsx
- ItemEditModal.tsx
- Architecture overview
- CustomFieldsInputs.tsx
- TaxonomyPages.tsx
- tag
- build.ts
- StoreLayoutEditorModal.tsx
- NotificationsCard.tsx
- ReceiptMatchModal.tsx
- Inventory and expiration tracking
- time.Duration
- doReq
- QuickSearch.tsx
- withBase
- ProductDetailPage.tsx
- compilerOptions
- .handleUpdatePrinter
- input
- shopping_reminder.yaml
- action
- input
- .reclassifyBatch
- docker-publish.yml
- steps
- sequence
- number
- person
- manifest.json
- createShoppingListFetch
- FakeEventSource
- pwa-basepath.test.ts
- release-prepare skill
- LanguageContext.tsx
- ShoppingPage.test.tsx
- openTestDB
- Home Assistant integration
- blueprints_test.go
- HierarchySelect.tsx
- max_items
- expiration_actions.yaml
- variables
- data
- CategoryCustomFieldsModal.tsx
- scripts
- setupImageTestServer
- apiFetch
- i18n/check.ts
- dependencies
- GeneralSettingsPanel.tsx
- setupCustomFieldsTestServer
- ModalSheet
- lucide-react
- env
- notify_time
- variables
- semver.go
- ReceiptMatchModal.test.tsx
- fonts.go
- ProductsPage.test.tsx
- pwa.test.ts
- choose
- snooze_days
- trigger
- Location
- measurementToPayload
- MockResizeObserver
- TestLoadDigestSnapshotNamedItems
- MockBarcodeDetector
- jsdom.d.ts
- AccountPreferencesPanel.tsx
- MockBarcodeDetector
- integrationItem
- SettingsPage.test.tsx
- Variants and barcodes
- ShoppingBroker
- docker-entrypoint.sh
- MediaSpec
- isPrivateOrLocal
- itemized
- HierarchySelect
- i18next.d.ts
- Translation Glossary
- TestEncodeZPLZ64RoundTrip
- FakeEventSource
- custom_fields.go

## God Nodes (most connected - your core abstractions)
1. `Server` - 323 edges
2. `doReq()` - 172 edges
3. `apiFetch()` - 127 edges
4. `writeJSON()` - 123 edges
5. `Open()` - 119 edges
6. `writeError()` - 113 edges
7. `writeInternalError()` - 113 edges
8. `NowUTC()` - 99 edges
9. `NewServer()` - 97 edges
10. `setupTestServer()` - 78 edges

## Surprising Connections (you probably didn't know these)
- `Monthly salted instance ID hashing` --semantically_similar_to--> `Sensitive custom fields`  [INFERRED] [semantically similar]
  PRIVACY.md → docs/use/locations-and-categories.md
- `Architecture tour: scan and purchase` --references--> `ScannerDrawer()`  [EXTRACTED]
  docs/contributing/architecture-tour.md → web/src/components/ScannerDrawer.tsx
- `Architecture tour: scan and purchase` --references--> `BarcodeScanner`  [EXTRACTED]
  docs/contributing/architecture-tour.md → web/src/components/BarcodeScanner.tsx
- `changelog.d fragments` --semantically_similar_to--> `Changelog fragment rules`  [INFERRED] [semantically similar]
  changelog.d/README.md → .agents/rules/changelog.md
- `Public app embedding facade` --implements--> `Public itemized/app embedding package (1.7.1)`  [INFERRED]
  docs/contributing/packages.md → CHANGELOG.md

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Release preparation pipeline** — agents_skills_release_prepare_skill_release_prepare, agents_agents_security_reviewer_agent_security_reviewer, changelog_d_readme_changelog_fragments, changelog_changelog [EXTRACTED 1.00]
- **List to cart to put away flow** — docs_use_shopping_list_minimum_stock, docs_use_shopping_mode_in_cart_staging, docs_use_shopping_mode_shared_stores, docs_use_shopping_mode_receipt_matching [EXTRACTED 1.00]
- **Privacy-preserving update check** — privacy_update_check, docs_architecture_internal_updates, privacy_update_receiver_worker, privacy_monthly_salted_hashing [EXTRACTED 1.00]
- **Home Assistant integration paths** — docs_self_hosting_home_assistant_doc, docs_configure_home_assistant_itemized_hass, docs_configure_home_assistant_blueprints_rest_command_package, docs_configure_api_tokens_and_integrations_personal_api_token [INFERRED 0.85]

## Communities (177 total, 19 thin omitted)

### Community 0 - "HTTP Handlers & Responses"
Cohesion: 0.10
Nodes (13): parseConsumeReason(), decodeJSON(), parseIDParam(), writeError(), writeInternalError(), writeJSON(), writeApiError(), ClearSessionCookie() (+5 more)

### Community 1 - "Classifier"
Cohesion: 0.21
Nodes (6): TestConfigEnabledIndependentOfReceiptModel(), withProbeTimeout(), dataURL(), Classifier, Config, ReceiptImage

### Community 2 - "go_pkg_context"
Cohesion: 0.12
Nodes (13): baseURLResolution, defaultLanguageResolution, llmFeatureProbeResult, shoppingListAddInput, updateCheckResolution, ctxKey, ctxKey, uniqueStrings() (+5 more)

### Community 3 - "Users & Auth Service"
Cohesion: 0.11
Nodes (29): APIToken, OIDCUserOptions, OIDCUserResult, Service, Session, User, CheckPassword(), generateRandomToken() (+21 more)

### Community 4 - ".publishInventoryChanged"
Cohesion: 0.07
Nodes (23): ConsumeAllItemsResult, ConsumeItemResult, ConsumeNextItemResult, CreateItemsResult, GetLocationResult, GetProductResult, Item, ListProductsResult (+15 more)

### Community 5 - "App Entrypoint & API Docs Tests"
Cohesion: 0.18
Nodes (7): ErrorSpec, EventBroker, integrationsResponse, starterCategoryNode, starterLocationNode, newEventBroker(), newShoppingBroker()

### Community 6 - "context.Context"
Cohesion: 0.05
Nodes (42): Barcode, Category, CategoryCustomField, CategoryInput, loadedEntityCustomValues, sqlQuerier, StoreLayout, StoreLayoutCategoryRule (+34 more)

### Community 7 - "Server Construction & Demo Mode"
Cohesion: 0.07
Nodes (70): main(), TestAdminUserRoleManagement(), TestAuthStatusPrintersEnabled(), TestAutoReprintOnDueDateChangeAndInventoryAudit(), TestCalculatedRollingAverageDueDays(), TestForceOIDCSettingAndLoginEnforcement(), TestFullAPILifecycle(), TestFuzzyProductSearch() (+62 more)

### Community 8 - "Catalog & Item Naming"
Cohesion: 0.08
Nodes (21): batchLabelEntry, receiptApplyRequest, receiptApplyUpdate, shoppingListCheckInput, leadingCommaPrefix(), prefixMatches(), normalizeDatePtr(), parsePositiveJSONInt64() (+13 more)

### Community 9 - ".handleCheckShoppingListProduct"
Cohesion: 0.23
Nodes (5): ShoppingListItem, shoppingListPending, buildShoppingListItem(), pinProductToShoppingListTx(), shoppingListBaseNeed()

### Community 10 - "NowUTC"
Cohesion: 0.11
Nodes (22): BarcodeInput, customFieldOp, LocationInput, ProductInput, sqlExecer, VariantInput, boolToInt(), resolveProductDefaultLocationTx() (+14 more)

### Community 11 - "Store"
Cohesion: 0.15
Nodes (8): ValidateDigestTime(), isDueWindow(), DeliveryResult, Preferences, Scheduler, Store, TargetSummary, WebPushConfig

### Community 12 - "Domain Model & Measurements"
Cohesion: 0.08
Nodes (52): ResolveCandidate, LayoutCategoryNode, Measurement, measurementDimension, ResolvedLayoutCategory, StoreLayoutRule, UnitPrice, unitSpec (+44 more)

### Community 13 - "ProductDetailPage.test.tsx"
Cohesion: 0.31
Nodes (8): chooseMenuItem(), editItemViaMenu(), editMenuPrintItem(), jsonResponse(), MOCK_PRODUCT_RESPONSE, mockBaseFetch(), openItemMenu(), renderDetail()

### Community 14 - "Server"
Cohesion: 0.09
Nodes (12): loginRateLimiter, Server, TestDisableEnvFallbackIsolation(), bearerToken(), clientIP(), pruneTimes(), stripPort(), receiptImageMIME() (+4 more)

### Community 15 - "Action Menus & Bulk Bars"
Cohesion: 0.09
Nodes (32): ActionMenu(), ActionMenuGroup, ActionMenuGroups(), ActionMenuGroupsProps, ActionMenuItem, ActionMenuProps, ActionMenuSheet(), ActionMenuSheetProps (+24 more)

### Community 16 - ".loadShoppingState"
Cohesion: 0.10
Nodes (12): PrinterRecord, rowScanner, nullFloatPtr(), nullInt64Ptr(), nullIntPtr(), nullStrPtr(), scanProduct(), measurementFromSQL() (+4 more)

### Community 17 - "time.Time"
Cohesion: 0.31
Nodes (10): alignNextReset(), dateOnly(), IsDueSoon(), IsLowStock(), IsOnShoppingList(), IsOverdue(), LowStockAmount(), TestShoppingListAndDuePredicates() (+2 more)

### Community 18 - "testing.T"
Cohesion: 0.05
Nodes (77): apiExampleBlock, containsSubstr(), TestPATDeniedCategoryCustomFieldMutationsHomeAssistantMode(), TestSensitiveRevealHomeAssistantMode(), readNextSSEEvent(), TestEventsStreamAuthAndMutations(), decodeStatus(), haRequest() (+69 more)

### Community 19 - "Release Tooling"
Cohesion: 0.13
Nodes (30): changelogInfo, fragmentSet, jsonFrame, jsonSpan, options, semver, bumpJSONFile(), bumpOptionalRegexFile() (+22 more)

### Community 20 - "Web Package Dependencies"
Cohesion: 0.08
Nodes (36): @axe-core/playwright, gray-matter, jsdom, marked, tailwindcss, @tailwindcss/vite, @testing-library/jest-dom, tsx (+28 more)

### Community 21 - "ProductsPage"
Cohesion: 0.08
Nodes (28): invalidateInventoryQueries(), executeDeleteProduct(), ProductsPage(), dismissStatusToast(), dismissUndoToast(), executeBulkConsumeAll(), executeBulkDelete(), handleBulkAddToShoppingList() (+20 more)

### Community 22 - "CI Deploy Workflows"
Cohesion: 0.07
Nodes (34): run, defaults, if, needs, runs-on, steps, CLOUDFLARE_ACCOUNT_ID, CLOUDFLARE_API_TOKEN (+26 more)

### Community 23 - "barcodeOverlay.ts"
Cohesion: 0.20
Nodes (15): buildCornerBracketPaths(), clamp(), computeScanOverlayGeometry(), extractNativeDetectorQuad(), extractZxingQuad(), isFinitePoint(), NativeBarcodeHitLike, Point2D (+7 more)

### Community 24 - "ScannerDrawer.tsx"
Cohesion: 0.15
Nodes (27): Item, useCurrencyCode(), usePrintersEnabled(), EMPTY_MEASUREMENT, hasPositiveMeasurement(), measurementFromEntity(), measurementFromLLM(), resolveItemMeasurementDraft() (+19 more)

### Community 25 - "Scanner Drawer & Due Dates"
Cohesion: 0.15
Nodes (27): openPDFForPrint(), formatItemLabel(), ScannerDrawerContent(), addCandidatesToTransfer(), applyCandidateItems(), applyCategoryDefaultLocation(), applyInventoryAudit(), applyPurchaseProduct() (+19 more)

### Community 26 - "Shopping Page & Label Printing"
Cohesion: 0.09
Nodes (22): ShoppingCommitResponse, ShoppingListItemView, ShoppingPutAwayDoneResponse, ShoppingPutAwayItem, ShoppingTransferResponse, useReceiptMatchEnabled(), useScannerControl(), ShoppingStreamEvent (+14 more)

### Community 27 - "upc_test.go"
Cohesion: 0.08
Nodes (26): roundTripFunc, countingTransport, roundTripFunc, countingTransport, NormalizeLanguageCode(), TestNormalizeLanguageCode(), checkRedirect(), isTrustedOpenFactsHost() (+18 more)

### Community 28 - "Stores & Event Brokers"
Cohesion: 0.17
Nodes (11): NewDiskStore(), NewID(), TestDiskStoreContract(), TestDiskStoreMissingBlob(), TestDiskStoreShardedLayoutAndSweep(), TestInvalidIDsRejected(), testStoreContract(), ValidateID() (+3 more)

### Community 29 - "Currency & Price History"
Cohesion: 0.18
Nodes (25): fetchProductPriceHistory(), PriceHistory, PriceHistoryComparisonBasis, PriceHistoryEntry, PriceHistorySummaryItem, ProductPriceHistoryResponse, buildStoreColorMap(), formatChartTickValue() (+17 more)

### Community 30 - "Shopping List Tests"
Cohesion: 0.18
Nodes (22): shoppingListTestEnv, TestBulkUpdateItems(), TestCountMeasurementProductVariantPurchaseAndCart(), TestCreateVariantWithBarcodesAtomic(), TestPurchaseAndCreateItemsSetAsDefaultLocation(), TestShoppingListQuantityClearedOnPurchaseWorkflows(), decodeShoppingListItem(), findShoppingItem() (+14 more)

### Community 31 - "Update Checker"
Cohesion: 0.22
Nodes (11): NewChecker(), normalizeVersion(), ReadCachedStatus(), saveCachedStatus(), TestCheckerHeadersCacheAndUpgradeClear(), TestCheckerSkipsDevPrereleaseAndRespectsOptOut(), TestCheckerTimeoutAndShutdownCancellation(), TestCheckerVersionAwareStartupAndScheduling() (+3 more)

### Community 32 - "Settings Panels & Help"
Cohesion: 0.23
Nodes (15): react-i18next, AppSettings, AI_PRESETS, AiClassificationPanelProps, AiPreset, LlmFeatureProbe, LlmTestResponse, ApiTokensPanelProps (+7 more)

### Community 33 - "Label Rendering"
Cohesion: 0.16
Nodes (19): closeBlockFaces(), closeRowLayouts(), computeRowBands(), drawCellBlocks(), drawIcon(), drawQRCode(), fontPoints(), layoutBlocks() (+11 more)

### Community 34 - "Update Metrics Worker"
Cohesion: 0.13
Nodes (23): ALLOWED_INSTALL_METHODS, BreakdownRow, CheckinHeaders, constantTimeEqual(), Env, fetch(), handleLatest(), handlePublishRelease() (+15 more)

### Community 35 - "Docs Check & Generation"
Cohesion: 0.11
Nodes (21): checkDocs(), CheckOptions, checkReadmeFile(), CheckResult, stripCode(), USER_GUIDE_WORD_LIMIT, USER_GUIDE_WORD_WARNING, ParsedDoc (+13 more)

### Community 36 - "Products Page & Scroll Restore"
Cohesion: 0.13
Nodes (15): ConsumeAllItemsResponse, OpenItemResponse, ShoppingListDeleteResponse, ProductsBulkConfirm, ReclassifyPreviewAction, ReclassifyRow, SORT_OPTIONS, clearListSelection() (+7 more)

### Community 37 - "Web API Types"
Cohesion: 0.08
Nodes (24): APIToken, Barcode, ConsumedReason, ConsumeItemResponse, CustomFieldImageUploadResponse, CustomFieldValue, LabelTemplateQR, PriceHistoryRange (+16 more)

### Community 38 - "net/http.Handler"
Cohesion: 0.10
Nodes (42): apiRoundTripFunc, receiptTestFile, ResolveResponse, setupCatalogTestServer(), TestBulkReclassifySuggestAndApply(), TestCatalogAwareUPCClassifyAndAuthStatusLLMEnabled(), TestDuplicateProductNameGuard(), TestIndependentClassificationAndReceiptScanningConfiguration() (+34 more)

### Community 39 - "ParseHAConfig"
Cohesion: 0.29
Nodes (7): HAConfig, ParseAuthMode(), ParseHAAppSlug(), ParseHAConfig(), ParseTrustedProxies(), TestParseHAConfig(), TestSubpathHomeAssistantForwardedHeaderTrust()

### Community 40 - "main"
Cohesion: 0.12
Nodes (28): CheckpointAndClose(), New(), OpenDB(), decode(), doJSON(), setupAdmin(), TestEmbeddedInstanceIgnoresDefaultLanguageEnvWhenIsolated(), TestEmbeddedIsolationAndPolicies() (+20 more)

### Community 41 - "itemized_patch"
Cohesion: 0.10
Nodes (23): Accept, Authorization, Content-Type, headers, method, timeout, url, content_type (+15 more)

### Community 42 - ".Render"
Cohesion: 0.19
Nodes (16): NewService(), assertDisjointRects(), runTCPDriverTest(), TestDriversZPLIPPPDFBrotherQLTSPLAndBrowser(), TestIPPDriverTransientRetryAndMalformedResponse(), TestParseMediaReady(), TestPDFEncoding(), TestPrintBatchSingleMediaReadyAndPacing() (+8 more)

### Community 43 - "ref_vitest"
Cohesion: 0.13
Nodes (13): @tanstack/react-query, @testing-library/react, AuthStatus, testUser, ContextualHelpDrawer(), HelpContext, HelpContextValue, HelpProvider() (+5 more)

### Community 44 - ".BeginAuth"
Cohesion: 0.09
Nodes (21): mockOIDCProvider, OIDCConfig, OIDCManager, OIDCResult, pendingOIDCState, TestSubpathOIDCCallbackTargetJoinsBase(), TestOIDCManagerRoutesRequestsThroughInjectedHTTPClient(), TestSanitizeNextPath() (+13 more)

### Community 45 - "BarcodeScanner.tsx"
Cohesion: 0.07
Nodes (29): ScanOverlayGeometry, BarcodeScanModal(), clearPendingClose(), handleClose(), BarcodeScanModalProps, handleDecode(), BarcodeCameraViewfinderProps, BarcodeScanner (+21 more)

### Community 46 - "@tanstack/react-query"
Cohesion: 0.15
Nodes (14): react-router-dom, App(), AppRoutes(), AppRoutesProps, LazyHelpPage, queryClient, AuthPage(), renderPage() (+6 more)

### Community 47 - "a11y.ts"
Cohesion: 0.16
Nodes (17): playwright, playwright@^1.65.1, assertAxeClean(), assertNoHorizontalOverflow(), findFreePort(), main(), MIME, startStaticServer() (+9 more)

### Community 48 - "pairingStore"
Cohesion: 0.22
Nodes (9): pairingMetadata, pairingPollResult, pairingSession, pairingStore, formatPairingCode(), newPairingStore(), normalizePairingCode(), randomPairingCode() (+1 more)

### Community 49 - "HelpPage.tsx"
Cohesion: 0.12
Nodes (21): appBasePath, normalizeBase(), readMetaBasePath(), splitSuffix(), BaseModule, loadBasePath(), withBaseInHTML(), withoutBase() (+13 more)

### Community 50 - "mcp_test.go"
Cohesion: 0.05
Nodes (109): mcpError(), normalizeConsumeReason(), overlayPatch(), patchIDArg(), patchInt64(), registerTools(), authCtx(), mustCreateVariantTool() (+101 more)

### Community 51 - "useHelp"
Cohesion: 0.13
Nodes (11): useHelp(), AiClassificationPanel(), applyPreset(), clearTestFeedback(), handleSave(), ApiTokensPanel(), handleRevokeToken(), UsersSsoPanel() (+3 more)

### Community 52 - "RenderedLabel"
Cohesion: 0.23
Nodes (7): EncodeBrotherQL(), EncodeTSPL(), EncodeZPL(), makeAttrCollection(), EncodeMultiPagePDF(), PrinterConfig, RenderedLabel

### Community 53 - "compilerOptions"
Cohesion: 0.10
Nodes (19): compilerOptions, types, extends, include, compilerOptions, allowImportingTsExtensions, isolatedModules, jsx (+11 more)

### Community 54 - "api/shopping.go"
Cohesion: 0.24
Nodes (11): putAwayPlacementResult, ShoppingCartItem, ShoppingCategoryGroup, ShoppingCounts, ShoppingDismissedItem, ShoppingListItemView, ShoppingPutAwayItem, ShoppingState (+3 more)

### Community 55 - "llm/receipt.go"
Cohesion: 0.33
Nodes (7): absInt64(), extractCostcoRebateSKU(), foldCostcoSKURebates(), grossLineTotalCents(), lineContainsSKU(), rebateMagnitude(), ReceiptLineMatch

### Community 56 - "with"
Cohesion: 0.10
Nodes (20): with, cache, cache-dependency-path, cache-from, cache-to, context, flavor, go-version-file (+12 more)

### Community 57 - "database/sql.DB"
Cohesion: 0.18
Nodes (11): Manager, applyPragmas(), RebuildFTS(), TestManagerLazyResetAndConcurrency(), TestSeedPopulatesExpectedStatesAndFTS(), TestSeedPriceHistoryAndVariants(), NewManagerWithClock(), EnsureInstanceID() (+3 more)

### Community 58 - "ThemeContext.tsx"
Cohesion: 0.13
Nodes (22): ThemePreference, applyResolvedTheme(), DARK_THEME_COLOR, getSystemDark(), LIGHT_THEME_COLOR, normalizeThemePreference(), readStoredPreference(), ResolvedTheme (+14 more)

### Community 59 - ".ClassifyWithContext"
Cohesion: 0.21
Nodes (13): buildNamingConventionRules(), buildPrompt(), buildPromptWithContext(), extractJSONObject(), isValidMeasurementTuple(), languageDisplayName(), parseClassificationJSON(), parseFlexibleInt64() (+5 more)

### Community 60 - ".ParseReceipt"
Cohesion: 0.15
Nodes (25): NewClassifier(), parseFlexibleFloat(), strconvQuote(), TestClassifierBlocksCrossHostRedirects(), TestClassifierFlexibleJSONParsing(), TestClassifierGeminiUsesHeaderAuth(), TestClassifierTransientRetriesOn429And503(), TestClassifierUnconfiguredAndOpenAICompat() (+17 more)

### Community 61 - "QrActionPage.tsx"
Cohesion: 0.18
Nodes (18): addDaysISO(), dueBadge(), formatItemLabel(), QrActionPage(), handleConfirmTransfer(), handleConsume(), handleMarkSpoiled(), handleOpen() (+10 more)

### Community 62 - "Architecture overview"
Cohesion: 0.13
Nodes (18): Architecture overview, internal/api HTTP API package, internal/auth Auth package, internal/basepath Base path package, internal/db Database package, internal/demo Demo package, internal/docsverify Docs drift test package, internal/media Media blob storage package (+10 more)

### Community 63 - "updates/package.json"
Cohesion: 0.13
Nodes (19): @cloudflare/workers-types, wrangler, devDependencies, @cloudflare/workers-types@^5.20261217.1, typescript@^5.7.3, vite@^8.4.5, vitest@^5.1.2, wrangler@^4.177.0 (+11 more)

### Community 64 - "Message"
Cohesion: 0.19
Nodes (7): stubPushChannel, Channel, Dispatcher, Message, mockChannel, Target, WebPushChannel

### Community 65 - "mcp-tools.md"
Cohesion: 0.08
Nodes (22): 1. Create a Personal API Token, 2. Configure your AI assistant, 3. Start a conversation, Available tools, Claude Desktop, Demo mode, How it works, Role-based access (+14 more)

### Community 66 - "release"
Cohesion: 0.12
Nodes (17): needs, permissions, runs-on, runs-on, jobs, build-and-push, docs, release (+9 more)

### Community 67 - "shared.go"
Cohesion: 0.15
Nodes (13): apiError, CreateItemsInput, ExistingProductRef, ListItemsParams, ListProductsParams, PurchaseItemParams, RemoveFromShoppingListResult, SummaryCounts (+5 more)

### Community 68 - "RenderLabel"
Cohesion: 0.30
Nodes (10): TestDefaultTemplatesAndValidation(), RenderLabel(), resolveFieldValue(), DefaultTemplate(), DefaultTemplateStruct(), ParseAndValidateTemplate(), splitPosition(), QRConfig (+2 more)

### Community 69 - "lib.ts"
Cohesion: 0.12
Nodes (16): Audience, countWords(), DocFrontMatter, DocHeading, DocImage, DocLink, ENTRY_POINTS, EntryPointId (+8 more)

### Community 70 - "LabelPrintingPanel.tsx"
Cohesion: 0.08
Nodes (27): AnchorPosition, LabelTemplate, LabelTemplateField, LabelTemplateSpec, PrinterDriver, PrinterMediaType, PrintersResponse, TextAlign (+19 more)

### Community 71 - "Layout.tsx"
Cohesion: 0.12
Nodes (23): UpdateAvailable, BrandLogo(), BrandLogoProps, formatDemoCountdown(), Layout(), handleDismissUpdate(), LayoutProps, MobileDockContextValue (+15 more)

### Community 72 - "UPC lookup and AI classification"
Cohesion: 0.15
Nodes (16): internal/llm LLM client package, internal/printer Printer package, internal/upc UPC lookup package, Label printing and visual label designer, Product Label Mode, Printed QR labels (/go/ URLs), Visual Label Designer, Optional AI product classification (+8 more)

### Community 73 - "NumberInput.tsx"
Cohesion: 0.24
Nodes (19): clampNumber(), evaluateMathExpression(), parseExpr(), parsePrimary(), parseTerm(), parseUnary(), skipWs(), formatResolvedNumber() (+11 more)

### Community 74 - "react"
Cohesion: 0.18
Nodes (11): react, react-dom, ConfirmModal(), ConfirmModalProps, clearStoredLayoutIfMatches(), StoreLayoutsPage(), handleConfirmDelete(), refreshStoreQueries() (+3 more)

### Community 75 - "ProductDetailPage"
Cohesion: 0.14
Nodes (25): SensitiveValueDisplay(), ProductDetailPage(), buildItemActionGroups(), dismissStatusToast(), dismissUndoToast(), executeBulkDelete(), executeSingleDelete(), getDraft() (+17 more)

### Community 76 - "itemized README"
Cohesion: 0.16
Nodes (26): Admin and Member roles, Household accounts and OIDC SSO, AUTH_MODE=home_assistant managed accounts, Daily digest Web Push (VAPID), Push notifications, Settings overview, Troubleshooting, Demo mode (+18 more)

### Community 77 - "search.go"
Cohesion: 0.22
Nodes (16): SearchMatch, BarcodeCandidates(), extractWords(), IsBarcodeQuery(), keywordMatchesText(), MatchProductChildSearch(), MatchProductSearch(), NormalizeSearchQuery() (+8 more)

### Community 78 - "CustomFieldImageInputs.test.tsx"
Cohesion: 0.15
Nodes (12): imageField, ImageHarness(), makePreview(), handleFiles(), canvasToBlob(), downscaleImage(), ImageSource, loadImageSource() (+4 more)

### Community 79 - ".MediaReady"
Cohesion: 0.11
Nodes (10): cancelOnFirstPrintDriver, failingNthDriver, fakeAutoDetectDriver, fakeDriver, safePrinterDialContext(), NormalizeIPPEndpoint(), TestNormalizeIPPEndpointAndSSRFHardening(), ValidatePrinterIP() (+2 more)

### Community 80 - "store_price.go"
Cohesion: 0.28
Nodes (13): PriceHistory, PriceHistoryEntry, PriceHistoryStoreSummary, PriceHistorySummaryItem, PriceHistoryTrend, ProductPriceHistoryResponse, ShoppingCheaperStore, shoppingPriceAccumulator (+5 more)

### Community 81 - "basepath_test.go"
Cohesion: 0.20
Nodes (14): consistentRawPath(), Middleware(), MiddlewareWithTrust(), Normalize(), reconcileRawPath(), stripBase(), TestMiddlewareEmptyStrippedPathBecomesRoot(), TestMiddlewarePrecedence() (+6 more)

### Community 82 - "itemized Changelog"
Cohesion: 0.07
Nodes (39): Category-scoped custom fields (1.16.0), itemized Changelog, Consume All bulk action (1.11.1), Consumed dispositions and history (1.9.0), Home Assistant auth mode (1.6.1), Home Assistant pairing and SSE event stream (1.6.2), Image custom fields (1.17.0), Variable item measurements (1.17.0) (+31 more)

### Community 83 - "MeasurementFields.tsx"
Cohesion: 0.16
Nodes (19): formatMeasurement(), HasMeasurement, MEASUREMENT_UNITS, MeasurementFieldsProps, MeasurementPayloadOptions, MeasurementType, Harness(), noMeasurement (+11 more)

### Community 84 - "ItemEditModal.tsx"
Cohesion: 0.18
Nodes (16): EditFieldKey, FieldConsensus, getConsensus(), ItemEditModal(), measurementFromItem(), PurchaseItemForm(), baseProps(), StoreSelect() (+8 more)

### Community 85 - "Architecture overview"
Cohesion: 0.15
Nodes (16): PWA web push daily digest (0.15.0), Local development setup, internal/api package, internal/auth package, internal/db package, internal/demo package, internal/docsverify package, internal/domain package (+8 more)

### Community 86 - "CustomFieldsInputs.tsx"
Cohesion: 0.26
Nodes (17): CategoryCustomField, CustomFieldsMap, ShoppingPriceHint, StoreLayout, Variant, ALLOWED_IMAGE_TYPES, CustomFieldDraftMap, CustomFieldImageInputProps (+9 more)

### Community 87 - "TaxonomyPages.tsx"
Cohesion: 0.24
Nodes (13): RFC-3339, useAuditIntervalDays(), auditFreshnessLabel(), daysSinceAudit(), isAuditOverdue(), LocationDetailPage(), handleConfirmDelete(), refreshLocations() (+5 more)

### Community 88 - "tag"
Cohesion: 0.15
Nodes (13): tag, on, pull_request, push, workflow_dispatch, branches, branches, tags (+5 more)

### Community 89 - "build.ts"
Cohesion: 0.28
Nodes (18): buildAllDocs(), BuildResult, buildSearchScript(), buildSidebarHtml(), buildStylesheet(), buildTocHtml(), detectDocsVersion(), generateHelpFilesContent() (+10 more)

### Community 90 - "StoreLayoutEditorModal.tsx"
Cohesion: 0.12
Nodes (16): StoreLayoutCategoryRule, EditableRow, StoreLayoutEditorModal(), handleDelete(), moveRow(), StoreLayoutEditorModalProps, arrayMove(), DragSession (+8 more)

### Community 91 - "NotificationsCard.tsx"
Cohesion: 0.18
Nodes (13): NotificationConfig, NotificationDeliveryResult, NotificationPreferences, NotificationTarget, arrayBufferToBase64Url(), detectPushEnvironment(), NotificationsCard(), handleEnrollDevice() (+5 more)

### Community 92 - "ReceiptMatchModal.tsx"
Cohesion: 0.14
Nodes (19): applyReceipt(), ShoppingCartItem, ShoppingState, cartItemMeasurement(), compactMeasurementPayload(), draftForLine(), measurementDraftForLine(), measurementNumericValue() (+11 more)

### Community 93 - "Inventory and expiration tracking"
Cohesion: 0.16
Nodes (16): internal/domain Domain logic package, Category custom fields, Inventory and expiration tracking, Due-date rules (rolling average, open/freeze/thaw), Price history and unit pricing, Variable measurement per item, Locations and categories, Location audit freshness (+8 more)

### Community 94 - "time.Duration"
Cohesion: 0.19
Nodes (5): newHTTPClient(), retryDelay(), isRetryableIPPStatus(), IPPDriver, pacedDriver

### Community 95 - "doReq"
Cohesion: 0.06
Nodes (58): variantTestEnv, doReq(), createTestCategoryForCatDefaults(), createTestLocationForCatDefaults(), TestCategoryDefaultLocationCRUDAndInheritance(), TestCategoryDefaultLocationProductCreationFallback(), TestDisableDueDateProductCRUDAndSuppression(), TestDisableDueDateShoppingAndLabels() (+50 more)

### Community 96 - "QuickSearch.tsx"
Cohesion: 0.11
Nodes (21): Product, ScanResolution, ShoppingListItem, formatMatchedItemNames(), formatMatchedNames(), qrLabelKeyForKind(), QuickSearchContent(), QuickSearchContentProps (+13 more)

### Community 97 - "withBase"
Cohesion: 0.17
Nodes (13): ApiError, customFieldImageUrl(), matchReceipt(), uploadCustomFieldImage(), withBase(), CustomFieldImageValue(), CustomFieldImageValueProps, ImageLightbox() (+5 more)

### Community 98 - "ProductDetailPage.tsx"
Cohesion: 0.10
Nodes (20): fetchCategoryFields(), PrintLabelResponse, ProductDetailResponse, CustomFieldInputs(), customFieldsToDraft(), formatCustomFieldValue(), Harness(), numberField (+12 more)

### Community 99 - "compilerOptions"
Cohesion: 0.17
Nodes (11): compilerOptions, isolatedModules, lib, module, moduleResolution, noEmit, skipLibCheck, strict (+3 more)

### Community 100 - ".handleUpdatePrinter"
Cohesion: 0.43
Nodes (4): IsIPPDriver(), IsRawTCPDriver(), IsValidDriver(), NormalizeRawTCPEndpoint()

### Community 101 - "input"
Cohesion: 0.20
Nodes (11): default, description, name, selector, input, base_url, notify_action, description (+3 more)

### Community 102 - "shopping_reminder.yaml"
Cohesion: 0.18
Nodes (10): blueprint, description, domain, name, condition, trigger, entity_id, event (+2 more)

### Community 103 - "action"
Cohesion: 0.18
Nodes (11): action, action, condition, continue_on_error, response_variable, value_template, variables, remaining_count (+3 more)

### Community 104 - "input"
Cohesion: 0.20
Nodes (11): default, description, name, selector, input, base_url, notify_action, description (+3 more)

### Community 105 - ".reclassifyBatch"
Cohesion: 0.29
Nodes (10): buildReclassifyPrompt(), isTimeoutError(), SanitizeProbeError(), extractReclassifyPromptItems(), mockOpenAIReclassifyResp(), TestBuildPromptsRespectLanguageAndAutoMode(), TestReclassifyNamesSubBatchingAndTimeoutRecovery(), ProductCandidate (+2 more)

### Community 106 - "docker-publish.yml"
Cohesion: 0.20
Nodes (8): concurrency, cancel-in-progress, group, env, IMAGE_NAME, REGISTRY, name, release-notes.sh script

### Community 107 - "steps"
Cohesion: 0.38
Nodes (10): steps, steps, steps, id, if, name, run, uses (+2 more)

### Community 108 - "sequence"
Cohesion: 0.20
Nodes (10): sequence, action, choose, condition, continue_on_error, data, repeat, response_variable (+2 more)

### Community 109 - "number"
Cohesion: 0.20
Nodes (10): max_notifications, default, description, name, selector, max, min, mode (+2 more)

### Community 110 - "person"
Cohesion: 0.20
Nodes (10): domain, person, zone, description, name, selector, entity, description (+2 more)

### Community 111 - "manifest.json"
Cohesion: 0.20
Nodes (9): background_color, description, display, icons, name, scope, short_name, start_url (+1 more)

### Community 114 - "pwa-basepath.test.ts"
Cohesion: 0.24
Nodes (6): ClickListener, NodeFs, NodePath, PushListener, readWebFile(), WorkerHarness

### Community 115 - "release-prepare skill"
Cohesion: 0.14
Nodes (7): security-reviewer subagent, Changelog fragment rules, itemized-ha-app release cascade, Home Assistant App contract, Conditional Home Assistant App smoke test, release-prepare skill, changelog.d fragments

### Community 116 - "LanguageContext.tsx"
Cohesion: 0.25
Nodes (16): LanguageContext, LanguageContextValue, LanguageProvider(), LanguageProviderProps, readStoredLanguage(), Probe(), useLanguage(), writeStoredLanguage() (+8 more)

### Community 117 - "ShoppingPage.test.tsx"
Cohesion: 0.17
Nodes (4): ScannerControlContext, mockCategories, mockLayouts, mockLocations

### Community 118 - "openTestDB"
Cohesion: 0.24
Nodes (17): NewStore(), openTestDB(), seedDigestInventory(), TestGetBaseURLIsolationForEmbeddedStores(), TestGetBaseURLPrefersEnvForVAPIDSubscriber(), TestNotificationScheduleSnapshot(), TestPreferencesDefaultsUpdateAndValidation(), TestResolveLocationPrecedence() (+9 more)

### Community 119 - "Home Assistant integration"
Cohesion: 0.50
Nodes (9): Browser pairing (/pair), API tokens and external integrations, GET /api/summary endpoint, Personal API Token (itm_), Home Assistant blueprints, itemized_rest_commands.yaml package, Home Assistant integration, itemized-hass HACS integration (+1 more)

### Community 120 - "blueprints_test.go"
Cohesion: 0.53
Nodes (6): mappingValue(), parseYAML(), scalarValues(), TestBlueprintStructure(), TestRestCommandPackage(), walk()

### Community 121 - "HierarchySelect.tsx"
Cohesion: 0.18
Nodes (14): buildHierarchyTree(), build(), collectDescendantIds(), flattenHierarchyTree(), walk(), HierarchyItem, HierarchySelectProps, SAMPLE_LOCATIONS (+6 more)

### Community 122 - "max_items"
Cohesion: 0.22
Nodes (9): max_items, default, description, name, selector, max, min, mode (+1 more)

### Community 123 - "expiration_actions.yaml"
Cohesion: 0.25
Nodes (7): blueprint, description, domain, name, condition, max, mode

### Community 124 - "variables"
Cohesion: 0.25
Nodes (8): variables, base_url, due_soon_end, max_notifications, notify_action, notify_time, snooze_days, today

### Community 125 - "data"
Cohesion: 0.25
Nodes (8): data, base_url, clickAction, data, message, path, title, url

### Community 126 - "CategoryCustomFieldsModal.tsx"
Cohesion: 0.19
Nodes (15): createCategoryField(), CustomFieldScope, CustomFieldType, deleteCategoryField(), reorderCategoryFields(), updateCategoryField(), formatCustomFieldTypeLabel(), CategoryCustomFieldsModal() (+7 more)

### Community 127 - "scripts"
Cohesion: 0.22
Nodes (9): scripts, build, dev, docs:a11y, docs:build, docs:check, docs:screenshots, i18n:check (+1 more)

### Community 128 - "setupImageTestServer"
Cohesion: 0.23
Nodes (15): assertImageGone(), assertImagePresent(), createTestCategoryAndLocation(), createTestImageField(), setupImageTestServer(), TestCustomFieldImageDemoMode(), TestCustomFieldImageOrphanGC(), TestCustomFieldImageReferencesSharingAndCleanup() (+7 more)

### Community 129 - "apiFetch"
Cohesion: 0.17
Nodes (14): apiFetch(), bulkConsumeItems(), consumeAllProductItems(), consumeItem(), consumeNextProductItem(), openNextProductItem(), handleLogout(), associateUnknownBarcode() (+6 more)

### Community 130 - "i18n/check.ts"
Cohesion: 0.23
Nodes (10): __dirname, extractPlaceholders(), FlatMap, flatten(), loadLocale(), LOCALES_DIR, main(), PLURAL_SUFFIXES (+2 more)

### Community 131 - "dependencies"
Cohesion: 0.18
Nodes (11): i18next, zxing-wasm, dependencies, i18next@^27.2.16, lucide-react@^0.475.0, react@^19.0.0, react-dom@^19.0.0, react-i18next@^18.0.4 (+3 more)

### Community 132 - "GeneralSettingsPanel.tsx"
Cohesion: 0.21
Nodes (10): triggerUpdateCheck(), GeneralSettingsPanel(), handleCheckNow(), handleSave(), handleToggleUpdateCheck(), isNewerStableVersion(), TIMEZONE_OPTIONS, SUPPORTED_LANGUAGES (+2 more)

### Community 133 - "setupCustomFieldsTestServer"
Cohesion: 0.25
Nodes (10): doJSONReqWithCookie(), jsonContainsString(), setupCustomFieldsTestServer(), TestCategoryCustomFieldDefinitionsAndInheritance(), TestCategoryCustomFieldsRequiredEnforcement(), TestPATDeniedCategoryCustomFieldMutations(), TestPurchaseAndCartNewProductAndVariantCustomFields(), TestReorderCategoryFields() (+2 more)

### Community 134 - "ModalSheet"
Cohesion: 0.27
Nodes (6): ModalBackdrop(), ModalBackdropProps, ModalSheet(), ModalSheetProps, LocationModal(), submit()

### Community 136 - "lucide-react"
Cohesion: 0.29
Nodes (8): lucide-react, SectionNavGroup, SectionNavItem, SectionNavLayout(), SectionNavLayoutProps, ADMIN_ITEMS, PERSONAL_ITEMS, SettingsTabId

### Community 137 - "env"
Cohesion: 0.33
Nodes (6): DEPLOY_HOOK, GH_REPO, GH_TOKEN, PUBLISH_TOKEN, RELEASE_TAG, env

### Community 138 - "notify_time"
Cohesion: 0.33
Nodes (6): notify_time, default, description, name, selector, time

### Community 139 - "variables"
Cohesion: 0.33
Nodes (6): variables, base_url, max_items, notify_action, person, zone

### Community 140 - "semver.go"
Cohesion: 0.53
Nodes (5): IsNewerStable(), IsStableVersion(), ParseSemVer(), TestSemVerComparison(), SemVer

### Community 141 - "ReceiptMatchModal.test.tsx"
Cohesion: 0.20
Nodes (7): ReceiptMatchResult, applyReceiptMock, CART_ITEMS, EMPTY_SHOPPING, MATCH_RESULT, matchReceiptMock, STORES

### Community 142 - "fonts.go"
Cohesion: 0.36
Nodes (3): Bold(), load(), Regular()

### Community 143 - "ProductsPage.test.tsx"
Cohesion: 0.20
Nodes (8): MOCK_PRODUCTS, renderProductsPage(), renderProductsPageWithLayout(), RICH_MOCK_PRODUCTS, SHOPPING_LIST_CATEGORIES, SHOPPING_LIST_ITEMS, SHOPPING_LIST_LOCATIONS, ShoppingListFetchOptions

### Community 144 - "pwa.test.ts"
Cohesion: 0.47
Nodes (3): NodeFs, NodePath, readWebFile()

### Community 145 - "choose"
Cohesion: 0.40
Nodes (5): action, choose, conditions, condition, value_template

### Community 146 - "snooze_days"
Cohesion: 0.40
Nodes (5): snooze_days, default, description, name, selector

### Community 147 - "trigger"
Cohesion: 0.40
Nodes (5): trigger, at, event_type, id, platform

### Community 148 - "Location"
Cohesion: 0.39
Nodes (8): Category, Location, ScannerDrawerContentProps, ScannerDrawerProps, CartReviewModalProps, PurchaseDestination, CategoryModalProps, LocationModalProps

### Community 149 - "measurementToPayload"
Cohesion: 0.50
Nodes (9): serializeCustomFieldsDraft(), validateRequiredCustomFieldsDraft(), measurementToPayload(), measurementToVariantWorkflowPayload(), handleSubmit(), handleSubmit(), handleSubmit(), handleSubmit() (+1 more)

### Community 151 - "TestLoadDigestSnapshotNamedItems"
Cohesion: 0.32
Nodes (8): strPtr(), TestLoadDigestSnapshotNamedItems(), FormatExpirationMessage(), formatNamePreview(), FormatShoppingListMessage(), sortByDueDate(), DigestProduct, DigestSnapshot

### Community 154 - "AccountPreferencesPanel.tsx"
Cohesion: 0.14
Nodes (16): User, AccountPreferencesPanel(), handleSelectLanguage(), handleSelectScannerCamera(), saveAccount(), AccountPreferencesPanelProps, THEME_OPTIONS, getLanguageNativeName() (+8 more)

### Community 156 - "integrationItem"
Cohesion: 0.67
Nodes (3): integrationItem, listItemsResponse, itemIDs()

### Community 157 - "SettingsPage.test.tsx"
Cohesion: 0.29
Nodes (6): PrinterRecord, LANGUAGE_STORAGE_KEY, ADMIN_USER, LocationProbe(), MEMBER_USER, renderSettings()

### Community 158 - "Variants and barcodes"
Cohesion: 1.00
Nodes (3): Variants and barcodes, Merge duplicate products, Product variants and barcodes

### Community 159 - "ShoppingBroker"
Cohesion: 0.80
Nodes (3): ShoppingBroker, ShoppingEvent, serveSSEStream()

### Community 161 - "MediaSpec"
Cohesion: 0.60
Nodes (3): DefaultDPI(), ValidateMediaSpec(), MediaSpec

### Community 167 - "HierarchySelect"
Cohesion: 0.70
Nodes (5): HierarchySelect(), closeMenu(), handleCreateInline(), handleItemClick(), selectAndClose()

### Community 169 - "Translation Glossary"
Cohesion: 0.50
Nodes (3): Core Terminology, Style Rules, Translation Glossary

### Community 170 - "TestEncodeZPLZ64RoundTrip"
Cohesion: 1.00
Nodes (3): crc16XMODEM(), encodeZPLZ64(), TestEncodeZPLZ64RoundTrip()

### Community 176 - "custom_fields.go"
Cohesion: 0.12
Nodes (10): deriveCustomFieldKey(), isLifecycleOnlyItemPatch(), isValidCustomFieldScope(), isValidCustomFieldType(), TestLocalTimezoneNameFromMissingOrInvalid(), TestLocalTimezoneNameFromRelativeSymlink(), TestLocalTimezoneNameFromSymlink(), LocalTimezoneName() (+2 more)

## Knowledge Gaps
- **39 isolated node(s):** `itemized`, `RFC-3339`, `itemized-ha-app release cascade`, `Home Assistant App contract`, `internal/api HTTP API package` (+34 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 716 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **19 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Architecture tour: scan and purchase` connect `itemized Changelog` to `.publishInventoryChanged`, `BarcodeScanner.tsx`, `Architecture overview`, `Layout.tsx`, `Architecture overview`?**
  _High betweenness centrality (0.454) - this node is a cross-community bridge._
- **Are the 130 inferred relationships involving `doReq()` (e.g. with `.addStock()` and `.createLocation()`) actually correct?**
  _`doReq()` has 130 INFERRED edges - model-reasoned connections that need verification._
- **What connects `itemized`, `RFC-3339`, `itemized-ha-app release cascade` to the rest of the system?**
  _39 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `HTTP Handlers & Responses` be split into smaller, more focused modules?**
  _Cohesion score 0.10240706452072354 - nodes in this community are weakly interconnected._
- **Why does `BarcodeScanner` connect `BarcodeScanner.tsx` to `barcodeOverlay.ts`, `ScannerDrawer.tsx`, `Scanner Drawer & Due Dates`, `Shopping Page & Label Printing`, `itemized Changelog`, `ProductDetailPage.tsx`?**
  _High betweenness centrality (0.241) - this node is a cross-community bridge._
- **Should `go_pkg_context` be split into smaller, more focused modules?**
  _Cohesion score 0.12121212121212122 - nodes in this community are weakly interconnected._
- **Why does `Server` connect `Server` to `HTTP Handlers & Responses`, `Classifier`, `go_pkg_context`, `Users & Auth Service`, `.publishInventoryChanged`, `App Entrypoint & API Docs Tests`, `context.Context`, `Server Construction & Demo Mode`, `.handleCheckShoppingListProduct`, `NowUTC`, `Store`, `.loadShoppingState`, `testing.T`, `upc_test.go`, `Stores & Event Brokers`, `Shopping List Tests`, `Update Checker`, `net/http.Handler`, `ParseHAConfig`, `main`, `.Render`, `.BeginAuth`, `pairingStore`, `mcp_test.go`, `database/sql.DB`, `Message`, `doReq`, `.handleUpdatePrinter`, `setupImageTestServer`, `setupCustomFieldsTestServer`, `ShoppingBroker`?**
  _High betweenness centrality (0.196) - this node is a cross-community bridge._