import { createFormatter, useLocale, useTimeZone } from "next-intl";
import { useMemo } from "react";

/** Tunisia writes Arabic with Western digits and its own month names. */
export const intlLocale = (locale: string) => (locale === "ar" ? "ar-TN" : locale);

/** Formats dates and numbers for the current language. Use it instead of useFormatter. */
export function useFormat() {
  const locale = useLocale();
  const timeZone = useTimeZone();
  return useMemo(() => createFormatter({ locale: intlLocale(locale) as typeof locale, timeZone }), [locale, timeZone]);
}
