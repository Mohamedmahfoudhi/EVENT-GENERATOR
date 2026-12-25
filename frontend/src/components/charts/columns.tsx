"use client";

import { useTranslations } from "next-intl";
import { useId, useState, type KeyboardEvent } from "react";
import { useFormat } from "@/i18n/use-format";
import { cn } from "@/lib/cn";

export type Column = { key: string; label: string; short: string; value: number };

/** A round number just above the largest value, that divides into four whole steps when it can. */
export function niceMax(value: number) {
  if (value <= 4) return Math.max(value, 1);
  const unit = 10 ** Math.floor(Math.log10(value));
  return [1, 2, 4, 6, 8, 10].map((n) => n * unit).find((n) => n >= value)!;
}

/** Counts over time, one column each. The same numbers are in the table below. */
export function Columns({ title, unit, columns }: { title: string; unit: string; columns: Column[] }) {
  const t = useTranslations("charts");
  const format = useFormat();
  const id = useId();
  const [active, setActive] = useState<number | null>(null);
  const top = niceMax(Math.max(...columns.map((c) => c.value), 0));
  const ticks = top % 4 === 0 ? [top, top / 2, 0] : top % 2 === 0 ? [top, top / 2, 0] : [top, 0];
  const every = Math.ceil(columns.length / 6);
  const shown = active === null ? null : columns[active];

  // One tab stop for the chart, then the arrows, following the direction of the text.
  const onKeyDown = (e: KeyboardEvent<HTMLDivElement>) => {
    const rtl = getComputedStyle(e.currentTarget).direction === "rtl";
    const step = { ArrowRight: rtl ? -1 : 1, ArrowLeft: rtl ? 1 : -1 }[e.key];
    if (e.key === "Escape") return setActive(null);
    if (!step) return;
    e.preventDefault();
    setActive(Math.min(columns.length - 1, Math.max(0, (active ?? (step > 0 ? -1 : columns.length)) + step)));
  };

  return (
    <section aria-labelledby={id} className="@container">
      <h3 id={id} className="font-medium">
        {title}
      </h3>
      <div className="mt-4 flex gap-3">
        <div aria-hidden className="flex h-44 flex-col justify-between text-end text-sm leading-none text-muted tabular-nums">
          {ticks.map((n) => (
            <span key={n} className="-my-1.5">
              {format.number(n)}
            </span>
          ))}
        </div>
        <div className="min-w-0 flex-1">
          <div
            role="group"
            tabIndex={0}
            aria-label={t("explore", { title })}
            onKeyDown={onKeyDown}
            onBlur={() => setActive(null)}
            onPointerLeave={() => setActive(null)}
            className="relative h-44"
          >
            <div aria-hidden className="absolute inset-0 flex flex-col justify-between">
              {ticks.map((n) => (
                <div key={n} className="h-px bg-line" />
              ))}
            </div>
            <div aria-hidden className="absolute inset-0 flex">
              {columns.map((c, i) => (
                <div
                  key={c.key}
                  data-column={c.key}
                  onPointerEnter={() => setActive(i)}
                  onPointerDown={() => setActive(i)}
                  className={cn("flex min-w-0 flex-1 items-end justify-center px-px", active === i && "bg-wall")}
                >
                  <div
                    className={cn("w-full max-w-6 rounded-t-[4px]", active === i ? "bg-door-deep" : "bg-door")}
                    style={{ height: `${(100 * c.value) / top}%` }}
                  />
                </div>
              ))}
            </div>
            <div role="status" className="pointer-events-none absolute inset-x-0 -top-2">
              {shown && (
                <p
                  className="absolute w-max -translate-y-full rounded-md border border-line bg-white px-3 py-1.5 text-sm shadow-lg shadow-ink/10"
                  style={(active! + 0.5) / columns.length < 0.5 ? { insetInlineStart: `${(100 * active!) / columns.length}%` } : { insetInlineEnd: `${100 - (100 * (active! + 1)) / columns.length}%` }}
                >
                  <strong className="font-semibold">
                    {format.number(shown.value)} {unit}
                  </strong>
                  <span className="block text-muted">{shown.label}</span>
                </p>
              )}
            </div>
          </div>
          <div aria-hidden className="mt-2 flex text-sm text-muted">
            {columns.map((c, i) => (
              <span key={c.key} className={cn("min-w-0 flex-1 justify-center whitespace-nowrap", columns.length > 12 && i % (2 * every) ? "invisible flex @lg:visible" : "flex")}>
                {i % every === 0 && c.short}
              </span>
            ))}
          </div>
        </div>
      </div>
      <details className="mt-3 text-sm">
        <summary className="w-fit cursor-pointer text-door">{t("table")}</summary>
        <div className="mt-2 max-h-72 max-w-md overflow-y-auto">
          <table className="w-full">
            <caption className="sr-only">{title}</caption>
            <tbody>
              {columns.map((c) => (
                <tr key={c.key} className="border-b border-line">
                  <th scope="row" className="py-1.5 text-start font-normal">
                    {c.label}
                  </th>
                  <td className="py-1.5 text-end tabular-nums">{format.number(c.value)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </details>
    </section>
  );
}
