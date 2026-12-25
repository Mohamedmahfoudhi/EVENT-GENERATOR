"use client";

import { Minus, Plus } from "lucide-react";
import { useTranslations } from "next-intl";
import { useState } from "react";
import { useFormat } from "@/i18n/use-format";
import { cn } from "@/lib/cn";
import type { PageSection, TicketOffer } from "@/lib/types";
import { BookingForm } from "@/features/bookings/booking-form";
import { useSite } from "./context";
import { Block } from "./sections";
import { hasTickets } from "./tickets-data";

/** Leads to the tickets. It only exists when something can be booked. */
export function RegisterLink({ className }: { className?: string }) {
  const t = useTranslations("booking");
  const { data } = useSite();
  const shown = data.page.sections.some((s) => s.type === "tickets" && s.visible);
  if (!shown || !hasTickets(data) || !data.tickets.some((k) => k.status === "available")) return null;
  return (
    <a
      href="#tickets"
      className={cn(
        "inline-block rounded-(--site-radius) bg-(--site-primary) font-medium text-(--site-on-primary) hover:opacity-85",
        className,
      )}
    >
      {t("register")}
    </a>
  );
}

export function Tickets({ section }: { section: PageSection }) {
  const { data } = useSite();
  const available = data.tickets.filter((k) => k.status === "available");
  // With a single choice, the form is ready at once.
  const [chosen, setChosen] = useState<Record<string, number>>(available.length === 1 ? { [available[0].id]: 1 } : {});
  const items = available.flatMap((ticket) => {
    const quantity = Math.min(chosen[ticket.id] ?? 0, ticket.max);
    return quantity > 0 ? [{ ticket, quantity }] : [];
  });
  const cards = section.variant === "cards";
  return (
    <Block section={section}>
      <ul className={cn("grid", cards ? "gap-4 @2xl:grid-cols-2" : "border-t border-(--site-line)")}>
        {data.tickets.map((ticket) => (
          <Offer
            key={ticket.id}
            ticket={ticket}
            card={cards}
            quantity={Math.min(chosen[ticket.id] ?? 0, ticket.max)}
            onChange={(n) => setChosen({ ...chosen, [ticket.id]: n })}
          />
        ))}
      </ul>
      {items.length > 0 && <BookingForm items={items} />}
    </Block>
  );
}

type OfferProps = { ticket: TicketOffer; card: boolean; quantity: number; onChange: (n: number) => void };

function Offer({ ticket, card, quantity, onChange }: OfferProps) {
  const t = useTranslations("booking");
  const format = useFormat();
  const { data, text } = useSite();
  const name = text(ticket.name);
  const description = text(ticket.description);
  const date = (iso: string) => format.dateTime(new Date(iso), { dateStyle: "long", timeStyle: "short", timeZone: data.time_zone });
  const open = ticket.status === "available";
  return (
    <li
      className={cn(
        "flex flex-wrap justify-between gap-x-6 gap-y-4 border-(--site-line)",
        card ? "content-between rounded-(--site-radius) border p-5" : "items-center border-b py-5",
        card && quantity > 0 && "border-(--site-primary) ring-1 ring-(--site-primary)",
      )}
    >
      <div className="min-w-0 flex-1 basis-52">
        <h3 className="text-lg font-semibold">{name}</h3>
        <p className="text-(--site-primary)">{t("free")}</p>
        {description && <p className="mt-1 max-w-[60ch] whitespace-pre-line [unicode-bidi:plaintext] text-(--site-muted)">{description}</p>}
        {open && ticket.sales_end_at && <p className="mt-1 text-sm text-(--site-muted)">{t("until", { date: date(ticket.sales_end_at) })}</p>}
      </div>
      {open ? (
        <div role="group" aria-label={t("quantity_of", { name })} className="flex items-center gap-1">
          <Step label={t("fewer")} disabled={quantity === 0} onClick={() => onChange(quantity - 1)}>
            <Minus aria-hidden className="size-4" />
          </Step>
          <output className="w-9 text-center text-lg font-medium tabular-nums">{format.number(quantity)}</output>
          <Step label={t("more")} disabled={quantity >= ticket.max} onClick={() => onChange(quantity + 1)}>
            <Plus aria-hidden className="size-4" />
          </Step>
        </div>
      ) : (
        <p className="font-medium text-(--site-muted)">
          {ticket.status === "upcoming" && ticket.sales_start_at
            ? t("opens", { date: date(ticket.sales_start_at) })
            : t(ticket.status === "ended" ? "ended" : "sold_out")}
        </p>
      )}
    </li>
  );
}

function Step({ label, ...props }: { label: string; disabled: boolean; onClick: () => void; children: React.ReactNode }) {
  return (
    <button
      type="button"
      aria-label={label}
      className="grid size-11 place-items-center rounded-full border border-(--site-line) hover:border-(--site-primary) disabled:opacity-40"
      {...props}
    />
  );
}
