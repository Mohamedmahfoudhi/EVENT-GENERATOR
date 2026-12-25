import type messages from "../../messages/en.json";
import type { Locale } from "./config";

// Makes unknown translation keys a type error.
declare module "next-intl" {
  interface AppConfig {
    Locale: Locale;
    Messages: typeof messages;
  }
}
