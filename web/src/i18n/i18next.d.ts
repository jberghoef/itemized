import type en from "../locales/en.json";
import type forkEn from "../locales/fork/en.json";

declare module "i18next" {
  interface CustomTypeOptions {
    defaultNS: "translation";
    resources: {
      translation: typeof en & typeof forkEn;
    };
  }
}
