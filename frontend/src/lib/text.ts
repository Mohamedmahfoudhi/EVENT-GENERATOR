import { locales, type Locale } from "@/i18n/config";
import type { Text } from "./types";

/** The translation for a language, or any other one. */
export const pick = (text: Text, locale: string) => text[locale as Locale] ?? locales.map((l) => text[l]).find(Boolean) ?? "";
