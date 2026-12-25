"use client";

import { useLocale, useTranslations } from "next-intl";
import { useRouter } from "next/navigation";
import { localeNames, locales, type Locale } from "@/i18n/config";
import { setLocale } from "@/i18n/set-locale";

export function LanguageSelect() {
  const t = useTranslations("common");
  const locale = useLocale();
  const router = useRouter();
  return (
    <select
      aria-label={t("language")}
      value={locale}
      onChange={(e) => {
        setLocale(e.target.value as Locale);
        router.refresh();
      }}
      className="h-9 rounded-md border border-transparent bg-transparent px-2 text-sm text-muted hover:border-line hover:text-ink"
    >
      {locales.map((l) => (
        <option key={l} value={l}>
          {localeNames[l]}
        </option>
      ))}
    </select>
  );
}
