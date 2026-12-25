"use client";

import { useTranslations } from "next-intl";
import type { ReactNode } from "react";
import { Columns } from "@/components/charts/columns";
import { control } from "@/components/ui/field";
import { useFormat } from "@/i18n/use-format";
import { cn } from "@/lib/cn";
import type { Day } from "@/lib/types";

export const periods = [7, 30, 90] as const;

/** Headline numbers in one row. They share a surface, because they are read together. */
export function Figures({ children }: { children: ReactNode }) {
  return <dl className="flex flex-wrap gap-x-12 gap-y-6">{children}</dl>;
}

export function Figure({ label, value, note }: { label: string; value: string; note?: string }) {
  return (
    <div className="min-w-32">
      <dt className="text-sm text-muted">{label}</dt>
      <dd>
        <span className="block text-3xl font-semibold">{value}</span>
        {note && <span className="text-sm text-muted">{note}</span>}
      </dd>
    </div>
  );
}

export function PeriodSelect({ value, onChange }: { value: number; onChange: (days: number) => void }) {
  const t = useTranslations("statistics");
  const format = useFormat();
  return (
    <select aria-label={t("period")} value={value} onChange={(e) => onChange(Number(e.target.value))} className={cn(control, "h-11 w-auto justify-self-start")}>
      {periods.map((days) => (
        <option key={days} value={days}>
          {t("last_days", { n: format.number(days) })}
        </option>
      ))}
    </select>
  );
}

export function DailyTickets({ daily }: { daily: Day[] }) {
  const t = useTranslations("statistics");
  const format = useFormat();
  // A day is a date without a clock, so it is formatted in UTC.
  const date = (day: string, options: object) => format.dateTime(new Date(`${day}T00:00:00Z`), { ...options, timeZone: "UTC" });
  return (
    <Columns
      title={t("daily")}
      unit={t("tickets_unit")}
      columns={daily.map(({ day, tickets }) => ({
        key: day,
        value: tickets,
        label: date(day, { weekday: "long", day: "numeric", month: "long" }),
        short: date(day, { day: "numeric", month: "short" }),
      }))}
    />
  );
}

export function useShare() {
  const format = useFormat();
  return (part: number, whole: number) => (whole === 0 ? "–" : format.number(part / whole, { style: "percent", maximumFractionDigits: 0 }));
}
