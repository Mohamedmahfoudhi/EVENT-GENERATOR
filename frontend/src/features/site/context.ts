"use client";

import { useLocale } from "next-intl";
import { createContext, useContext } from "react";
import type { Locale } from "@/i18n/config";
import type { SiteData, Text } from "@/lib/types";

export type Site = {
  data: SiteData;
  /** Address of the page in another language. Previews have none. */
  languageHref?: (locale: Locale) => string;
  /** What a booking needs besides the event. Without it, as in previews, nothing can be booked. */
  booking?: { key: string; invite: string };
};

export const SiteContext = createContext<Site | null>(null);

export function useSite() {
  const site = useContext(SiteContext);
  if (!site) throw new Error("useSite must be used inside EventSite");
  const locale = useLocale();
  const { data } = site;
  return {
    ...site,
    /** The translation for the reader, else the main language, else any other. */
    text: (value: Text) => value[locale] || value[data.default_locale] || Object.values(value).find(Boolean) || "",
    content: data.translations[locale] ?? data.translations[data.default_locale]!,
  };
}
