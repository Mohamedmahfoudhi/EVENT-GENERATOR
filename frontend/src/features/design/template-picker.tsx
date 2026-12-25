"use client";

import { useLocale } from "next-intl";
import { cn } from "@/lib/cn";
import type { Template } from "@/lib/types";
import { SitePreview } from "./preview";
import { useSample } from "./sample";

type Props = { label: string; templates: Template[]; value: string | null; onChange: (id: string) => void; title?: string; start?: string };

/** Each choice is the real page, drawn small. */
export function TemplatePicker({ label, templates, value, onChange, title, start }: Props) {
  const locale = useLocale();
  const sample = useSample();
  return (
    <fieldset>
      <legend className="sr-only">{label}</legend>
      <ul className="grid gap-6 sm:grid-cols-2 xl:grid-cols-3">
        {templates.map((t) => (
          <li key={t.id}>
            <label className="group block cursor-pointer">
              <input
                type="radio"
                name="template"
                value={t.id}
                checked={value === t.id}
                onChange={() => onChange(t.id)}
                className="peer sr-only"
              />
              <span
                aria-hidden
                className={cn(
                  "block overflow-hidden rounded-md ring-1 ring-line group-hover:ring-door peer-focus-visible:outline-2 peer-focus-visible:outline-offset-4 peer-focus-visible:outline-door",
                  value === t.id && "ring-3 ring-door",
                )}
              >
                <SitePreview data={sample(t.config, title, start)} locale={locale} width={1100} className="h-56 overflow-y-hidden" />
              </span>
              <span className="mt-3 block font-medium">{t.name[locale] ?? t.key}</span>
              <span className="block text-sm text-muted">{t.description[locale]}</span>
            </label>
          </li>
        ))}
      </ul>
    </fieldset>
  );
}
