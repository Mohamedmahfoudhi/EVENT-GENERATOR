export const locales = ["en", "fr", "ar"] as const;
export type Locale = (typeof locales)[number];

export const defaultLocale: Locale = "fr";
export const localeCookie = "locale";
export const localeNames: Record<Locale, string> = { en: "English", fr: "Français", ar: "العربية" };

export const isLocale = (value: unknown): value is Locale => locales.includes(value as Locale);
export const direction = (locale: string) => (locale === "ar" ? "rtl" : "ltr");

/** Picks the first supported language of an Accept-Language header. */
export function matchLocale(header: string | null): Locale {
  const tags = (header ?? "")
    .split(",")
    .map((part) => {
      const [tag, q] = part.trim().split(";q=");
      return { tag: tag.slice(0, 2).toLowerCase(), q: q ? Number(q) : 1 };
    })
    .sort((a, b) => b.q - a.q);
  return tags.map((t) => t.tag).find(isLocale) ?? defaultLocale;
}
