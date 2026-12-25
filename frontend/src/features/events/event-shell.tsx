"use client";

import { MoreHorizontal } from "lucide-react";
import Link from "next/link";
import { notFound, useParams, usePathname, useRouter } from "next/navigation";
import { useLocale, useTranslations } from "next-intl";
import { useState, type ReactNode } from "react";
import { toast } from "sonner";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import { Menu, MenuContent, MenuItem, MenuTrigger } from "@/components/ui/menu";
import { Skeleton } from "@/components/ui/skeleton";
import { ApiError, request, requestData } from "@/lib/api";
import { cn } from "@/lib/cn";
import { useErrorMessage } from "@/lib/form";
import type { Event, EventStatus } from "@/lib/types";
import { EventContext, useChangeEvent, useEvent, useEventQuery } from "./api";
import { eventTitle, useEventDates } from "./format";
import { StatusBadge } from "./status-badge";

export function EventShell({ children }: { children: ReactNode }) {
  const { eventId } = useParams<{ eventId: string }>();
  const message = useErrorMessage();
  const { data, error } = useEventQuery(eventId);
  if (error instanceof ApiError && error.status === 404) notFound();
  if (error) return <Alert tone="danger">{message(error)}</Alert>;
  if (!data) return <Skeleton className="h-96" />;
  return (
    <EventContext value={data}>
      <Header event={data} />
      <EventTabs />
      {children}
    </EventContext>
  );
}

function Header({ event }: { event: Event }) {
  const t = useTranslations("events");
  const { days } = useEventDates(event);
  return (
    <header className="flex flex-wrap items-start justify-between gap-4 pb-6">
      <div className="min-w-0">
        <Link href={`/organizations/${event.organization_id}/events`} className="text-sm text-door hover:underline">
          {t("title")}
        </Link>
        <h1 className="mt-1 text-3xl break-words">{eventTitle(event, useLocale())}</h1>
        <p className="mt-2 flex flex-wrap items-center gap-3 text-muted">
          <StatusBadge status={event.status} />
          {days}
        </p>
      </div>
      <Actions />
    </header>
  );
}

/** On a phone the tabs scroll, and the open one must be visible. */
const reveal = (tab: HTMLElement | null) => {
  const list = tab?.parentElement;
  if (tab && list) list.scrollLeft = tab.offsetLeft - (list.clientWidth - tab.offsetWidth) / 2;
};

function EventTabs() {
  const t = useTranslations("event_tabs");
  const pathname = usePathname();
  const { event, base, can } = useEvent();
  const tabs = [
    { key: "home", href: base, show: true },
    { key: "details", href: `${base}/details`, show: true },
    { key: "program", href: `${base}/program`, show: true },
    { key: "tickets", href: `${base}/tickets`, show: true },
    { key: "participants", href: `${base}/participants`, show: can("bookings.view") },
    { key: "check_in", href: `${base}/check-in`, show: can("checkin.scan") && event.status !== "draft" },
    { key: "statistics", href: `${base}/statistics`, show: can("reports.view") && event.status !== "draft" },
    { key: "website", href: `${base}/website`, show: can("events.update") },
    { key: "team", href: `${base}/team`, show: can("events.assign") },
  ] as const;
  return (
    <nav aria-label={t("label")} className="relative mb-8 flex gap-1 overflow-x-auto border-b border-line">
      {tabs
        .filter((tab) => tab.show)
        .map(({ key, href }) => (
          <Link
            key={key}
            href={href}
            ref={pathname === href ? reveal : undefined}
            aria-current={pathname === href ? "page" : undefined}
            className={cn(
              "flex h-11 items-center border-b-2 px-3 whitespace-nowrap",
              pathname === href ? "border-door font-medium text-ink" : "border-transparent text-muted hover:text-ink",
            )}
          >
            {t(key)}
          </Link>
        ))}
    </nav>
  );
}

type Move = { to: EventStatus; label: "publish" | "close" | "reopen" | "complete" | "cancel" };

const moves: Record<EventStatus, Move[]> = {
  draft: [],
  published: [
    { to: "closed", label: "close" },
    { to: "completed", label: "complete" },
    { to: "cancelled", label: "cancel" },
  ],
  closed: [
    { to: "published", label: "reopen" },
    { to: "completed", label: "complete" },
    { to: "cancelled", label: "cancel" },
  ],
  completed: [],
  cancelled: [],
};

export function useSetStatus() {
  const { event } = useEvent();
  const t = useTranslations("event_status");
  const message = useErrorMessage();
  const change = useChangeEvent(event, (status: EventStatus) =>
    requestData<Event>(`/events/${event.id}/status`, { method: "PATCH", body: { status } }),
  );
  return {
    pending: change.isPending,
    set: (status: EventStatus, done?: () => void) =>
      change.mutate(status, {
        onSuccess: () => toast.success(t("changed", { status: t(status) })),
        onError: (error) => toast.error(message(error)),
        onSettled: done,
      }),
  };
}

function Actions() {
  const t = useTranslations("event_actions");
  const router = useRouter();
  const message = useErrorMessage();
  const { event, can } = useEvent();
  const { set, pending } = useSetStatus();
  const [confirming, setConfirming] = useState<Move | "delete" | null>(null);
  const [deleting, setDeleting] = useState(false);
  const available = can("events.publish") ? moves[event.status] : [];
  const deletable = event.status === "draft" && can("events.delete");
  const close = () => setConfirming(null);

  async function remove() {
    setDeleting(true);
    try {
      await request(`/events/${event.id}`, { method: "DELETE" });
      toast.success(t("deleted"));
      router.replace(`/organizations/${event.organization_id}/events`);
    } catch (error) {
      toast.error(message(error));
      setDeleting(false);
      close();
    }
  }

  const kind = confirming === "delete" ? "delete" : confirming?.label;
  return (
    <div className="flex gap-2">
      <Button asChild variant="secondary">
        <Link href={`/preview/${event.id}`} target="_blank">
          {t("preview")}
        </Link>
      </Button>
      {event.status === "draft" && can("events.publish") && (
        <Button disabled={event.missing.length > 0} pending={pending} onClick={() => set("published")}>
          {t("publish")}
        </Button>
      )}
      {(available.length > 0 || deletable) && (
        <Menu>
          <MenuTrigger asChild>
            <Button variant="secondary" className="px-3" aria-label={t("more")}>
              <MoreHorizontal aria-hidden className="size-5" />
            </Button>
          </MenuTrigger>
          <MenuContent align="end">
            {available.map((move) => (
              <MenuItem
                key={move.to}
                className={move.to === "cancelled" ? "text-danger" : undefined}
                onSelect={() => (move.to === "published" ? set("published") : setConfirming(move))}
              >
                {t(move.label)}
              </MenuItem>
            ))}
            {deletable && (
              <MenuItem className="text-danger" onSelect={() => setConfirming("delete")}>
                {t("delete")}
              </MenuItem>
            )}
          </MenuContent>
        </Menu>
      )}
      <ConfirmDialog
        open={!!confirming}
        onOpenChange={(open) => !open && close()}
        title={kind ? t(`${kind as "close"}_title`) : ""}
        description={kind ? t(`${kind as "close"}_body`) : ""}
        action={kind ? t(kind) : ""}
        dismiss={t("keep")}
        pending={pending || deleting}
        onConfirm={() => (confirming === "delete" ? remove() : confirming && set(confirming.to, close))}
      />
    </div>
  );
}
