# Spec Delta

## MODIFIED Requirements

### Requirement: Supported languages and embedded lazy-loaded catalogs
The web app SHALL support 18 locales: `en`, `de`, `fr`, `es`, `nl`, `it`, `pt-BR`, `pl`, `sv`, `nb`, `da`, `fi`, `cs`, `ja`, `zh-CN`, `zh-TW`, `ko`, and `tr`. English (`en`) SHALL be bundled synchronously as the fallback and default test catalog. Non-English catalogs SHALL load lazily from chunks embedded in the Go binary without external CDN requests, and missing keys SHALL fall back to English. In addition, the fork SHALL be able to layer its own translation keys over the upstream catalogs via an overlay directory `web/src/locales/fork/`: the English overlay SHALL be bundled synchronously and deep-merged over `en` at startup, each non-English overlay SHALL load lazily together with its locale bundle and be deep-merged over it, and a key present only in the English overlay SHALL fall back to the English overlay string for every locale.

#### Scenario: Active non-English locale loads lazily from embedded assets
- **WHEN** a user selects German (`de`) or Japanese (`ja`) in the web application served by the standalone Go binary
- **THEN** the browser fetches only that embedded translation chunk, displays localized UI text, and does not request any external CDN or third-party origin

#### Scenario: Missing key falls back to English
- **WHEN** a translation key is absent from a non-English catalog at runtime
- **THEN** the UI renders the English string from `en` rather than an empty string or raw key path

#### Scenario: Fork overlay key overrides the upstream catalog for a locale
- **WHEN** a fork overlay key exists in both `web/src/locales/fork/en.json` and `web/src/locales/fork/de.json`, and a user with UI language German opens a screen using that key
- **THEN** the UI renders the German overlay string, because the overlay is deep-merged over the upstream `de` catalog

#### Scenario: Overlay key missing from a non-English overlay falls back to the English overlay
- **WHEN** a fork key exists only in `web/src/locales/fork/en.json` and a user with UI language Japanese opens a screen using that key
- **THEN** the UI renders the English overlay string rather than an empty string or raw key path

### Requirement: Automated translation parity verification and domain glossary
The repository SHALL include an in-repo domain glossary covering all supported languages for LLM-assisted translation maintenance and an automated check invoked by `make check` that fails if any non-English locale file contains invalid JSON, is missing a non-plural key from `en`, omits a CLDR plural category required by `Intl.PluralRules(locale)`, contains stray/obsolete keys not in `en`, has empty values, or omits/alters any `{{placeholder}}` interpolation variable relative to `en`. The check SHALL apply the same validity rules to the fork overlay files under `web/src/locales/fork/` (valid JSON, no stray keys relative to `fork/en.json`, no empty values, matching `{{placeholder}}` variables, required CLDR plural categories), SHALL allow a non-English overlay file to omit keys (they fall back to the English overlay at runtime), and SHALL NOT require the upstream `web/src/locales/*.json` files to contain fork overlay keys.

#### Scenario: Parity check fails on missing key or mismatched placeholder
- **WHEN** a locale file omits a key defined in `en`, omits a required CLDR plural form (such as `_few` or `_many` for `pl` or `cs`), or changes `{{count}}` to `{{total}}`
- **THEN** `make check` fails with a diagnostic naming the affected locale and key

#### Scenario: Parity check passes when all Tier 1 catalogs match
- **WHEN** `ja`, `zh-CN`, `zh-TW`, and `ko` provide `_other` (without requiring `_one`) for plural bases, `pl` and `cs` provide `_one`/`_few`/`_many`/`_other`, and all 17 non-English catalogs contain valid JSON with matching non-plural keys and interpolation placeholders
- **THEN** the i18n parity check exits with status 0

#### Scenario: Parity check fails on a stray fork overlay key
- **WHEN** `web/src/locales/fork/de.json` contains a key that does not exist in `web/src/locales/fork/en.json`, or alters a `{{placeholder}}` relative to it
- **THEN** `make check` fails with a diagnostic naming the overlay locale and key

#### Scenario: Upstream locale files without fork keys pass the parity check
- **WHEN** `web/src/locales/de.json` matches upstream and therefore contains none of the fork overlay keys
- **THEN** `make i18n-check` exits with status 0, because fork keys are validated against the overlay, not against the upstream catalogs
