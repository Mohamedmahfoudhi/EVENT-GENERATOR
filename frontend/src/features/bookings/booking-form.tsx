"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useRouter } from "next/navigation";
import { useLocale, useTranslations } from "next-intl";
import { useRef } from "react";
import { useForm } from "react-hook-form";
import { Alert } from "@/components/ui/alert";
import { TextField } from "@/components/ui/field";
import { useSite } from "@/features/site/context";
import { useFormat } from "@/i18n/use-format";
import { ApiError, requestData } from "@/lib/api";
import { useSubmit } from "@/lib/form";
import type { TicketOffer } from "@/lib/types";
import { bookingSchema } from "./schemas";

/** crypto.randomUUID only exists on secure pages, this works everywhere. */
const randomKey = () => Array.from(crypto.getRandomValues(new Uint8Array(16)), (b) => b.toString(16).padStart(2, "0")).join("");

export function BookingForm({ items }: { items: { ticket: TicketOffer; quantity: number }[] }) {
  const t = useTranslations("booking");
  const locale = useLocale();
  const format = useFormat();
  const router = useRouter();
  const { data, text, booking } = useSite();
  const attempt = useRef({ body: "", key: "" });
  const form = useForm({
    resolver: zodResolver(bookingSchema),
    defaultValues: { full_name: "", email: "", phone: "", names: [] as string[] },
  });
  const { errors } = form.formState;
  const people = items.flatMap(({ ticket, quantity }) => Array.from({ length: quantity }, () => text(ticket.name)));

  const { onSubmit, errorMessage, pending } = useSubmit(form, async ({ names, ...contact }) => {
    let next = 0;
    const body = {
      ...booking,
      ...contact,
      locale,
      items: items.map(({ ticket, quantity }) => ({
        ticket_type_id: ticket.id,
        quantity,
        names: Array.from({ length: quantity }, () => (people.length > 1 ? (names[next++] ?? "") : "")),
      })),
    };
    // Sending the same request again after a lost answer must not book twice, so it keeps its key.
    const json = JSON.stringify(body);
    if (attempt.current.body !== json) attempt.current = { body: json, key: randomKey() };
    try {
      const { reference, token } = await requestData<{ reference: string; token: string }>(`/public/events/${data.slug}/bookings`, {
        method: "POST",
        body,
        headers: { "Idempotency-Key": attempt.current.key },
      });
      // A full load, because the event page may speak another language than the rest of the interface.
      // eslint-disable-next-line @next/next/no-location-assign-relative-destination
      window.location.assign(`/booking/${reference}?${new URLSearchParams({ token, lang: locale })}`);
    } catch (error) {
      if (error instanceof ApiError && error.status === 409) router.refresh(); // the numbers on the page are old
      throw error;
    }
  });

  return (
    <form
      noValidate
      onSubmit={onSubmit}
      aria-labelledby="booking-title"
      className="mt-8 grid max-w-2xl gap-5 rounded-(--site-radius) border border-line bg-white p-5 text-ink @2xl:p-8"
    >
      <div>
        <h3 id="booking-title" className="text-xl font-semibold">
          {t("form_title")}
        </h3>
        <p className="mt-1 text-muted">{t("form_body")}</p>
      </div>
      {errorMessage && <Alert tone="danger">{errorMessage}</Alert>}
      <TextField label={t("full_name")} autoComplete="name" error={errors.full_name} {...form.register("full_name")} />
      <div className="grid gap-5 @xl:grid-cols-2">
        <TextField label={t("email")} type="email" dir="ltr" autoComplete="email" error={errors.email} {...form.register("email")} />
        <TextField label={t("phone")} type="tel" dir="ltr" autoComplete="tel" error={errors.phone} {...form.register("phone")} />
      </div>
      {people.length > 1 && (
        <fieldset className="grid gap-4 border-t border-line pt-5">
          <legend className="float-start mb-1 font-medium">{t("names")}</legend>
          <p className="clear-both text-sm text-muted">{t("names_body")}</p>
          {people.map((name, i) => (
            <TextField
              key={i}
              label={t("person", { n: format.number(i + 1), name })}
              autoComplete="off"
              error={errors.names?.[i]}
              {...form.register(`names.${i}`)}
            />
          ))}
        </fieldset>
      )}
      <button
        type="submit"
        disabled={pending || !booking}
        aria-busy={pending || undefined}
        className="min-h-12 rounded-md bg-door px-6 font-medium text-white hover:bg-door-deep disabled:opacity-60 @xl:justify-self-start"
      >
        {t("confirm", { count: people.length, n: format.number(people.length) })}
      </button>
      <p className="text-sm text-muted">{booking ? t("privacy", { organizer: data.organizer.name }) : t("preview_only")}</p>
    </form>
  );
}
