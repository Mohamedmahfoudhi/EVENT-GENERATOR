"use client";

import { Download, Printer } from "lucide-react";
import Link from "next/link";
import { useLocale, useTranslations } from "next-intl";
import { useState } from "react";
import { toast } from "sonner";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import { eventTitle, useEventDates } from "@/features/events/format";
import { direction } from "@/i18n/config";
import { requestData } from "@/lib/api";
import { useErrorMessage } from "@/lib/form";
import type { OwnBooking, Text } from "@/lib/types";
import { download, ticketImage } from "./ticket-image";

/** The page a participant opens from the confirmation email. The link is the only key they need. */
export function BookingView({ initial, token }: { initial: OwnBooking; token: string }) {
  const t = useTranslations("ticket");
  const locale = useLocale();
  const message = useErrorMessage();
  const [booking, setBooking] = useState(initial);
  const [confirming, setConfirming] = useState(false);
  const [pending, setPending] = useState(false);
  const { event, organizer } = booking;
  const { days, hours, oneDay } = useEventDates(event);
  const title = eventTitle(event, locale);
  const place = event.venue_type === "online" ? "" : [event.venue_name, event.venue_address, event.venue_city].filter(Boolean).join(", ");
  const text = (value: Text) => value[locale] ?? value[event.default_locale] ?? Object.values(value)[0] ?? "";
  const eventOff = event.status === "cancelled";
  const valid = booking.status === "confirmed" && !eventOff;
  const heading = eventOff ? "event_cancelled" : valid ? "registered" : "cancelled";

  async function cancel() {
    setPending(true);
    try {
      setBooking(
        await requestData<OwnBooking>(`/public/bookings/${booking.reference}/cancel`, {
          method: "POST",
          headers: { "Booking-Token": token },
        }),
      );
    } catch (error) {
      toast.error(message(error));
    } finally {
      setPending(false);
      setConfirming(false);
    }
  }

  async function save(ticket: OwnBooking["tickets"][number], n: number) {
    try {
      const picture = await ticketImage({
        rtl: direction(locale) === "rtl",
        title,
        lines: [oneDay ? `${days}, \u2068${hours}\u2069` : days, place || t("online")],
        holder: ticket.holder_name,
        type: text(ticket.type_name),
        reference: booking.reference,
        qr: ticket.qr,
      });
      download(picture, `${booking.reference}-${n}.png`);
    } catch {
      toast.error(t("download_failed"));
    }
  }

  return (
    <main className="mx-auto w-full max-w-3xl px-5 py-10 sm:py-14 print:max-w-none print:p-0">
      <header>
        <p className="text-muted">{organizer.name}</p>
        <h1 className="mt-1 text-3xl break-words sm:text-4xl">{title}</h1>
        <dl className="mt-6 grid gap-x-10 gap-y-4 sm:grid-cols-[auto_1fr_auto]">
          <Fact label={t("date")}>
            {days}
            {oneDay && (
              <span className="block">
                <bdi>{hours}</bdi>
              </span>
            )}
          </Fact>
          <Fact label={t("place")}>{place || t("online")}</Fact>
          <Fact label={t("reference")}>
            <bdi className="tracking-wider">{booking.reference}</bdi>
          </Fact>
        </dl>
      </header>

      <div className="mt-8 print:hidden">
        <Alert tone={valid ? "success" : "danger"}>
          {t(heading, { email: booking.email })}
        </Alert>
      </div>
      {booking.online_url && (
        <p className="mt-6">
          <span className="block text-sm text-muted">{t("join")}</span>
          <a href={booking.online_url} target="_blank" rel="noreferrer" dir="ltr" className="font-medium break-all text-door underline">
            {booking.online_url}
          </a>
        </p>
      )}

      <section aria-labelledby="tickets" className="mt-10">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <h2 id="tickets" className="text-2xl">
            {t("title", { count: booking.tickets.length })}
          </h2>
          {valid && (
            <Button variant="secondary" size="sm" className="print:hidden" onClick={() => window.print()}>
              <Printer aria-hidden className="size-4" />
              {t("print")}
            </Button>
          )}
        </div>
        <ul className="mt-5 grid gap-5">
          {booking.tickets.map((ticket, i) => (
            <li
              key={ticket.id}
              className="flex break-inside-avoid flex-col overflow-hidden rounded-lg border-2 border-door bg-white sm:flex-row print:flex-row"
            >
              <div className="flex flex-1 flex-col justify-between gap-6 p-6">
                <div>
                  <h3 className="text-xl font-semibold break-words">{ticket.holder_name}</h3>
                  <p className="mt-1 text-muted">{text(ticket.type_name)}</p>
                </div>
                {ticket.qr ? (
                  <Button variant="secondary" size="sm" className="self-start print:hidden" onClick={() => save(ticket, i + 1)}>
                    <Download aria-hidden className="size-4" />
                    {t("download")}
                  </Button>
                ) : (
                  <p className="font-medium text-danger">{t("not_valid")}</p>
                )}
              </div>
              {ticket.qr && (
                <div className="grid place-items-center border-t-2 border-dashed border-door p-4 sm:border-s-2 sm:border-t-0">
                  {/* eslint-disable-next-line @next/next/no-img-element */}
                  <img src={ticket.qr} alt={t("qr", { name: ticket.holder_name })} className="size-52 [image-rendering:pixelated]" />
                </div>
              )}
            </li>
          ))}
        </ul>
        {valid && <p className="mt-4 text-muted">{t("show")}</p>}
      </section>

      <footer className="mt-12 flex flex-wrap items-center gap-x-6 gap-y-3 border-t border-line pt-6 print:hidden">
        {event.status !== "cancelled" && (
          <Link href={`/e/${event.slug}?lang=${locale}`} className="font-medium text-door hover:underline">
            {t("event_page")}
          </Link>
        )}
        {organizer.email && (
          <a href={`mailto:${organizer.email}`} className="font-medium text-door hover:underline">
            {t("contact")}
          </a>
        )}
        {booking.can_cancel && (
          <Button variant="ghost" className="text-danger sm:ms-auto" onClick={() => setConfirming(true)}>
            {t("cancel")}
          </Button>
        )}
      </footer>
      <ConfirmDialog
        open={confirming}
        onOpenChange={setConfirming}
        title={t("cancel_title")}
        description={t("cancel_body")}
        action={t("cancel")}
        dismiss={t("keep")}
        pending={pending}
        onConfirm={cancel}
      />
    </main>
  );
}

function Fact({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <div>
      <dt className="text-sm text-muted">{label}</dt>
      <dd className="font-medium">{children}</dd>
    </div>
  );
}
