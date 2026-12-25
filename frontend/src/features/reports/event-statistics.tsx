"use client";

import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { useLocale, useTranslations } from "next-intl";
import { useState } from "react";
import { Columns } from "@/components/charts/columns";
import { Alert } from "@/components/ui/alert";
import { Skeleton } from "@/components/ui/skeleton";
import { useEvent } from "@/features/events/api";
import type { Locale } from "@/i18n/config";
import { useFormat } from "@/i18n/use-format";
import { ApiError, requestData } from "@/lib/api";
import { cn } from "@/lib/cn";
import { useErrorMessage } from "@/lib/form";
import type { EventStats } from "@/lib/types";
import { NoAnalytics } from "@/features/subscriptions/notices";
import { DailyTickets, Figure, Figures, PeriodSelect, useShare } from "./parts";

/** Adds the hours of a day when nobody came, so that the time axis is honest. Nights stay out. */
export function withQuietHours(arrivals: EventStats["arrivals"]) {
  return arrivals.flatMap((a, i) => {
    const at = Date.parse(`${a.hour}:00Z`);
    const previous = i > 0 ? Date.parse(`${arrivals[i - 1].hour}:00Z`) : at;
    const missing = Math.round((at - previous) / 3600_000) - 1;
    const quiet = missing > 0 && missing < 8 ? missing : 0;
    return [
      ...Array.from({ length: quiet }, (_, n) => ({ hour: new Date(previous + (n + 1) * 3600_000).toISOString().slice(0, 16), arrivals: 0 })),
      a,
    ];
  });
}

export function EventStatistics() {
  const t = useTranslations("statistics");
  const format = useFormat();
  const locale = useLocale() as Locale;
  const message = useErrorMessage();
  const share = useShare();
  const { event } = useEvent();
  const [days, setDays] = useState(30);
  const { data, error, isPlaceholderData } = useQuery({
    queryKey: ["statistics", event.id, days],
    queryFn: ({ signal }) => requestData<EventStats>(`/events/${event.id}/statistics?days=${days}`, { signal }),
    placeholderData: keepPreviousData,
    staleTime: 0,
  });
  if (error instanceof ApiError && error.code === "plan_analytics") return <NoAnalytics />;
  if (error) return <Alert tone="danger">{message(error)}</Alert>;
  if (!data) return <Skeleton className="h-96" />;
  const hour = (local: string, options: object) => format.dateTime(new Date(`${local}:00Z`), { ...options, hourCycle: "h23", timeZone: "UTC" });
  return (
    <div className="grid max-w-4xl grid-cols-[minmax(0,1fr)] gap-12">
      <Figures>
        <Figure
          label={t("tickets")}
          value={format.number(data.tickets)}
          note={data.capacity ? t("of_capacity", { share: share(data.tickets, data.capacity), n: format.number(data.capacity) }) : undefined}
        />
        <Figure label={t("bookings")} value={format.number(data.bookings)} />
        <Figure label={t("cancelled")} value={format.number(data.cancelled_bookings)} />
        <Figure label={t("arrived")} value={format.number(data.checked_in)} note={t("of_tickets", { share: share(data.checked_in, data.tickets) })} />
      </Figures>
      <div className={cn("grid grid-cols-[minmax(0,1fr)] gap-6", isPlaceholderData && "opacity-60")}>
        <PeriodSelect value={days} onChange={setDays} />
        <DailyTickets daily={data.daily} />
      </div>
      {data.types.length > 0 && (
        <section aria-labelledby="by-type">
          <h3 id="by-type" className="font-medium">
            {t("by_type")}
          </h3>
          <ul className="mt-3 border-t border-line">
            {data.types.map((type) => (
              <li key={type.id} className="grid items-center gap-x-8 gap-y-2 border-b border-line py-3 sm:grid-cols-[12rem_1fr_14rem]">
                <span className="break-words">{type.name[locale] ?? type.name[event.default_locale] ?? Object.values(type.name)[0]}</span>
                <div aria-hidden className="h-2 overflow-hidden rounded-full bg-door/15">
                  <div className="h-full bg-door" style={{ width: `${(100 * type.tickets) / type.quantity}%` }} />
                </div>
                <span className="text-sm text-muted sm:text-end">
                  {t("type_line", { n: format.number(type.tickets), total: format.number(type.quantity), arrived: format.number(type.checked_in) })}
                </span>
              </li>
            ))}
          </ul>
        </section>
      )}
      {data.arrivals.length > 0 && (
        <Columns
          title={t("arrivals")}
          unit={t("people_unit")}
          columns={withQuietHours(data.arrivals).map((a) => ({
            key: a.hour,
            value: a.arrivals,
            label: hour(a.hour, { day: "numeric", month: "long", hour: "2-digit", minute: "2-digit" }),
            short: hour(a.hour, { hour: "2-digit", minute: "2-digit" }),
          }))}
        />
      )}
    </div>
  );
}
