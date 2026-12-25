import type { Locale } from "@/i18n/config";
import type { SiteData } from "@/lib/types";

/** Languages the event is written in, main language first. */
export const languages = (data: Pick<SiteData, "translations" | "default_locale">) =>
  (Object.keys(data.translations) as Locale[]).sort(
    (a, b) => Number(b === data.default_locale) - Number(a === data.default_locale),
  );

/** The language to show to someone who reads the interface in a given language. */
export const pageLocale = (data: Pick<SiteData, "translations" | "default_locale">, wanted: Locale) =>
  data.translations[wanted] ? wanted : data.default_locale;
