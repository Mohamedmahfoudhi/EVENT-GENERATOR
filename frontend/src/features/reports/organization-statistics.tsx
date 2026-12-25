"use client";

import { keepPreviousData, useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { useLocale, useTranslations } from "next-intl";
import { useState } from "react";
import { Alert } from "@/components/ui/alert";
import { Skeleton } from "@/components/ui/skeleton";
import { useMembership } from "@/features/organizations/api";
import type { Locale } from "@/i18n/config";
import { useFormat } from "@/i18n/use-format";
import { ApiError, requestData } from "@/lib/api";
import { cn } from "@/lib/cn";
import { useErrorMessage } from "@/lib/form";
import type { EventLine, OrganizationStats } from "@/lib/types";
import { NoAnalytics } from "@/features/subscriptions/notices";
import { DailyTickets, Figure, Figures, PeriodSelect, useShare } from "./parts";

export function OrganizationStatistics() {
  const t = useTranslations("statistics");
  const format = useFormat();
  const message = useErrorMessage();
  const share = useShare();
  const { organization_id: id } = useMembership();
  const [days, setDays] = useState(30);
  const { data, error, isPlaceholderData } = useQuery({
    queryKey: ["statistics", id, days],
    queryFn: ({ signal }) => requestData<OrganizationStats>(`/organizations/${id}/statistics?days=${days}`, { signal }),
    placeholderData: keepPreviousData,
  });
  if (error instanceof ApiError && error.code === "plan_analytics") return <NoAnalytics />;
  if (error) return <Alert tone="danger">{message(error)}</Alert>;
  if (!data) return <Skeleton className="mb-12 h-72 max-w-4xl" />;
  if (data.events === 0) return null; // nothing to count yet, the checklist below says what to do
  return (
    <div className="mb-14 grid max-w-4xl grid-cols-[minmax(0,1fr)] gap-12">
      <Figures>
        <Figure label={t("upcoming")} value={format.number(data.upcoming)} />
        <Figure label={t("tickets")} value={format.number(data.tickets)} />
        {data.past_tickets > 0 && <Figure label={t("attendance")} value={share(data.past_checked_in, data.past_tickets)} note={t("attendance_note")} />}
      </Figures>
      {data.tickets > 0 && (
        <div className={cn("grid grid-cols-[minmax(0,1fr)] gap-6", isPlaceholderData && "opacity-60")}>
          <PeriodSelect value={days} onChange={setDays} />
          <DailyTickets daily={data.daily} />
        </div>
      )}
      <Events title={t("next_events")} list={data.next} />
      <Events title={t("past_events")} list={data.past} past />
    </div>
  );
}

function Events({ title, list, past }: { title: string; list: EventLine[]; past?: boolean }) {
  const t = useTranslations("statistics");
  const format = useFormat();
  const locale = useLocale() as Locale;
  const { organization_id: id } = useMembership();
  if (list.length === 0) return null;
  return (
    <section>
      <h2 className="text-xl">{title}</h2>
      <ul className="mt-3 border-t border-line">
        {list.map((e) => (
          <li key={e.id} className="relative flex flex-wrap items-baseline justify-between gap-x-6 gap-y-1 border-b border-line px-1 py-3 hover:bg-wall">
            <Link href={`/organizations/${id}/events/${e.id}`} className="min-w-0 flex-1 basis-60 font-medium break-words after:absolute after:inset-0">
              {e.title[locale] ?? e.title[e.default_locale]}
            </Link>
            <span className="text-sm text-muted">{format.dateTime(new Date(e.starts_at), { dateStyle: "medium", timeZone: e.time_zone })}</span>
            <span className="text-sm sm:w-44 sm:text-end">
              {past
                ? t("came", { n: format.number(e.checked_in), total: format.number(e.tickets) })
                : t("registered", { count: e.tickets, n: format.number(e.tickets) })}
            </span>
          </li>
        ))}
      </ul>
    </section>
  );
}
