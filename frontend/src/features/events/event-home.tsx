"use client";

import Link from "next/link";
import { useTranslations } from "next-intl";
import { Alert } from "@/components/ui/alert";
import { useTicketTypes } from "@/features/bookings/api";
import { useEvent } from "./api";
import { PublicAddress } from "./public-address";

export function EventHome() {
  return (
    <>
      <Readiness />
      <NoTickets />
      <PublicAddress />
    </>
  );
}

/** Without tickets, visitors read the page but cannot register. */
function NoTickets() {
  const t = useTranslations("event_home");
  const { event, base, can, over } = useEvent();
  const { data } = useTicketTypes(event.id);
  if (over || !can("tickets.manage") || !data || data.some((k) => k.active)) return null;
  return (
    <div className="mb-8 max-w-xl">
      <Alert tone="info">
        {t("no_tickets")}{" "}
        <Link href={`${base}/tickets`} className="font-medium underline">
          {t("add_tickets")}
        </Link>
      </Alert>
    </div>
  );
}

/** What is left to do before publication. The list comes from the API, which applies it. */
function Readiness() {
  const t = useTranslations("event_home");
  const { event, base, can } = useEvent();
  if (event.status !== "draft" || !can("events.update")) return null;
  if (event.missing.length === 0) {
    return (
      <div className="mb-8">
        <Alert tone="success">{can("events.publish") ? t("ready") : t("ready_no_right")}</Alert>
      </div>
    );
  }
  return (
    <section className="mb-10 max-w-xl">
      <h2 className="text-xl">{t("missing")}</h2>
      <ul className="mt-4 border-t border-line">
        {event.missing.map(({ field }) => (
          <li key={field} className="border-b border-line">
            <Link href={`${base}/details#${field}`} className="flex min-h-12 items-center px-1 hover:text-door">
              {t(`missing_${field as "venue_name"}`)}
            </Link>
          </li>
        ))}
      </ul>
    </section>
  );
}
