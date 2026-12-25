"use client";

import { Monitor, Smartphone } from "lucide-react";
import { useTranslations } from "next-intl";
import { useState, type ReactNode } from "react";
import { Button } from "@/components/ui/button";
import { control } from "@/components/ui/field";
import { localeNames, type Locale } from "@/i18n/config";
import { cn } from "@/lib/cn";
import type { SiteData } from "@/lib/types";
import { SitePreview } from "./preview";

/** Settings on one side, the page on the other. The page follows every change at once. */
export function DesignLayout({ data, locales, controls, actions }: { data: SiteData; locales: Locale[]; controls: ReactNode; actions: ReactNode }) {
  const t = useTranslations("design");
  const [device, setDevice] = useState<"desktop" | "phone">("desktop");
  const [chosen, setLocale] = useState<Locale>(locales[0]);
  const locale = locales.includes(chosen) ? chosen : locales[0];
  return (
    <div data-wide className="grid gap-8 xl:grid-cols-[22rem_minmax(0,1fr)]">
      <div className="xl:max-h-[calc(100dvh-4rem)] xl:overflow-y-auto xl:pe-2">
        {controls}
        <div className="sticky bottom-0 mt-6 flex flex-wrap gap-3 border-t border-line bg-white/95 py-4">{actions}</div>
      </div>
      <section aria-label={t("preview")} className="xl:sticky xl:top-8 xl:self-start">
        <div className="mb-3 flex flex-wrap items-center justify-between gap-3">
          <div className="flex gap-1" role="group" aria-label={t("screen")}>
            {(["desktop", "phone"] as const).map((d) => {
              const Icon = d === "desktop" ? Monitor : Smartphone;
              return (
                <Button key={d} variant={device === d ? "secondary" : "ghost"} size="sm" aria-pressed={device === d} onClick={() => setDevice(d)}>
                  <Icon aria-hidden className="size-4" />
                  {t(d)}
                </Button>
              );
            })}
          </div>
          {locales.length > 1 && (
            <select
              aria-label={t("preview_language")}
              value={locale}
              onChange={(e) => setLocale(e.target.value as Locale)}
              className={cn(control, "h-9 w-auto text-sm")}
            >
              {locales.map((l) => (
                <option key={l} value={l}>
                  {localeNames[l]}
                </option>
              ))}
            </select>
          )}
        </div>
        <SitePreview
          data={data}
          locale={locale}
          width={device === "desktop" ? 1200 : 390}
          className="h-[calc(100dvh-8rem)] overflow-y-auto rounded-md border border-line"
        />
      </section>
    </div>
  );
}
