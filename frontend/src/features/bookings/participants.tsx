"use client";

import { Download, MoreHorizontal, Search } from "lucide-react";
import { useLocale, useTranslations } from "next-intl";
import { useState } from "react";
import { toast } from "sonner";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import { Empty } from "@/components/ui/empty";
import { control } from "@/components/ui/field";
import { Menu, MenuContent, MenuItem, MenuTrigger } from "@/components/ui/menu";
import { Pagination } from "@/components/ui/pagination";
import { Skeleton } from "@/components/ui/skeleton";
import { useEvent } from "@/features/events/api";
import type { Locale } from "@/i18n/config";
import { useFormat } from "@/i18n/use-format";
import { request } from "@/lib/api";
import { cn } from "@/lib/cn";
import { useErrorMessage } from "@/lib/form";
import type { Booking, Text } from "@/lib/types";
import { useDebounced } from "@/lib/use-debounced";
import { useBookings, useChangeBookings, useTicketTypes } from "./api";

export function Participants() {
  const t = useTranslations("participants");
  const message = useErrorMessage();
  const text = useEventText();
  const { event } = useEvent();
  const [filter, setFilter] = useState({ page: 1, q: "", status: "", ticket_type: "", attendance: "" });
  const q = useDebounced(filter.q);
  const bookings = useBookings(event.id, { ...filter, q });
  const types = useTicketTypes(event.id);
  const unfiltered = !q && !filter.status && !filter.ticket_type && !filter.attendance;
  const locale = useLocale();
  const exported = new URLSearchParams({ q, status: filter.status, ticket_type: filter.ticket_type, attendance: filter.attendance, locale });
  const none = bookings.data?.meta.total === 0;
  if (bookings.isError) return <Alert tone="danger">{message(bookings.error)}</Alert>;
  if (!bookings.data) return <Skeleton className="h-64" />;
  if (none && unfiltered) return <Empty title={t("empty")} body={event.status === "draft" ? t("empty_draft") : t("empty_body")} />;
  return (
    <>
      <div className="mb-4 flex flex-wrap gap-3">
        <div className="relative basis-full">
          <Search aria-hidden className="absolute start-3 top-3 size-5 text-muted" />
          <input
            type="search"
            aria-label={t("search")}
            placeholder={t("search")}
            value={filter.q}
            onChange={(e) => setFilter({ ...filter, page: 1, q: e.target.value })}
            className={cn(control, "h-11 ps-10")}
          />
        </div>
        <select
          aria-label={t("status")}
          value={filter.status}
          onChange={(e) => setFilter({ ...filter, page: 1, status: e.target.value })}
          className={cn(control, "h-11 w-auto")}
        >
          <option value="">{t("all_statuses")}</option>
          <option value="confirmed">{t("confirmed")}</option>
          <option value="cancelled">{t("cancelled")}</option>
        </select>
        <select
          aria-label={t("attendance")}
          value={filter.attendance}
          onChange={(e) => setFilter({ ...filter, page: 1, attendance: e.target.value })}
          className={cn(control, "h-11 w-auto")}
        >
          <option value="">{t("everyone")}</option>
          <option value="in">{t("arrived")}</option>
          <option value="out">{t("expected")}</option>
        </select>
        {(types.data?.length ?? 0) > 1 && (
          <select
            aria-label={t("ticket")}
            value={filter.ticket_type}
            onChange={(e) => setFilter({ ...filter, page: 1, ticket_type: e.target.value })}
            className={cn(control, "h-11 w-auto max-w-60")}
          >
            <option value="">{t("all_tickets")}</option>
            {types.data!.map((k) => (
              <option key={k.id} value={k.id}>
                {text(k.name)}
              </option>
            ))}
          </select>
        )}
        <Button asChild variant="secondary" className="sm:ms-auto">
          <a href={`/api/v1/events/${event.id}/bookings/export?${exported}`} download>
            <Download aria-hidden className="size-4" />
            {t("export")}
          </a>
        </Button>
      </div>
      {none ? (
        <Empty title={t("no_match")} />
      ) : (
        <>
          <ul className="border-t border-line">
            {bookings.data.data.map((b) => (
              <Row key={b.id} booking={b} />
            ))}
          </ul>
          <Pagination meta={bookings.data.meta} onPage={(page) => setFilter({ ...filter, page })} />
        </>
      )}
    </>
  );
}

function useEventText() {
  const locale = useLocale();
  const { event } = useEvent();
  return (value: Text) => value[locale as Locale] ?? value[event.default_locale] ?? Object.values(value)[0] ?? "";
}

function Row({ booking }: { booking: Booking }) {
  const t = useTranslations("participants");
  const format = useFormat();
  const text = useEventText();
  const message = useErrorMessage();
  const { event, can, over } = useEvent();
  const [confirming, setConfirming] = useState(false);
  const act = useChangeBookings(event.id, (action: "cancel" | "resend") =>
    request(`/events/${event.id}/bookings/${booking.id}/${action}`, { method: "POST" }),
  );
  const run = (action: "cancel" | "resend") =>
    act.mutate(action, {
      onSuccess: () => toast.success(t(action === "cancel" ? "cancel_done" : "resend_done")),
      onError: (error) => toast.error(message(error)),
      onSettled: () => setConfirming(false),
    });
  const active = booking.status === "confirmed";
  return (
    <li className="grid gap-x-8 gap-y-3 border-b border-line px-1 py-4 lg:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_auto]">
      <div className="min-w-0">
        <h2 className={cn("font-medium break-words", !active && "text-muted line-through")}>{booking.full_name}</h2>
        <p className="text-sm break-all">
          <a href={`mailto:${booking.email}`} dir="ltr" className="text-door hover:underline">
            {booking.email}
          </a>
          {booking.phone && (
            <a href={`tel:${booking.phone.replace(/[^+\d]/g, "")}`} dir="ltr" className="ms-4 text-door hover:underline">
              {booking.phone}
            </a>
          )}
        </p>
        <p className="mt-1 text-sm text-muted">
          <bdi>{booking.reference}</bdi>, {format.dateTime(new Date(booking.created_at), { dateStyle: "medium", timeStyle: "short", timeZone: event.time_zone })}
        </p>
      </div>
      <ul className="grid content-start gap-1 text-sm">
        {booking.tickets.map((ticket) => (
          <li key={ticket.id}>
            {ticket.holder_name} <span className="text-muted">({text(ticket.type_name)})</span>
            {ticket.checked_in_at && (
              <span className="block text-success">
                {t("arrived_at", { date: format.dateTime(new Date(ticket.checked_in_at), { dateStyle: "medium", timeStyle: "short", timeZone: event.time_zone }) })}
              </span>
            )}
          </li>
        ))}
      </ul>
      <div className="flex items-start justify-between gap-3 lg:justify-end">
        <span className={cn("py-2 text-sm font-medium", active ? "text-success" : "text-danger")}>
          {active ? t("confirmed") : t(booking.cancelled_by === "participant" ? "cancelled_by_participant" : "cancelled")}
        </span>
        {active && !over && can("bookings.manage") && (
          <Menu>
            <MenuTrigger asChild>
              <Button variant="ghost" size="sm" aria-label={t("actions", { name: booking.full_name })}>
                <MoreHorizontal aria-hidden className="size-5" />
              </Button>
            </MenuTrigger>
            <MenuContent align="end">
              <MenuItem onSelect={() => run("resend")}>{t("resend")}</MenuItem>
              <MenuItem className="text-danger" onSelect={() => setConfirming(true)}>
                {t("cancel")}
              </MenuItem>
            </MenuContent>
          </Menu>
        )}
      </div>
      <ConfirmDialog
        open={confirming}
        onOpenChange={setConfirming}
        title={t("cancel_title", { name: booking.full_name })}
        description={t("cancel_body")}
        action={t("cancel")}
        dismiss={t("keep")}
        pending={act.isPending}
        onConfirm={() => run("cancel")}
      />
    </li>
  );
}
