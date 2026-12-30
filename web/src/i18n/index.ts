import i18n from "i18next";
import { initReactI18next } from "react-i18next";
import en from "../locales/en.json";
import forkEn from "../locales/fork/en.json";
import type { SupportedLanguage } from "./languages";

const localeLoaders: Record<Exclude<SupportedLanguage, "en">, () => Promise<{ default: Record<string, unknown> }>> = {
  de: () => import("../locales/de.json"),
  fr: () => import("../locales/fr.json"),
  es: () => import("../locales/es.json"),
  nl: () => import("../locales/nl.json"),
  it: () => import("../locales/it.json"),
  "pt-BR": () => import("../locales/pt-BR.json"),
  pl: () => import("../locales/pl.json"),
  sv: () => import("../locales/sv.json"),
  nb: () => import("../locales/nb.json"),
  da: () => import("../locales/da.json"),
  fi: () => import("../locales/fi.json"),
  cs: () => import("../locales/cs.json"),
  ja: () => import("../locales/ja.json"),
  "zh-CN": () => import("../locales/zh-CN.json"),
  "zh-TW": () => import("../locales/zh-TW.json"),
  ko: () => import("../locales/ko.json"),
  tr: () => import("../locales/tr.json"),
};

const loadedLocales = new Set<SupportedLanguage>(["en"]);

// Fork overlay catalogs (web/src/locales/fork/), lazy-loaded per locale.
const forkOverlayLoaders = import.meta.glob<{ default: Record<string, unknown> }>("../locales/fork/*.json");

void i18n.use(initReactI18next).init({
  resources: {
    en: { translation: en },
  },
  lng: "en",
  fallbackLng: "en",
  interpolation: {
    escapeValue: false,
  },
  react: {
    useSuspense: false,
  },
  returnNull: false,
});

// Deep-merge the English fork overlay over the upstream catalog (design D5).
i18n.addResourceBundle("en", "translation", forkEn, true, true);

export async function loadLanguageBundle(lang: SupportedLanguage): Promise<void> {
  if (loadedLocales.has(lang) || lang === "en") return;
  const loader = localeLoaders[lang];
  if (!loader) return;
  const mod = await loader();
  i18n.addResourceBundle(lang, "translation", mod.default, true, true);
  const forkLoader = forkOverlayLoaders[`../locales/fork/${lang}.json`];
  if (forkLoader) {
    const forkMod = await forkLoader();
    i18n.addResourceBundle(lang, "translation", forkMod.default, true, true);
  }
  loadedLocales.add(lang);
}

let applySeq = 0;

export async function applyLanguage(lang: SupportedLanguage): Promise<void> {
  const seq = ++applySeq;
  if (typeof document !== "undefined") {
    document.documentElement.lang = lang;
  }
  await loadLanguageBundle(lang);
  if (seq !== applySeq) return;
  if (i18n.language !== lang) {
    await i18n.changeLanguage(lang);
  }
}

export { i18n };
export default i18n;
