"use client";

import { useLocale } from "next-intl";
import { createContext, useContext } from "react";
import type { Locale } from "@/i18n/config";
import type { SiteData, Text } from "@/lib/types";

export type Site = {
  data: SiteData;
  /** Changes the language of the page: a link on the website, a callback in the editor. */
  languageHref?: (locale: Locale) => string;
  onLanguage?: (locale: Locale) => void;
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
