import { localeCookie, type Locale } from "./config";

/** Call router.refresh() afterwards to render the page again in the new language. */
export function setLocale(locale: Locale) {
  document.cookie = `${localeCookie}=${locale}; path=/; max-age=31536000; samesite=lax`;
}
