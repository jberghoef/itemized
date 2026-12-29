# Graph Report - itemized  (2026-12-29)

## Corpus Check
- 458 files · ~781,961 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 12 file(s) not represented in the graph (top: (none) 11, .toml 1)

## Summary
- 4311 nodes · 17045 edges · 194 communities (165 shown, 29 thin omitted)
- Extraction: 82% EXTRACTED · 18% INFERRED · 0% AMBIGUOUS · INFERRED: 2993 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `a8792f28`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- HTTP Handlers & Responses
- Classifier
- MiddlewareWithTrust
- Users & Auth Service
- .publishInventoryChanged
- mcp_test.go
- context.Context
- Server Construction & Demo Mode
- .buildSettingsUpdatePlan
- domain/shopping.go
- Store
- Store
- Domain Model & Measurements
- ProductDetailPage.test.tsx
- Server
- Action Menus & Bulk Bars
- .populateProductStats
- time.Time
- testing.T
- Release Tooling
- Web Package Dependencies
- ProductsPage
- CI Deploy Workflows
- BarcodeScanner.tsx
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
- net/netip.Prefix
- main
- itemized_patch
- TestRenderLabelRotation
- ref_vitest
- .BeginAuth
- Scanner.test.tsx
- @tanstack/react-query
- a11y.ts
- pairingStore
- HelpPage.tsx
- setupTestServer
- AiClassificationPanel
- RenderedLabel
- compilerOptions
- newTestStore
- .ParseReceipt
- with
- time.Duration
- ThemeContext.tsx
- setupBulkProductsTest
- .ParseReceipt
- QrActionPage.test.tsx
- Architecture overview
- updates/package.json
- Message
- mcp-tools.md
- release
- Item
- MediaSpec
- lib.ts
- LabelPrintingPanel.tsx
- Layout.tsx
- UPC lookup and AI classification
- NumberInput.tsx
- react
- ProductDetailPage
- itemized README
- search.go
- CustomFieldsInputs.tsx
- .MediaReady
- newOAuthAPITestServer
- .computeProductPriceHistory
- itemized Changelog
- i18n/index.ts
- currency.ts
- Architecture overview
- TaxonomyPages.tsx
- tag
- build.ts
- StoreLayoutEditorModal.tsx
- NotificationsCard.tsx
- ReceiptMatchModal.tsx
- Inventory and expiration tracking
- time.Duration
- doReq
- ProductsPage.tsx
- withBase
- ItemEditModal.tsx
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
- net/url.Values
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
- toolDeps
- GeneralSettingsPanel
- newHATestServer
- ModalSheet
- SettingsPage.tsx
- env
- notify_time
- variables
- ProductBulkEditModal.tsx
- .insertRequest
- fonts.go
- ProductsPage.test.tsx
- pwa.test.ts
- choose
- snooze_days
- trigger
- github.com/modelcontextprotocol/go-sdk/mcp.CallToolResult
- MockResizeObserver
- FormatExpirationMessage
- MockBarcodeDetector
- jsdom.d.ts
- AccountPreferencesPanel.tsx
- MockBarcodeDetector
- LabelPrintingPanel
- SettingsPage.test.tsx
- Variants and barcodes
- ShoppingBroker
- docker-entrypoint.sh
- RenderLabel
- Client
- itemized
- HierarchySelect
- i18next.d.ts
- Translation Glossary
- database/sql.DB
- .consumeNextItem
- openConcurrentTestServer
- registerTools
- .updateProduct
- net/http.Client
- .transferItem
- .createCategory
- mcp-oauth.md
- RawTCPDriver
- FORK.md — intentional differences from upstream
- TaxonomyPages.test.tsx
- configure/sso-account-linking.md
- Agent instructions

## God Nodes (most connected - your core abstractions)
1. `Server` - 366 edges
2. `doReq()` - 203 edges
3. `Open()` - 137 edges
4. `apiFetch()` - 135 edges
5. `writeError()` - 132 edges
6. `writeJSON()` - 132 edges
7. `writeInternalError()` - 122 edges
8. `NowUTC()` - 116 edges
9. `NewServer()` - 106 edges
10. `react` - 88 edges

## Surprising Connections (you probably didn't know these)
- `Architecture tour: scan and purchase` --references--> `ScannerDrawer()`  [EXTRACTED]
  docs/contributing/architecture-tour.md → web/src/components/ScannerDrawer.tsx
- `changelog.d fragments` --semantically_similar_to--> `Changelog fragment rules`  [INFERRED] [semantically similar]
  changelog.d/README.md → .agents/rules/changelog.md
- `Monthly salted instance ID hashing` --semantically_similar_to--> `Sensitive custom fields`  [INFERRED] [semantically similar]
  PRIVACY.md → docs/use/locations-and-categories.md
- `Public app embedding facade` --references--> `CheckpointAndClose()`  [EXTRACTED]
  docs/contributing/packages.md → app/app.go
- `Public app embedding facade` --references--> `OpenDB()`  [EXTRACTED]
  docs/contributing/packages.md → app/app.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Release preparation pipeline** — agents_skills_release_prepare_skill_release_prepare, agents_agents_security_reviewer_agent_security_reviewer, changelog_d_readme_changelog_fragments, changelog_changelog [EXTRACTED 1.00]
- **List to cart to put away flow** — docs_use_shopping_list_minimum_stock, docs_use_shopping_mode_in_cart_staging, docs_use_shopping_mode_shared_stores, docs_use_shopping_mode_receipt_matching [EXTRACTED 1.00]
- **Privacy-preserving update check** — privacy_update_check, docs_architecture_internal_updates, privacy_update_receiver_worker, privacy_monthly_salted_hashing [EXTRACTED 1.00]
- **Home Assistant integration paths** — docs_self_hosting_home_assistant_doc, docs_configure_home_assistant_itemized_hass, docs_configure_home_assistant_blueprints_rest_command_package, docs_configure_api_tokens_and_integrations_personal_api_token [INFERRED 0.85]

## Communities (194 total, 29 thin omitted)

### Community 0 - "HTTP Handlers & Responses"
Cohesion: 0.08
Nodes (22): deriveCustomFieldKey(), isValidCustomFieldScope(), isValidCustomFieldType(), normalizeDatePtr(), parseConsumeReason(), parseOptionalLocationIDBody(), parsePositiveQueryInt(), parseProductConsumeOptions() (+14 more)

### Community 1 - "Classifier"
Cohesion: 0.24
Nodes (5): TestConfigEnabledIndependentOfReceiptModel(), dataURL(), Classifier, Config, ReceiptImage

### Community 2 - "MiddlewareWithTrust"
Cohesion: 0.33
Nodes (6): consistentRawPath(), MiddlewareWithTrust(), reconcileRawPath(), stripBase(), TestContextAccessors(), WithBasePath()

### Community 3 - "Users & Auth Service"
Cohesion: 0.10
Nodes (33): APIToken, OIDCUserOptions, OIDCUserResult, Service, Session, User, CheckPassword(), generateRandomToken() (+25 more)

### Community 4 - ".publishInventoryChanged"
Cohesion: 0.07
Nodes (44): bulkItemFields, bulkItemUpdatePlan, bulkLoadedItem, customFieldOp, Item, itemPatchResult, putAwayPlacementResult, variantBarcodeInput (+36 more)

### Community 5 - "mcp_test.go"
Cohesion: 0.05
Nodes (104): apiError, Barcode, BarcodeInput, bulkProductFieldPatch, CategoryInput, ErrorSpec, EventBroker, ExistingProductRef (+96 more)

### Community 6 - "context.Context"
Cohesion: 0.04
Nodes (54): bulkProductTarget, Category, CategoryCustomField, loadedEntityCustomValues, Location, purchaseWorkflowRequest, shoppingListPending, sqlExecer (+46 more)

### Community 7 - "Server Construction & Demo Mode"
Cohesion: 0.06
Nodes (79): TestAdminUserRoleManagement(), TestAuthStatusPrintersEnabled(), TestAutoReprintOnDueDateChangeAndInventoryAudit(), TestCalculatedRollingAverageDueDays(), TestForceOIDCSettingAndLoginEnforcement(), TestFullAPILifecycle(), TestFuzzyProductSearch(), TestMergeProductsAndAliasResolution() (+71 more)

### Community 8 - ".buildSettingsUpdatePlan"
Cohesion: 0.13
Nodes (24): receiptApplyRequest, receiptApplyUpdate, settingsPatch, settingsUpdatePlan, shoppingListCheckInput, parseStrictPositiveInt64(), newSettingsUpdatePlan(), parsePatchBoundedInt() (+16 more)

### Community 9 - "domain/shopping.go"
Cohesion: 0.13
Nodes (21): ShoppingListItem, LayoutCategoryNode, ResolvedLayoutCategory, StoreLayoutRule, buildShoppingListItem(), shoppingListBaseNeed(), CalculatePurchaseDueDate(), CalculateRollingAverageDueDays() (+13 more)

### Community 10 - "Store"
Cohesion: 0.13
Nodes (7): formatTime(), hashValue(), issuerFromContext(), scanClient(), randomToken(), rowScanner, Store

### Community 11 - "Store"
Cohesion: 0.09
Nodes (19): AllDigestDays(), parseDigestDays(), resolveDigestSchedule(), TestValidateTimezone(), ValidateDigestDays(), ValidateDigestTime(), ValidateTimezone(), containsDay() (+11 more)

### Community 12 - "Domain Model & Measurements"
Cohesion: 0.12
Nodes (32): trackedProductMeta, Measurement, measurementDimension, UnitPrice, firstPositiveMeasurementValueAndUnit(), preserveUnitClearValue(), Seed(), measurementDimensions() (+24 more)

### Community 13 - "ProductDetailPage.test.tsx"
Cohesion: 0.36
Nodes (7): chooseMenuItem(), editItemViaMenu(), editMenuPrintItem(), jsonResponse(), MOCK_PRODUCT_RESPONSE, mockBaseFetch(), openItemMenu()

### Community 14 - "Server"
Cohesion: 0.04
Nodes (33): availablePrinter, baseURLResolution, batchLabelEntry, defaultLanguageResolution, ListItemsParams, PrinterRecord, Server, updateCheckResolution (+25 more)

### Community 15 - "Action Menus & Bulk Bars"
Cohesion: 0.07
Nodes (41): i18next, react-dom, dependencies, i18next@^27.2.16, lucide-react@^0.475.0, react@^19.0.0, react-dom@^19.0.0, react-i18next@^18.0.4 (+33 more)

### Community 16 - ".populateProductStats"
Cohesion: 0.13
Nodes (12): Product, ProductLocationCount, rowScanner, buildLocationCounts(), matchAndRankProducts(), nullFloatPtr(), scanProduct(), nullFloat64Ptr() (+4 more)

### Community 17 - "time.Time"
Cohesion: 0.09
Nodes (33): loginRateLimiter, ProductPartialForecast, Querier, ConsumptionSample, DepletionForecast, OpenedItemInput, pruneTimes(), TestLoginRateLimiterReservationReleasesWithoutCharge() (+25 more)

### Community 18 - "testing.T"
Cohesion: 0.04
Nodes (87): apiExampleBlock, llmOverrideServer(), TestLLMOverrideHidesSettingsAndStaysActive(), TestLLMOverrideRejectsSettingMutations(), TestNotificationPrefsCallbackOnSettingsTimezoneChange(), newSubpathServer(), requestWithPrefix(), TestSubpathBaseURLPrecedence() (+79 more)

### Community 19 - "Release Tooling"
Cohesion: 0.13
Nodes (30): changelogInfo, fragmentSet, jsonFrame, jsonSpan, options, semver, bumpJSONFile(), bumpOptionalRegexFile() (+22 more)

### Community 20 - "Web Package Dependencies"
Cohesion: 0.08
Nodes (36): @axe-core/playwright, gray-matter, jsdom, marked, tailwindcss, @tailwindcss/vite, @testing-library/jest-dom, tsx (+28 more)

### Community 21 - "ProductsPage"
Cohesion: 0.07
Nodes (22): ProductsPage(), dismissStatusToast(), dismissUndoToast(), executeBulkConsumeAll(), handleBulkAddToShoppingList(), handleBulkConsume(), handleBulkMarkBought(), handleBulkMarkSpoiled() (+14 more)

### Community 22 - "CI Deploy Workflows"
Cohesion: 0.07
Nodes (34): run, defaults, if, needs, runs-on, steps, CLOUDFLARE_ACCOUNT_ID, CLOUDFLARE_API_TOKEN (+26 more)

### Community 23 - "BarcodeScanner.tsx"
Cohesion: 0.10
Nodes (33): zxing-wasm, zxing-wasm@^3.1.7, buildCornerBracketPaths(), clamp(), computeScanOverlayGeometry(), extractNativeDetectorQuad(), extractZxingQuad(), isFinitePoint() (+25 more)

### Community 24 - "ScannerDrawer.tsx"
Cohesion: 0.06
Nodes (88): Category, CustomFieldsMap, fetchCategoryFields(), invalidateInventoryQueries(), Item, LabelPrintMode, Location, PrintLabelResponse (+80 more)

### Community 25 - "Scanner Drawer & Due Dates"
Cohesion: 0.15
Nodes (26): formatItemLabel(), ScannerDrawerContent(), addCandidatesToTransfer(), applyCandidateItems(), applyCategoryDefaultLocation(), applyInventoryAudit(), applyPurchaseProduct(), associateUnknownBarcode() (+18 more)

### Community 26 - "Shopping Page & Label Printing"
Cohesion: 0.07
Nodes (28): Architecture tour: scan and purchase, ApiError, ShoppingCommitResponse, ShoppingListItemView, ShoppingPutAwayDoneResponse, ShoppingPutAwayItem, ShoppingTransferResponse, useReceiptMatchEnabled() (+20 more)

### Community 27 - "upc_test.go"
Cohesion: 0.09
Nodes (25): roundTripFunc, countingTransport, roundTripFunc, countingTransport, checkRedirect(), isTrustedOpenFactsHost(), NewClient(), sourceFromHost() (+17 more)

### Community 28 - "Stores & Event Brokers"
Cohesion: 0.17
Nodes (11): NewDiskStore(), NewID(), TestDiskStoreContract(), TestDiskStoreMissingBlob(), TestDiskStoreShardedLayoutAndSweep(), TestInvalidIDsRejected(), testStoreContract(), ValidateID() (+3 more)

### Community 29 - "Currency & Price History"
Cohesion: 0.21
Nodes (22): fetchProductPriceHistory(), PriceHistory, PriceHistoryComparisonBasis, PriceHistoryEntry, buildStoreColorMap(), formatChartTickValue(), formatCompactMeasurement(), formatShortDate() (+14 more)

### Community 30 - "Shopping List Tests"
Cohesion: 0.16
Nodes (24): shoppingListTestEnv, TestBulkUpdateItems(), TestCountMeasurementProductVariantPurchaseAndCart(), TestCreateVariantWithBarcodesAtomic(), TestPurchaseAndCreateItemsSetAsDefaultLocation(), TestShoppingListQuantityClearedOnPurchaseWorkflows(), bodyHas(), decodeShoppingListItem() (+16 more)

### Community 31 - "Update Checker"
Cohesion: 0.23
Nodes (10): NewChecker(), normalizeVersion(), saveCachedStatus(), TestCheckerHeadersCacheAndUpgradeClear(), TestCheckerSkipsDevPrereleaseAndRespectsOptOut(), TestCheckerTimeoutAndShutdownCancellation(), TestCheckerVersionAwareStartupAndScheduling(), CachedStatus (+2 more)

### Community 32 - "Settings Panels & Help"
Cohesion: 0.19
Nodes (22): lucide-react, react-i18next, AppSettings, HelpContext, HelpContextValue, useHelp(), AI_PRESETS, AiClassificationPanelProps (+14 more)

### Community 33 - "Label Rendering"
Cohesion: 0.24
Nodes (13): closeBlockFaces(), closeRowLayouts(), computeRowBands(), fontPoints(), layoutBlocks(), measureString(), renderTextGrid(), truncateToWidth() (+5 more)

### Community 34 - "Update Metrics Worker"
Cohesion: 0.12
Nodes (25): ALLOWED_INSTALL_METHODS, BreakdownRow, CheckinHeaders, constantTimeEqual(), Env, fetch(), handleLatest(), handlePublishRelease() (+17 more)

### Community 35 - "Docs Check & Generation"
Cohesion: 0.11
Nodes (22): checkDocs(), checkDocsWithReport(), CheckOptions, checkReadmeFile(), CheckResult, stripCode(), USER_GUIDE_WORD_LIMIT, USER_GUIDE_WORD_WARNING (+14 more)

### Community 36 - "Products Page & Scroll Restore"
Cohesion: 0.24
Nodes (7): clearListSelection(), clearSavedScrollPositions(), consumeMainScrollPosition(), resetLastInventoryUrl(), restoreMainScrollPosition(), savedListSelections, savedScrollPositions

### Community 37 - "Web API Types"
Cohesion: 0.07
Nodes (30): APIToken, AvailablePrinter, Barcode, ConsumedReason, ConsumeItemResponse, CustomFieldImageUploadResponse, DepletionForecast, LabelTemplateQR (+22 more)

### Community 38 - "net/http.Handler"
Cohesion: 0.09
Nodes (50): apiRoundTripFunc, receiptTestFile, ResolveResponse, setupCatalogTestServer(), TestBulkReclassifySuggestAndApply(), TestCatalogAwareUPCClassifyAndAuthStatusLLMEnabled(), TestDuplicateProductNameGuard(), TestIndependentClassificationAndReceiptScanningConfiguration() (+42 more)

### Community 39 - "net/netip.Prefix"
Cohesion: 0.29
Nodes (8): parseCIDRList(), ParseOptionalTrustedProxies(), TestParseOptionalTrustedProxies(), addrInPrefixes(), clientIP(), isPrivateOrLocal(), stripPort(), TestClientIPProxyTrustModes()

### Community 40 - "main"
Cohesion: 0.17
Nodes (23): CheckpointAndClose(), convertScheduleSnapshot(), New(), OpenDB(), decode(), doJSON(), setupAdmin(), TestEmbeddedInstanceIgnoresDefaultLanguageEnvWhenIsolated() (+15 more)

### Community 41 - "itemized_patch"
Cohesion: 0.10
Nodes (23): Accept, Authorization, Content-Type, headers, method, timeout, url, content_type (+15 more)

### Community 42 - "TestRenderLabelRotation"
Cohesion: 0.24
Nodes (9): crc16XMODEM(), EncodeZPL(), encodeZPLZ64(), EncodeMultiPagePDF(), assertDisjointRects(), TestEncodeZPLZ64RoundTrip(), TestPDFEncoding(), TestRenderBitmapResponsiveLayoutAndPNG() (+1 more)

### Community 43 - "ref_vitest"
Cohesion: 0.18
Nodes (8): @tanstack/react-query, @testing-library/react, App(), testUser, HelpProvider(), baseProps(), MOCK_PRODUCT_DETAIL, MOCK_SEARCH_PRODUCTS

### Community 44 - ".BeginAuth"
Cohesion: 0.12
Nodes (16): mockOIDCProvider, OIDCConfig, OIDCManager, OIDCResult, pendingOIDCState, TestOIDCManagerRoutesRequestsThroughInjectedHTTPClient(), extractGroupsClaim(), NewOIDCManager() (+8 more)

### Community 45 - "Scanner.test.tsx"
Cohesion: 0.13
Nodes (6): MockAudioContext, ModalBarcodeDetector, { prepareZXingModuleMock, readBarcodesMock }, PurchaseBarcodeDetector, SpatialBarcodeDetector, SCAN_MODE_STORAGE_KEY

### Community 46 - "@tanstack/react-query"
Cohesion: 0.17
Nodes (14): react-router-dom, AppRoutes(), AppRoutesProps, LazyHelpPage, queryClient, BrandLogo(), BrandLogoProps, AuthPage() (+6 more)

### Community 47 - "a11y.ts"
Cohesion: 0.16
Nodes (17): playwright, playwright@^1.65.1, assertAxeClean(), assertNoHorizontalOverflow(), findFreePort(), main(), MIME, startStaticServer() (+9 more)

### Community 48 - "pairingStore"
Cohesion: 0.18
Nodes (10): pairingMetadata, pairingPollResult, pairingSession, pairingStore, formatPairingCode(), newPairingStore(), normalizePairingCode(), randomPairingCode() (+2 more)

### Community 49 - "HelpPage.tsx"
Cohesion: 0.13
Nodes (20): splitSuffix(), withBaseInHTML(), withoutBase(), ContextualHelpDrawer(), handleContentClick(), ContextualHelpDrawerProps, HelpBundle, SectionNavGroup (+12 more)

### Community 50 - "setupTestServer"
Cohesion: 0.09
Nodes (44): TestInvokeThroughRoutes(), overlayPatch(), patchIDArg(), patchInt64(), authCtx(), mustCreateVariantTool(), setupTestServer(), TestConsumeItemAlreadyConsumed() (+36 more)

### Community 51 - "AiClassificationPanel"
Cohesion: 0.67
Nodes (3): AiClassificationPanel(), applyPreset(), clearTestFeedback()

### Community 52 - "RenderedLabel"
Cohesion: 0.18
Nodes (9): EncodeBrotherQL(), EncodeTSPL(), runTCPDriverTest(), TestDriversZPLIPPPDFBrotherQLTSPLAndBrowser(), TestRawTCPDriverNormalizesEndpointOnDial(), capturePrintDriver, Driver, PrinterConfig (+1 more)

### Community 53 - "compilerOptions"
Cohesion: 0.10
Nodes (19): compilerOptions, types, extends, include, compilerOptions, allowImportingTsExtensions, isolatedModules, jsx (+11 more)

### Community 54 - "newTestStore"
Cohesion: 0.14
Nodes (18): newClientAuthenticationStrategy(), NewService(), newReplayFixture(), newTestClient(), newTestRequest(), newTestStore(), TestAuthorizationCodeReplayAndRevocation(), TestCleanupExpiredOAuthRows() (+10 more)

### Community 55 - ".ParseReceipt"
Cohesion: 0.11
Nodes (25): NormalizeLanguageCode(), TestNormalizeLanguageCode(), buildNamingConventionRules(), buildPrompt(), buildPromptWithContext(), extractJSONObject(), isValidMeasurementTuple(), languageDisplayName() (+17 more)

### Community 56 - "with"
Cohesion: 0.10
Nodes (20): with, cache, cache-dependency-path, cache-from, cache-to, context, flavor, go-version-file (+12 more)

### Community 57 - "time.Duration"
Cohesion: 0.10
Nodes (15): main(), Manager, RebuildFTS(), alignNextReset(), retryDelay(), ParseByteSize(), TestParseByteSize(), LocalTimezoneName() (+7 more)

### Community 58 - "ThemeContext.tsx"
Cohesion: 0.13
Nodes (22): ThemePreference, applyResolvedTheme(), DARK_THEME_COLOR, getSystemDark(), LIGHT_THEME_COLOR, normalizeThemePreference(), readStoredPreference(), ResolvedTheme (+14 more)

### Community 59 - "setupBulkProductsTest"
Cohesion: 0.47
Nodes (10): createBulkTestProduct(), createTestCategory(), createTestLocation(), getTestProduct(), setupBulkProductsTest(), TestBulkProductsAtomicPartialUpdateAndDedupe(), TestBulkProductsDisableDueDateNonDestructive(), TestBulkProductsRecategorizeSkipsRequiredCustomFieldsAndPreservesValues() (+2 more)

### Community 60 - ".ParseReceipt"
Cohesion: 0.24
Nodes (21): NewClassifier(), extractReclassifyPromptItems(), mockOpenAIReclassifyResp(), strconvQuote(), TestBuildPromptsRespectLanguageAndAutoMode(), TestClassifierBlocksCrossHostRedirects(), TestClassifierCatalogContextAndMatchedProductValidation(), TestClassifierFlexibleJSONParsing() (+13 more)

### Community 61 - "QrActionPage.test.tsx"
Cohesion: 0.27
Nodes (6): QrActionPage(), LocationEcho(), mergedProduct, renderQrRoute(), sampleLocation, sampleProduct

### Community 62 - "Architecture overview"
Cohesion: 0.12
Nodes (19): Architecture overview, internal/api HTTP API package, internal/auth Auth package, internal/basepath Base path package, internal/db Database package, internal/demo Demo package, internal/docsverify Docs drift test package, internal/media Media blob storage package (+11 more)

### Community 63 - "updates/package.json"
Cohesion: 0.13
Nodes (19): @cloudflare/workers-types, wrangler, devDependencies, @cloudflare/workers-types@^5.20261217.1, typescript@^5.7.3, vite@^8.4.5, vitest@^5.1.2, wrangler@^4.177.0 (+11 more)

### Community 64 - "Message"
Cohesion: 0.13
Nodes (14): stubPushChannel, NewWebPushChannel(), openNotifyUnitDB(), TestUpsertWebPushTargetRejectsUnsafeEndpoints(), TestValidateWebPushEndpoint(), TestWebPushChannelRejectsPreexistingUnsafeDBRowOnSend(), TestWebPushChannelRejectsRedirects(), ValidateWebPushEndpoint() (+6 more)

### Community 65 - "mcp-tools.md"
Cohesion: 0.08
Nodes (22): 1. Create a Personal API Token, 2. Configure your AI assistant, 3. Start a conversation, Available tools, Claude Desktop, Demo mode, How it works, Role-based access (+14 more)

### Community 66 - "release"
Cohesion: 0.12
Nodes (17): needs, permissions, runs-on, runs-on, jobs, build-and-push, docs, release (+9 more)

### Community 67 - "Item"
Cohesion: 0.20
Nodes (6): ConsumeAllItemsResult, ConsumeItemResult, ConsumeNextItemResult, GetLocationResult, GetProductResult, ListProductsResult

### Community 68 - "MediaSpec"
Cohesion: 0.47
Nodes (4): DefaultDPI(), TestValidateMediaSpecRotation(), ValidateMediaSpec(), MediaSpec

### Community 69 - "lib.ts"
Cohesion: 0.12
Nodes (16): Audience, countWords(), DocFrontMatter, DocHeading, DocImage, DocLink, ENTRY_POINTS, EntryPointId (+8 more)

### Community 70 - "LabelPrintingPanel.tsx"
Cohesion: 0.11
Nodes (19): AnchorPosition, LabelTemplate, LabelTemplateField, LabelTemplateSpec, PrinterDriver, PrinterMediaType, PrinterRotation, PrintersResponse (+11 more)

### Community 71 - "Layout.tsx"
Cohesion: 0.13
Nodes (23): UpdateAvailable, buildHierarchyTree(), build(), flattenHierarchyTree(), walk(), formatDemoCountdown(), Layout(), handleDismissUpdate() (+15 more)

### Community 72 - "UPC lookup and AI classification"
Cohesion: 0.28
Nodes (9): internal/llm LLM client package, internal/upc UPC lookup package, Optional AI product classification, UPC lookup and AI classification, Open Facts barcode lookup, Barcode scanning and workflows, QR Quick Action, Five scanning workflows (+1 more)

### Community 73 - "NumberInput.tsx"
Cohesion: 0.19
Nodes (26): clampNumber(), evaluateMathExpression(), parseExpr(), parsePrimary(), parseTerm(), parseUnary(), skipWs(), formatResolvedNumber() (+18 more)

### Community 74 - "react"
Cohesion: 0.23
Nodes (10): react, ConfirmModal(), ConfirmModalProps, clearStoredLayoutIfMatches(), StoreLayoutsPage(), handleConfirmDelete(), refreshStoreQueries(), mockCategories (+2 more)

### Community 75 - "ProductDetailPage"
Cohesion: 0.13
Nodes (26): openPDFForPrint(), ProductDetailPage(), buildItemActionGroups(), dismissStatusToast(), dismissUndoToast(), executeBulkDelete(), executeDeleteProduct(), executeSingleDelete() (+18 more)

### Community 76 - "itemized README"
Cohesion: 0.11
Nodes (35): internal/printer Printer package, Admin and Member roles, Household accounts and OIDC SSO, AUTH_MODE=home_assistant managed accounts, Label printing and visual label designer, Product Label Mode, Printed QR labels (/go/ URLs), Visual Label Designer (+27 more)

### Community 77 - "search.go"
Cohesion: 0.24
Nodes (14): SearchMatch, matchChildSearchNames(), extractWords(), keywordMatchesText(), MatchProductChildSearch(), MatchProductSearch(), NormalizeSearchQuery(), SearchKeywords() (+6 more)

### Community 78 - "CustomFieldsInputs.tsx"
Cohesion: 0.08
Nodes (32): CategoryCustomField, customFieldImageUrl(), CustomFieldValue, uploadCustomFieldImage(), CustomFieldImageValue(), CustomFieldImageValueProps, ImageLightbox(), ImageLightboxProps (+24 more)

### Community 79 - ".MediaReady"
Cohesion: 0.10
Nodes (8): cancelOnFirstPrintDriver, countingPrintDriver, failingNthDriver, fakeAutoDetectDriver, fakeDriver, withProbeTimeout(), recordingDriver, BrowserPDFDriver

### Community 80 - "newOAuthAPITestServer"
Cohesion: 0.15
Nodes (32): uploadImageMultipart(), oauthJSONRequest(), TestOAuthClientManagement(), TestOAuthClientManagementDisabled(), TestOAuthClientNameValidation(), TestOAuthClientRedirectURIsNormalized(), TestOAuthTokenRejectsWrongOrMissingClientSecret(), TestOAuthAccessTokenExpiryAndAudience() (+24 more)

### Community 82 - "itemized Changelog"
Cohesion: 0.07
Nodes (39): Category-scoped custom fields (1.16.0), itemized Changelog, Consume All bulk action (1.11.1), Consumed dispositions and history (1.9.0), Home Assistant auth mode (1.6.1), Home Assistant pairing and SSE event stream (1.6.2), Image custom fields (1.17.0), Variable item measurements (1.17.0) (+31 more)

### Community 83 - "i18n/index.ts"
Cohesion: 0.21
Nodes (11): StoreSelect(), StoreSelectProps, applyLanguage(), loadedLocales, loadLanguageBundle(), localeLoaders, decimalSeparatorCache, formatDecimalNumber() (+3 more)

### Community 84 - "currency.ts"
Cohesion: 0.24
Nodes (13): PurchaseItemForm(), currencyDisplayNamesCache, CurrencyOption, DEFAULT_CURRENCY_CODE, formatCurrencyOptionLabel(), getCurrencyMinorUnits(), MINOR_UNITS_MAP, minorUnitsToInputString() (+5 more)

### Community 85 - "Architecture overview"
Cohesion: 0.17
Nodes (14): Local development setup, internal/api package, internal/auth package, internal/db package, internal/demo package, internal/docsverify package, internal/domain package, internal/llm package (+6 more)

### Community 87 - "TaxonomyPages.tsx"
Cohesion: 0.23
Nodes (14): RFC-3339, useAuditIntervalDays(), auditFreshnessLabel(), daysSinceAudit(), isAuditOverdue(), LocationDetailPage(), handleConfirmDelete(), refreshLocations() (+6 more)

### Community 88 - "tag"
Cohesion: 0.15
Nodes (13): tag, on, pull_request, push, workflow_dispatch, branches, branches, tags (+5 more)

### Community 89 - "build.ts"
Cohesion: 0.29
Nodes (17): buildAllDocs(), BuildResult, buildSearchScript(), buildSidebarHtml(), buildStylesheet(), buildTocHtml(), detectDocsVersion(), generateHelpFilesContent() (+9 more)

### Community 90 - "StoreLayoutEditorModal.tsx"
Cohesion: 0.13
Nodes (15): StoreLayoutCategoryRule, EditableRow, StoreLayoutEditorModal(), handleDelete(), moveRow(), arrayMove(), DragSession, findNearestScrollParent() (+7 more)

### Community 91 - "NotificationsCard.tsx"
Cohesion: 0.09
Nodes (20): NotificationConfig, NotificationDeliveryResult, NotificationPreferences, NotificationTarget, ALL_WEEKDAYS, arrayBufferToBase64Url(), detectPushEnvironment(), DISPLAY_WEEKDAYS (+12 more)

### Community 92 - "ReceiptMatchModal.tsx"
Cohesion: 0.09
Nodes (28): applyReceipt(), matchReceipt(), ReceiptMatchResult, MEASUREMENT_UNITS, cartItemMeasurement(), compactMeasurementPayload(), draftForLine(), makePreview() (+20 more)

### Community 93 - "Inventory and expiration tracking"
Cohesion: 0.21
Nodes (13): internal/domain Domain logic package, Category custom fields, Inventory and expiration tracking, Due-date rules (rolling average, open/freeze/thaw), Price history and unit pricing, Variable measurement per item, Search and keyboard shortcuts, FTS5 trigram typo-tolerant search (+5 more)

### Community 94 - "time.Duration"
Cohesion: 0.23
Nodes (6): isRetryableIPPStatus(), makeAttrCollection(), NormalizeIPPEndpoint(), TestIPPDriverTransientRetryAndMalformedResponse(), TestNormalizeIPPEndpointAndSSRFHardening(), IPPDriver

### Community 95 - "doReq"
Cohesion: 0.06
Nodes (62): variantTestEnv, doReq(), createTestCategoryForCatDefaults(), createTestLocationForCatDefaults(), TestCategoryDefaultLocationCRUDAndInheritance(), TestCategoryDefaultLocationProductCreationFallback(), TestDisableDueDateProductCRUDAndSuppression(), TestDisableDueDateShoppingAndLabels() (+54 more)

### Community 96 - "ProductsPage.tsx"
Cohesion: 0.07
Nodes (36): ConsumeAllItemsResponse, OpenItemResponse, ProductLocationCount, ScanResolution, ShoppingListDeleteResponse, HierarchyPath(), HierarchyPathProps, splitHierarchyPath() (+28 more)

### Community 97 - "withBase"
Cohesion: 0.21
Nodes (8): appBasePath, normalizeBase(), readMetaBasePath(), BaseModule, loadBasePath(), withBase(), ShoppingStreamEvent, useShoppingStream()

### Community 98 - "ItemEditModal.tsx"
Cohesion: 0.20
Nodes (12): BulkFieldRow(), BulkFieldRowProps, customFieldsToDraft(), MeasurementFields(), Harness(), EditFieldKey, FieldConsensus, getConsensus() (+4 more)

### Community 99 - "compilerOptions"
Cohesion: 0.17
Nodes (11): compilerOptions, isolatedModules, lib, module, moduleResolution, noEmit, skipLibCheck, strict (+3 more)

### Community 100 - ".handleUpdatePrinter"
Cohesion: 0.14
Nodes (8): IsIPPDriver(), IsRawTCPDriver(), IsValidDriver(), NormalizeRawTCPEndpoint(), ParseMediaReady(), LabelPayload, PrintJob, Service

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
Cohesion: 0.44
Nodes (6): buildReclassifyPrompt(), isTimeoutError(), SanitizeProbeError(), ProductCandidate, ReclassifyInput, ReclassifySuggestion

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

### Community 112 - "net/url.Values"
Cohesion: 0.14
Nodes (8): countingClientAuthenticationStrategy, GrantMCP(), TestCleanupExpiredRetainsAuthorizeCodeReplayEvidence(), TestCleanupExpiredRetainsRotatedRefreshTokenReplayEvidence(), cloneValues(), tokenRequest(), clientAuthenticationStrategy, replayFixture

### Community 114 - "pwa-basepath.test.ts"
Cohesion: 0.20
Nodes (5): ClickListener, NodeFs, NodePath, PushListener, WorkerHarness

### Community 115 - "release-prepare skill"
Cohesion: 0.14
Nodes (7): security-reviewer subagent, Changelog fragment rules, itemized-ha-app release cascade, Home Assistant App contract, Conditional Home Assistant App smoke test, release-prepare skill, changelog.d fragments

### Community 116 - "LanguageContext.tsx"
Cohesion: 0.23
Nodes (17): LanguageContext, LanguageContextValue, LanguageProvider(), LanguageProviderProps, readStoredLanguage(), Probe(), useLanguage(), writeStoredLanguage() (+9 more)

### Community 117 - "ShoppingPage.test.tsx"
Cohesion: 0.22
Nodes (4): FakeEventSource, mockCategories, mockLayouts, mockLocations

### Community 118 - "openTestDB"
Cohesion: 0.25
Nodes (25): NewStore(), boolPtr(), emptyIntsPtr(), intsPtr(), openTestDB(), seedDigestInventory(), strPtr(), TestGetBaseURLIsolationForEmbeddedStores() (+17 more)

### Community 119 - "Home Assistant integration"
Cohesion: 0.50
Nodes (9): Browser pairing (/pair), API tokens and external integrations, GET /api/summary endpoint, Personal API Token (itm_), Home Assistant blueprints, itemized_rest_commands.yaml package, Home Assistant integration, itemized-hass HACS integration (+1 more)

### Community 120 - "blueprints_test.go"
Cohesion: 0.53
Nodes (6): mappingValue(), parseYAML(), scalarValues(), TestBlueprintStructure(), TestRestCommandPackage(), walk()

### Community 121 - "HierarchySelect.tsx"
Cohesion: 0.19
Nodes (13): collectDescendantIds(), HierarchyItem, HierarchySelectProps, SAMPLE_LOCATIONS, TreeNode, CategoryModal(), submit(), LocationModal() (+5 more)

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
Cohesion: 0.11
Nodes (21): apiFetch(), bulkConsumeItems(), consumeAllProductItems(), consumeItem(), consumeNextProductItem(), openNextProductItem(), handleLogout(), handleSave() (+13 more)

### Community 130 - "i18n/check.ts"
Cohesion: 0.22
Nodes (11): __dirname, extractPlaceholders(), FlatMap, flatten(), loadLocale(), LOCALES_DIR, main(), parseTargetLocales() (+3 more)

### Community 131 - "toolDeps"
Cohesion: 0.19
Nodes (11): TestAddToShoppingListTool(), TestDemoModeMutatingToolsRejected(), TestDemoModeVariantBarcodeToolsRejected(), TestRemoveFromShoppingListTool(), addToShoppingListInput, createBarcodeInput, deleteBarcodeInput, deleteVariantInput (+3 more)

### Community 132 - "GeneralSettingsPanel"
Cohesion: 0.50
Nodes (4): triggerUpdateCheck(), GeneralSettingsPanel(), handleCheckNow(), isNewerStableVersion()

### Community 133 - "newHATestServer"
Cohesion: 0.11
Nodes (28): containsSubstr(), doJSONReqWithCookie(), jsonContainsString(), setupCustomFieldsTestServer(), TestCategoryCustomFieldDefinitionsAndInheritance(), TestCategoryCustomFieldsRequiredEnforcement(), TestPATDeniedCategoryCustomFieldMutations(), TestPATDeniedCategoryCustomFieldMutationsHomeAssistantMode() (+20 more)

### Community 134 - "ModalSheet"
Cohesion: 0.21
Nodes (9): BarcodeScanModal(), clearPendingClose(), handleClose(), BarcodeScanModalProps, ScanSource, ModalBackdrop(), ModalBackdropProps, ModalSheet() (+1 more)

### Community 136 - "SettingsPage.tsx"
Cohesion: 0.17
Nodes (12): AuthStatus, User, SectionNavItem, AccountPreferencesPanelProps, SsoLinkCard(), SsoLinkCardProps, AuthPageProps, PairPageProps (+4 more)

### Community 137 - "env"
Cohesion: 0.33
Nodes (6): DEPLOY_HOOK, GH_REPO, GH_TOKEN, PUBLISH_TOKEN, RELEASE_TAG, env

### Community 138 - "notify_time"
Cohesion: 0.33
Nodes (6): notify_time, default, description, name, selector, time

### Community 139 - "variables"
Cohesion: 0.33
Nodes (6): variables, base_url, max_items, notify_action, person, zone

### Community 140 - "ProductBulkEditModal.tsx"
Cohesion: 0.13
Nodes (17): BulkProductFieldKey, DuePolicy, DuePolicySelectValue, FieldConsensus, getConsensus(), LabelModeSelectValue, parseIntegerString(), PartialStockSelectValue (+9 more)

### Community 141 - ".insertRequest"
Cohesion: 0.23
Nodes (6): issuerMatches(), marshalRequest(), nullableString(), parseTime(), subjectUserID(), requestRow

### Community 142 - "fonts.go"
Cohesion: 0.36
Nodes (3): Bold(), load(), Regular()

### Community 143 - "ProductsPage.test.tsx"
Cohesion: 0.15
Nodes (9): createShoppingListFetch(), MOCK_PRODUCTS, renderProductsPage(), renderProductsPageWithLayout(), RICH_MOCK_PRODUCTS, SHOPPING_LIST_CATEGORIES, SHOPPING_LIST_ITEMS, SHOPPING_LIST_LOCATIONS (+1 more)

### Community 145 - "choose"
Cohesion: 0.40
Nodes (5): action, choose, conditions, condition, value_template

### Community 146 - "snooze_days"
Cohesion: 0.40
Nodes (5): snooze_days, default, description, name, selector

### Community 147 - "trigger"
Cohesion: 0.40
Nodes (5): trigger, at, event_type, id, platform

### Community 149 - "github.com/modelcontextprotocol/go-sdk/mcp.CallToolResult"
Cohesion: 0.16
Nodes (11): TestDemoModeReadOnlyToolsWork(), TestListCategoriesTool(), TestListItemsTool(), TestListLocationsTool(), TestListProductsTool(), TestListShoppingListTool(), TestSearchProductsTool(), listItemsInput (+3 more)

### Community 151 - "FormatExpirationMessage"
Cohesion: 0.47
Nodes (6): FormatExpirationMessage(), formatNamePreview(), FormatShoppingListMessage(), sortByDueDate(), DigestProduct, DigestSnapshot

### Community 154 - "AccountPreferencesPanel.tsx"
Cohesion: 0.18
Nodes (12): AccountPreferencesPanel(), handleSelectLanguage(), handleSelectScannerCamera(), saveAccount(), THEME_OPTIONS, getLanguageNativeName(), SUPPORTED_LANGUAGES, isMobileDevice() (+4 more)

### Community 156 - "LabelPrintingPanel"
Cohesion: 0.14
Nodes (13): defaultAlignForCell(), defaultDPIForDriver(), driverKind(), driverSupportsMediaType(), LabelPrintingPanel(), handleAddToSelectedCell(), handleDefaultLabelModeChange(), handleHouseholdDefaultPrinterChange() (+5 more)

### Community 157 - "SettingsPage.test.tsx"
Cohesion: 0.14
Nodes (10): PrinterRecord, LANGUAGE_STORAGE_KEY, OAuthClientsPanel(), renderPanel(), UsersSsoPanel(), SettingsPage(), ADMIN_USER, LocationProbe() (+2 more)

### Community 158 - "Variants and barcodes"
Cohesion: 1.00
Nodes (3): Variants and barcodes, Merge duplicate products, Product variants and barcodes

### Community 159 - "ShoppingBroker"
Cohesion: 0.80
Nodes (3): ShoppingBroker, ShoppingEvent, serveSSEStream()

### Community 161 - "RenderLabel"
Cohesion: 0.15
Nodes (19): TestDefaultTemplatesAndValidation(), TestRenderItemNameLayoutAndEmptySkip(), drawCellBlocks(), drawIcon(), drawQRCode(), partitionQRAndText(), qrFraction(), RenderLabel() (+11 more)

### Community 167 - "HierarchySelect"
Cohesion: 0.70
Nodes (5): HierarchySelect(), closeMenu(), handleCreateInline(), handleItemClick(), selectAndClose()

### Community 169 - "Translation Glossary"
Cohesion: 0.29
Nodes (6): Core Terminology — East Asian (`ja`, `zh-CN`, `zh-TW`, `ko`), Core Terminology — Romance & Nordics (`it`, `pt-BR`, `sv`, `nb`, `da`, `fi`), Core Terminology — Slavic & Turkish (`pl`, `cs`, `tr`), Core Terminology — Western Europe (`de`, `fr`, `es`, `nl`), Style Rules, Translation Glossary

### Community 170 - "database/sql.DB"
Cohesion: 0.23
Nodes (10): newOAuthRevocationFixture(), oauthGrantCount(), seedOAuthGrant(), TestOAuthTokensRevokedOnPasswordChangeAndReset(), NewStore(), EnsureInstanceID(), getSetting(), newUUIDv4() (+2 more)

### Community 171 - ".consumeNextItem"
Cohesion: 0.16
Nodes (11): normalizeConsumeReason(), TestConsumeAllItemsNoStock(), TestConsumeAllItemsTool(), TestConsumeNextItemProductNotFound(), TestConsumeNextItemTool(), TestCreateProductDuplicateName(), TestCreateProductTool(), TestDemoModeProductToolsRejected() (+3 more)

### Community 172 - "openConcurrentTestServer"
Cohesion: 0.38
Nodes (11): concResult, concurrentTestEnv, openConcurrentTestServer(), runConcurrently(), TestBulkConsumeCountsOnlyAffectedRows(), TestConcurrentConsumeAndOpenSameItem(), TestConcurrentConsumeNextSingleItem(), TestConcurrentConsumeNextTwoItems() (+3 more)

### Community 177 - "registerTools"
Cohesion: 0.21
Nodes (9): registerTools(), TestCreateLocationTool(), TestDeleteLocationTool(), TestGetLocationNotFound(), TestGetLocationTool(), TestLocationToolsDemoMode(), createLocationInput, deleteLocationInput (+1 more)

### Community 178 - ".updateProduct"
Cohesion: 0.17
Nodes (10): TestDeleteProductNotFound(), TestDeleteProductTool(), TestGetProductNotFound(), TestGetProductTool(), TestUpdateProductDuplicateName(), TestUpdateProductNotFound(), TestUpdateProductNullClearsField(), TestUpdateProductPartialPreservesFields() (+2 more)

### Community 179 - "net/http.Client"
Cohesion: 0.21
Nodes (7): originPort(), newHTTPClient(), cloneDefaultTransport(), newWebPushHTTPClient(), newWebPushHTTPClientWithProxy(), TestWebPushHTTPClientProxyRouting(), webPushRoundTripper

### Community 180 - ".transferItem"
Cohesion: 0.20
Nodes (9): mcpError(), TestDeleteItemTool(), TestDeleteItemToolNotFound(), TestDemoModeItemToolsRejected(), TestOpenItemTool(), TestTransferItemTool(), TestTransferItemToolUnknownLocation(), itemIDInput (+1 more)

### Community 181 - ".createCategory"
Cohesion: 0.20
Nodes (9): TestCategoryToolsDemoMode(), TestCreateCategoryTool(), TestCreateCategoryToolBlankName(), TestDeleteCategoryTool(), TestGetCategoryNotFound(), TestGetCategoryTool(), createCategoryInput, deleteCategoryInput (+1 more)

### Community 183 - "mcp-oauth.md"
Cohesion: 0.22
Nodes (8): claude.ai, Claude Code, Connect your client, Create a client, Enable OAuth, Home Assistant, Revocation and security, Subpath reverse proxies

### Community 184 - "RawTCPDriver"
Cohesion: 0.25
Nodes (6): safeWebPushDialContext(), TestSafeWebPushDialContextBlocksNonPublicIPs(), ValidatePublicIP(), safePrinterDialContext(), ValidatePrinterIP(), RawTCPDriver

### Community 186 - "FORK.md — intentional differences from upstream"
Cohesion: 0.29
Nodes (6): FORK.md — intentional differences from upstream, Fork-only files (new; no upstream counterpart, so no merge conflicts), Other intentional diffs vs upstream, Sync notes (2026-12-28, upstream 1.25.0), Syncing with upstream, Upstream-owned files with intentional modifications

### Community 188 - "configure/sso-account-linking.md"
Cohesion: 0.50
Nodes (3): Automatic linking by email, Linking by hand, When you cannot sign in

## Knowledge Gaps
- **39 isolated node(s):** `itemized`, `RFC-3339`, `itemized-ha-app release cascade`, `Home Assistant App contract`, `internal/api HTTP API package` (+34 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 810 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **29 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Architecture tour: scan and purchase` connect `Shopping Page & Label Printing` to `Server`, `Architecture overview`, `Layout.tsx`, `itemized Changelog`, `Architecture overview`?**
  _High betweenness centrality (0.401) - this node is a cross-community bridge._
- **Are the 161 inferred relationships involving `doReq()` (e.g. with `.createItems()` and `.createProduct()`) actually correct?**
  _`doReq()` has 161 INFERRED edges - model-reasoned connections that need verification._
- **What connects `itemized`, `RFC-3339`, `itemized-ha-app release cascade` to the rest of the system?**
  _39 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `HTTP Handlers & Responses` be split into smaller, more focused modules?**
  _Cohesion score 0.07913669064748201 - nodes in this community are weakly interconnected._
- **Why does `BarcodeScanner` connect `Shopping Page & Label Printing` to `BarcodeScanner.tsx`, `ScannerDrawer.tsx`, `Scanner Drawer & Due Dates`, `Scanner.test.tsx`, `ModalSheet`?**
  _High betweenness centrality (0.226) - this node is a cross-community bridge._
- **Should `Users & Auth Service` be split into smaller, more focused modules?**
  _Cohesion score 0.09943502824858758 - nodes in this community are weakly interconnected._
- **Why does `Server` connect `Server` to `HTTP Handlers & Responses`, `Classifier`, `Users & Auth Service`, `.publishInventoryChanged`, `mcp_test.go`, `context.Context`, `Server Construction & Demo Mode`, `.buildSettingsUpdatePlan`, `Store`, `.populateProductStats`, `time.Time`, `testing.T`, `upc_test.go`, `Stores & Event Brokers`, `Shopping List Tests`, `Update Checker`, `net/http.Handler`, `net/netip.Prefix`, `main`, `.BeginAuth`, `pairingStore`, `setupTestServer`, `newTestStore`, `time.Duration`, `setupBulkProductsTest`, `Message`, `Item`, `newOAuthAPITestServer`, `.computeProductPriceHistory`, `doReq`, `.handleUpdatePrinter`, `setupImageTestServer`, `toolDeps`, `newHATestServer`, `ShoppingBroker`, `database/sql.DB`, `openConcurrentTestServer`, `registerTools`?**
  _High betweenness centrality (0.197) - this node is a cross-community bridge._