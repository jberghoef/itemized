import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const LOCALES_DIR = path.resolve(__dirname, "../../src/locales");
const FORK_DIR = path.join(LOCALES_DIR, "fork");
const SOURCE_LOCALE = "en";
const TARGET_LOCALES = [
  "de",
  "fr",
  "es",
  "nl",
  "it",
  "pt-BR",
  "pl",
  "sv",
  "nb",
  "da",
  "fi",
  "cs",
  "ja",
  "zh-CN",
  "zh-TW",
  "ko",
  "tr",
] as const;
const PLURAL_SUFFIXES = ["_zero", "_one", "_two", "_few", "_many", "_other"] as const;

type FlatMap = Map<string, string>;

function flatten(obj: unknown, prefix = "", out: FlatMap = new Map()): FlatMap {
  if (obj === null || typeof obj !== "object" || Array.isArray(obj)) {
    throw new Error(`Expected JSON object at "${prefix || "<root>"}"`);
  }
  for (const [k, v] of Object.entries(obj as Record<string, unknown>)) {
    const key = prefix ? `${prefix}.${k}` : k;
    if (v !== null && typeof v === "object" && !Array.isArray(v)) {
      flatten(v, key, out);
    } else if (typeof v === "string") {
      out.set(key, v);
    } else {
      throw new Error(`Expected string or object at "${key}", got ${typeof v}`);
    }
  }
  return out;
}

function splitPluralKey(key: string): { base: string; category: string } | null {
  for (const suffix of PLURAL_SUFFIXES) {
    if (key.endsWith(suffix)) {
      return { base: key.slice(0, -suffix.length), category: suffix.slice(1) };
    }
  }
  return null;
}

function extractPlaceholders(str: string): string[] {
  const matches = str.match(/\{\{\s*[^}]+\s*\}\}/g) ?? [];
  return Array.from(new Set(matches.map((m) => m.replace(/\s+/g, "")))).sort();
}

function loadLocale(locale: string, dir: string = LOCALES_DIR): FlatMap {
  const filePath = path.join(dir, `${locale}.json`);
  if (!fs.existsSync(filePath)) {
    throw new Error(`Missing locale file: ${filePath}`);
  }
  const raw = fs.readFileSync(filePath, "utf8");
  const parsed: unknown = JSON.parse(raw);
  return flatten(parsed);
}

function parseTargetLocales(argv: string[]): string[] {
  const idx = argv.indexOf("--locale");
  if (idx === -1) {
    return [...TARGET_LOCALES];
  }
  const raw = argv[idx + 1] ?? "";
  const requested = raw
    .split(",")
    .map((s) => s.trim())
    .filter(Boolean);
  if (requested.length === 0) {
    console.error("[i18n:check] --locale requires a comma-separated list of locale codes.");
    process.exit(1);
  }
  const validSet = new Set<string>(TARGET_LOCALES);
  for (const code of requested) {
    if (!validSet.has(code)) {
      console.error(`[i18n:check] Unknown target locale "${code}".`);
      process.exit(1);
    }
  }
  return requested;
}

// Check one target catalog against its source catalog. Upstream locales pass
// allowOmittedKeys=false: every source key must be present. Fork overlays pass
// true: keys the overlay omits entirely are allowed (runtime falls back to the
// source), but a plural base the overlay does start must be complete for the
// locale's CLDR categories.
function checkCatalog(
  source: FlatMap,
  target: FlatMap,
  label: string,
  locale: string,
  errors: string[],
  allowOmittedKeys: boolean
): void {
  const nonPluralKeys = new Set<string>();
  const pluralBases = new Map<string, string>(); // base -> representative source key (prefer _other)
  for (const key of source.keys()) {
    const plural = splitPluralKey(key);
    if (plural === null) {
      nonPluralKeys.add(key);
      continue;
    }
    if (!pluralBases.has(plural.base) || plural.category === "other") {
      pluralBases.set(plural.base, key);
    }
  }

  const requiredPluralCats = new Set<string>(new Intl.PluralRules(locale).resolvedOptions().pluralCategories);
  const targetPluralBases = new Set<string>();
  for (const key of target.keys()) {
    const plural = splitPluralKey(key);
    if (plural !== null) {
      targetPluralBases.add(plural.base);
    }
  }

  // 1. Missing keys.
  if (!allowOmittedKeys) {
    for (const key of nonPluralKeys) {
      if (!target.has(key)) {
        errors.push(`${label}: missing key "${key}"`);
      }
    }
  }
  for (const base of pluralBases.keys()) {
    if (allowOmittedKeys && !targetPluralBases.has(base)) continue; // omitted entirely: falls back
    for (const cat of requiredPluralCats) {
      const key = `${base}_${cat}`;
      if (!target.has(key)) {
        errors.push(`${label}: missing CLDR plural key "${key}"`);
      }
    }
  }

  // 2. Extra/obsolete keys and plural categories this locale does not use.
  for (const key of target.keys()) {
    if (nonPluralKeys.has(key)) continue;
    const plural = splitPluralKey(key);
    if (plural === null || !pluralBases.has(plural.base)) {
      errors.push(`${label}: extra/obsolete key "${key}"`);
    } else if (!requiredPluralCats.has(plural.category)) {
      errors.push(`${label}: unexpected plural category "${key}" for locale ${locale}`);
    }
  }

  // 3. Empty values & {{placeholder}} parity.
  for (const [key, targetVal] of target.entries()) {
    let refKey: string | undefined;
    if (source.has(key)) {
      refKey = key;
    } else {
      const plural = splitPluralKey(key);
      if (plural !== null) {
        refKey = pluralBases.get(plural.base);
      }
    }
    if (!refKey) continue;
    const sourceVal = source.get(refKey)!;

    if (sourceVal.trim() !== "" && targetVal.trim() === "") {
      errors.push(`${label}: empty translation for key "${key}"`);
      continue;
    }

    const expected = extractPlaceholders(sourceVal);
    const actual = extractPlaceholders(targetVal);
    if (expected.join(",") !== actual.join(",")) {
      errors.push(
        `${label}: placeholder mismatch for "${key}" (expected [${expected.join(", ")}], got [${actual.join(", ")}])`
      );
    }
  }
}

// Fork overlay pass: catalogs under locales/fork/ are validated against
// fork/en.json with allowOmittedKeys (see checkCatalog). Upstream locale files
// are never required to contain fork keys. Returns the fork/en.json key count.
function checkForkOverlays(localesToCheck: string[], errors: string[]): number {
  let forkSource: FlatMap;
  try {
    forkSource = loadLocale(SOURCE_LOCALE, FORK_DIR);
  } catch (err) {
    console.error(
      `[i18n:check] Failed to load fork/${SOURCE_LOCALE}.json: ${err instanceof Error ? err.message : String(err)}`
    );
    process.exit(1);
  }

  for (const locale of localesToCheck) {
    if (!fs.existsSync(path.join(FORK_DIR, `${locale}.json`))) continue;
    let target: FlatMap;
    try {
      target = loadLocale(locale, FORK_DIR);
    } catch (err) {
      errors.push(`fork/${locale}.json: invalid JSON or structure (${err instanceof Error ? err.message : String(err)})`);
      continue;
    }
    checkCatalog(forkSource, target, `fork/${locale}.json`, locale, errors, true);
  }

  return forkSource.size;
}

function main(): void {
  const localesToCheck = parseTargetLocales(process.argv.slice(2));
  const errors: string[] = [];
  let source: FlatMap;

  try {
    source = loadLocale(SOURCE_LOCALE);
  } catch (err) {
    console.error(`[i18n:check] Failed to load ${SOURCE_LOCALE}.json: ${err instanceof Error ? err.message : String(err)}`);
    process.exit(1);
  }

  for (const locale of localesToCheck) {
    let target: FlatMap;
    try {
      target = loadLocale(locale);
    } catch (err) {
      errors.push(`${locale}.json: invalid JSON or structure (${err instanceof Error ? err.message : String(err)})`);
      continue;
    }
    checkCatalog(source, target, `${locale}.json`, locale, errors, false);
  }

  const forkKeyCount = checkForkOverlays(localesToCheck, errors);

  if (errors.length > 0) {
    console.error(`[i18n:check] Found ${errors.length} issue(s):`);
    for (const e of errors) {
      console.error(`  - ${e}`);
    }
    process.exit(1);
  }

  console.log(
    `[i18n:check] OK — ${source.size} source keys verified across ${localesToCheck.join(", ")}; fork overlay: ${forkKeyCount} keys.`
  );
}

main();
