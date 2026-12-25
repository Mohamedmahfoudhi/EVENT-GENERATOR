"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { CircleCheck, CircleX, Search, TriangleAlert } from "lucide-react";
import { useLocale, useTranslations } from "next-intl";
import { useState } from "react";
import { toast } from "sonner";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { control } from "@/components/ui/field";
import { useEvent } from "@/features/events/api";
import type { Locale } from "@/i18n/config";
import { useFormat } from "@/i18n/use-format";
import { request, requestData } from "@/lib/api";
import { cn } from "@/lib/cn";
import { useErrorMessage } from "@/lib/form";
import type { Scan, ScannedTicket, ScanResult, Text } from "@/lib/types";
import { useDebounced } from "@/lib/use-debounced";
import { Scanner } from "./scanner";

export function CheckIn() {
  const t = useTranslations("check_in");
  const message = useErrorMessage();
  const client = useQueryClient();
  const { event } = useEvent();
  const refresh = () => client.invalidateQueries({ queryKey: ["check-ins", event.id] });
  const scan = useMutation({
    // Entries are taken one after the other, in the order of the queue at the door.
    scope: { id: `check-in-${event.id}` },
    mutationFn: (body: { code: string } | { ticket_id: string }) =>
      requestData<Scan>(`/events/${event.id}/check-ins`, { method: "POST", body }),
    onSuccess: ({ result }) => {
      navigator.vibrate?.(result === "accepted" ? 80 : [80, 80, 80]);
      return refresh();
    },
  });
  if (event.status === "cancelled") return <Alert tone="danger">{t("event_cancelled")}</Alert>;
  return (
    <div className="grid gap-x-12 gap-y-10 lg:grid-cols-2">
      <section aria-labelledby="scan">
        <h2 id="scan" className="text-xl">
          {t("scan")}
        </h2>
        <Progress />
        <div className="mt-5">
          <Scanner onCode={(code) => scan.mutate({ code })} />
        </div>
        <div aria-live="assertive" className="mt-5">
          {scan.isError ? (
            <Alert tone="danger">{message(scan.error)}</Alert>
          ) : (
            scan.data && <Answer key={scan.submittedAt} scan={scan.data} onUndone={() => (scan.reset(), refresh())} />
          )}
        </div>
      </section>
      <ByName pending={scan.isPending} onEnter={(ticket_id) => scan.mutate({ ticket_id })} />
    </div>
  );
}

function Progress() {
  const t = useTranslations("check_in");
  const format = useFormat();
  const { event } = useEvent();
  const { data } = useQuery({
    queryKey: ["check-ins", event.id, "progress"],
    queryFn: ({ signal }) => requestData<{ expected: number; checked_in: number }>(`/events/${event.id}/check-ins`, { signal }),
    refetchInterval: 15_000, // other devices also let people in
  });
  if (!data) return <p className="mt-1 min-h-6" />;
  return <p className="mt-1 text-muted">{t("progress", { n: format.number(data.checked_in), total: format.number(data.expected) })}</p>;
}

const looks: Record<ScanResult, { className: string; icon: typeof CircleCheck }> = {
  accepted: { className: "bg-success text-white", icon: CircleCheck },
  already: { className: "bg-glaze text-ink", icon: TriangleAlert },
  cancelled: { className: "bg-danger text-white", icon: CircleX },
  wrong_event: { className: "bg-danger text-white", icon: CircleX },
  unknown: { className: "bg-danger text-white", icon: CircleX },
};

/** Large and in plain color, because it is read at arm's length while people wait. */
function Answer({ scan: { result, ticket }, onUndone }: { scan: Scan; onUndone: () => void }) {
  const t = useTranslations("check_in");
  const message = useErrorMessage();
  const { event, can } = useEvent();
  const text = useEventText();
  const time = useEntryTime();
  const undo = useMutation({
    mutationFn: () => request(`/events/${event.id}/check-ins/${ticket!.id}`, { method: "DELETE" }),
    onSuccess: () => {
      toast.success(t("undone"));
      onUndone();
    },
    onError: (error) => toast.error(message(error)),
  });
  const { className, icon: Icon } = looks[result];
  return (
    <div className={cn("flex gap-4 rounded-lg p-5", className)}>
      <Icon aria-hidden className="size-10 shrink-0" />
      <div className="min-w-0 flex-1">
        <p className="text-lg font-medium">{t(result)}</p>
        {ticket && (
          <>
            <p className="text-2xl font-semibold break-words">{ticket.holder_name}</p>
            <p>{text(ticket.type_name)}</p>
            {result === "already" && ticket.checked_in_at && <p>{t("entered_at", { time: time(ticket.checked_in_at) })}</p>}
          </>
        )}
      </div>
      {ticket?.checked_in_at && can("checkin.undo") && (
        <button type="button" disabled={undo.isPending} onClick={() => undo.mutate()} className="self-start underline underline-offset-4">
          {t("undo")}
        </button>
      )}
    </div>
  );
}

function ByName({ pending, onEnter }: { pending: boolean; onEnter: (ticketId: string) => void }) {
  const t = useTranslations("check_in");
  const { event } = useEvent();
  const text = useEventText();
  const time = useEntryTime();
  const [q, setQ] = useState("");
  const settled = useDebounced(q.trim());
  const found = useQuery({
    queryKey: ["check-ins", event.id, "search", settled],
    queryFn: ({ signal }) =>
      requestData<ScannedTicket[]>(`/events/${event.id}/check-ins/search?q=${encodeURIComponent(settled)}`, { signal }),
    enabled: settled.length > 1,
    staleTime: 0,
  });
  return (
    <section aria-labelledby="by-name">
      <h2 id="by-name" className="text-xl">
        {t("by_name")}
      </h2>
      <p className="mt-1 text-muted">{t("by_name_body")}</p>
      <div className="relative mt-5">
        <Search aria-hidden className="absolute start-3 top-3 size-5 text-muted" />
        <input
          type="search"
          aria-label={t("search")}
          placeholder={t("search")}
          value={q}
          onChange={(e) => setQ(e.target.value)}
          className={cn(control, "h-11 ps-10")}
        />
      </div>
      {settled.length > 1 && found.data && (
        <ul className="mt-4 border-t border-line">
          {found.data.length === 0 && <li className="py-4 text-muted">{t("nobody")}</li>}
          {found.data.map((ticket) => (
            <li key={ticket.id} className="flex min-h-16 items-center justify-between gap-4 border-b border-line py-2">
              <div className="min-w-0">
                <p className="font-medium break-words">{ticket.holder_name}</p>
                <p className="text-sm text-muted">
                  {text(ticket.type_name)}, <bdi>{ticket.reference}</bdi>
                </p>
              </div>
              {ticket.checked_in_at ? (
                <span className="text-sm text-success">{t("entered_at", { time: time(ticket.checked_in_at) })}</span>
              ) : (
                <Button size="sm" disabled={pending} aria-label={t("enter_name", { name: ticket.holder_name })} onClick={() => onEnter(ticket.id)}>
                  {t("enter")}
                </Button>
              )}
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}

function useEntryTime() {
  const format = useFormat();
  const { event } = useEvent();
  return (iso: string) => format.dateTime(new Date(iso), { day: "numeric", month: "short", hour: "2-digit", minute: "2-digit", hourCycle: "h23", timeZone: event.time_zone });
}

function useEventText() {
  const locale = useLocale();
  const { event } = useEvent();
  return (value: Text) => value[locale as Locale] ?? value[event.default_locale] ?? Object.values(value)[0] ?? "";
}
