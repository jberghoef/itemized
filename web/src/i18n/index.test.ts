import { describe, expect, it } from "vitest";
import i18n, { applyLanguage } from "./index";

describe("fork locale overlay", () => {
  it("deep-merges the English overlay over the upstream catalog at init", () => {
    // Key exists only in web/src/locales/fork/en.json.
    expect(i18n.t("settings.oauthClients.title")).toBe("OAuth Clients");
    // Upstream keys under the same parent survive the deep merge.
    expect(i18n.t("settings.account.updateAccount")).toBe("Update Account");
  });

  it("overrides with the locale overlay when the locale has the key", async () => {
    await applyLanguage("de");
    expect(i18n.t("settings.oauthClients.title")).toBe("OAuth-Clients");
    expect(i18n.t("oauthConsent.title")).toBe("MCP-Zugriff autorisieren");
    // Upstream German keys under the same parent survive the deep merge.
    expect(i18n.t("settings.account.updateAccount")).toBe("Konto aktualisieren");
  });

  it("falls back to the English overlay when a locale overlay omits a key", async () => {
    await applyLanguage("de");
    // Simulate fork/de.json omitting a key that fork/en.json defines: remove it
    // from the merged de bundle (restored afterwards).
    const de = i18n.getResourceBundle("de", "translation");
    const saved = de.settings.oauthClients.title;
    delete de.settings.oauthClients.title;
    try {
      expect(i18n.t("settings.oauthClients.title")).toBe("OAuth Clients");
    } finally {
      de.settings.oauthClients.title = saved;
    }
  });
});
