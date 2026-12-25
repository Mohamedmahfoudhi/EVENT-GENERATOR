import { createFormatter, useLocale, useTimeZone } from "next-intl";
import { useMemo } from "react";

/** Tunisia writes Arabic with Western digits and its own month names. */
export const intlLocale = (locale: string) => (locale === "ar" ? "ar-TN" : locale);

/**
 * Node.js and browsers do not write the same kinds of spaces in dates and numbers. React compares the
 * text of the server with its own, and draws the whole page again when they differ.
 */
export const sameSpaces = (text: string) => text.replace(/\u2009/g, " ").replace(/\u202f/g, "\u00a0");

/** Formats dates and numbers for the current language. Use it instead of useFormatter. */
export function useFormat() {
  const locale = useLocale();
  const timeZone = useTimeZone();
  return useMemo(() => {
    const format = createFormatter({ locale: intlLocale(locale) as typeof locale, timeZone });
    return {
      ...format,
      dateTime: ((...args: Parameters<typeof format.dateTime>) => sameSpaces(format.dateTime(...args))) as typeof format.dateTime,
      dateTimeRange: ((...args: Parameters<typeof format.dateTimeRange>) => sameSpaces(format.dateTimeRange(...args))) as typeof format.dateTimeRange,
      number: ((...args: Parameters<typeof format.number>) => sameSpaces(format.number(...args))) as typeof format.number,
    };
  }, [locale, timeZone]);
}
