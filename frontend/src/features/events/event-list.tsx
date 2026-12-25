"use client";

import { Search } from "lucide-react";
import Link from "next/link";
import { useLocale, useTranslations } from "next-intl";
import { useState } from "react";
import { can } from "@/components/layout/session";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Empty } from "@/components/ui/empty";
import { control } from "@/components/ui/field";
import { Pagination } from "@/components/ui/pagination";
import { PageHeader } from "@/components/ui/section";
import { Skeleton } from "@/components/ui/skeleton";
import { useMembership } from "@/features/organizations/api";
import { cn } from "@/lib/cn";
import { useErrorMessage } from "@/lib/form";
import { eventStatuses, type Event } from "@/lib/types";
import { useDebounced } from "@/lib/use-debounced";
import { useEvents } from "./api";
import { eventTitle, useEventDates } from "./format";
import { StatusBadge } from "./status-badge";

export function EventList() {
  const t = useTranslations();
  const message = useErrorMessage();
  const membership = useMembership();
  const orgId = membership.organization_id;
  const [filter, setFilter] = useState({ page: 1, status: "", q: "" });
  const q = useDebounced(filter.q);
  const events = useEvents(orgId, { ...filter, q });
  const creates = can(membership, "events.create");
  const create = creates && (
    <Button asChild>
      <Link href={`/organizations/${orgId}/events/new`}>{t("events.create")}</Link>
    </Button>
  );
  const unfiltered = !filter.status && !q;
  const none = events.data?.meta.total === 0;

  return (
    <>
      <PageHeader title={t("events.title")} action={!(none && unfiltered) && create} />
      {!(none && unfiltered) && (
        <div className="mb-4 flex flex-wrap gap-3">
          <div className="relative min-w-56 flex-1">
            <Search aria-hidden className="absolute start-3 top-3 size-5 text-muted" />
            <input
              type="search"
              aria-label={t("events.search")}
              placeholder={t("events.search")}
              value={filter.q}
              onChange={(e) => setFilter({ ...filter, page: 1, q: e.target.value })}
              className={cn(control, "h-11 ps-10")}
            />
          </div>
          <select
            aria-label={t("events.status")}
            value={filter.status}
            onChange={(e) => setFilter({ ...filter, page: 1, status: e.target.value })}
            className={cn(control, "h-11 w-auto")}
          >
            <option value="">{t("events.all_statuses")}</option>
            {eventStatuses.map((s) => (
              <option key={s} value={s}>
                {t(`event_status.${s}`)}
              </option>
            ))}
          </select>
        </div>
      )}
      {events.isError ? (
        <Alert tone="danger">{message(events.error)}</Alert>
      ) : !events.data ? (
        <Skeleton className="h-64" />
      ) : none ? (
        unfiltered ? (
          <Empty title={t("events.empty")} body={creates ? t("events.empty_body") : t("events.empty_assigned")}>
            {create}
          </Empty>
        ) : (
          <Empty title={t("events.no_match")} />
        )
      ) : (
        <>
          <ul className="border-t border-line">
            {events.data.data.map((event) => (
              <Row key={event.id} event={event} />
            ))}
          </ul>
          <Pagination meta={events.data.meta} onPage={(page) => setFilter({ ...filter, page })} />
        </>
      )}
    </>
  );
}

function Row({ event }: { event: Event }) {
  const t = useTranslations();
  const { days } = useEventDates(event);
  return (
    <li className="relative flex flex-wrap items-center gap-x-6 gap-y-1 border-b border-line px-1 py-4 hover:bg-wall">
      <div className="min-w-0 flex-1 basis-64">
        <Link
          href={`/organizations/${event.organization_id}/events/${event.id}`}
          className="font-medium after:absolute after:inset-0"
        >
          {eventTitle(event, useLocale())}
        </Link>
        <span className="block text-sm text-muted">
          {days}
          {event.venue_city && `, ${event.venue_city}`}
        </span>
      </div>
      <span className="text-sm text-muted">{t(`categories.${event.category}`)}</span>
      <StatusBadge status={event.status} />
    </li>
  );
}
