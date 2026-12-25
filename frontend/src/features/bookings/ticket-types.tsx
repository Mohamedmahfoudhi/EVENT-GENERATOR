"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { Copy, MoreHorizontal } from "lucide-react";
import { useLocale, useTranslations } from "next-intl";
import { useState } from "react";
import { useForm, useWatch } from "react-hook-form";
import { toast } from "sonner";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import { Dialog } from "@/components/ui/dialog";
import { Empty } from "@/components/ui/empty";
import { SelectField, TextArea, TextField } from "@/components/ui/field";
import { Menu, MenuContent, MenuItem, MenuTrigger } from "@/components/ui/menu";
import { Skeleton } from "@/components/ui/skeleton";
import { useEvent } from "@/features/events/api";
import { direction, localeNames, locales, type Locale } from "@/i18n/config";
import { useFormat } from "@/i18n/use-format";
import { request, requestData } from "@/lib/api";
import { fromLocal, toLocal } from "@/lib/dates";
import { useErrorMessage, useSubmit } from "@/lib/form";
import { copyText } from "@/lib/share";
import { ticketCategories, type Event, type Text, type TicketType } from "@/lib/types";
import { useChangeBookings, useTicketTypes } from "./api";
import { ticketTypeSchema } from "./schemas";

export function TicketTypes() {
  const t = useTranslations("tickets");
  const message = useErrorMessage();
  const format = useFormat();
  const { event, can, over } = useEvent();
  const { data, error } = useTicketTypes(event.id);
  const [open, setOpen] = useState<TicketType | "new" | null>(null);
  const editable = can("tickets.manage") && !over;
  if (error) return <Alert tone="danger">{message(error)}</Alert>;
  if (!data) return <Skeleton className="h-64" />;
  const add = editable && <Button onClick={() => setOpen("new")}>{t("add")}</Button>;
  return (
    <>
      {data.length === 0 ? (
        <Empty title={t("empty")} body={t("empty_body")}>
          {add}
        </Empty>
      ) : (
        <>
          <div className="mb-5 flex flex-wrap items-center justify-between gap-4">
            <p className="text-muted">
              {event.capacity === null
                ? t("seats", { n: format.number(event.seats_reserved) })
                : t("seats_of", { n: format.number(event.seats_reserved), total: format.number(event.capacity) })}
            </p>
            {add}
          </div>
          <ul className="border-t border-line">
            {data.map((type) => (
              <Row key={type.id} type={type} editable={editable} onEdit={() => setOpen(type)} />
            ))}
          </ul>
        </>
      )}
      <Dialog
        open={!!open}
        onOpenChange={(o) => !o && setOpen(null)}
        title={open === "new" ? t("add") : t("edit")}
        description={t("form_body")}
      >
        {open && <TypeForm type={open === "new" ? null : open} onDone={() => setOpen(null)} />}
      </Dialog>
    </>
  );
}

function Row({ type, editable, onEdit }: { type: TicketType; editable: boolean; onEdit: () => void }) {
  const t = useTranslations();
  const locale = useLocale();
  const format = useFormat();
  const message = useErrorMessage();
  const { event } = useEvent();
  const [confirming, setConfirming] = useState(false);
  const remove = useChangeBookings(event.id, () => request(`/events/${event.id}/ticket-types/${type.id}`, { method: "DELETE" }));
  const text = (value: Text) => value[locale as Locale] ?? value[event.default_locale] ?? Object.values(value)[0] ?? "";
  const date = (iso: string) => format.dateTime(new Date(iso), { dateStyle: "medium", timeStyle: "short", timeZone: event.time_zone });
  const copy = async () => {
    if (await copyText(type.invitation_url!)) toast.success(t("address.copied"));
    else toast.error(t("address.copy_failed", { url: type.invitation_url! }));
  };
  return (
    <li className="flex flex-wrap items-center gap-x-8 gap-y-3 border-b border-line px-1 py-5">
      <div className="min-w-0 flex-1 basis-64">
        <h2 className="text-lg font-medium break-words">{text(type.name)}</h2>
        <p className="text-sm text-muted">{t(`ticket_categories.${type.category}`)}</p>
        {type.sales_start_at && type.status === "upcoming" && <p className="text-sm text-muted">{t("booking.opens", { date: date(type.sales_start_at) })}</p>}
        {type.sales_end_at && <p className="text-sm text-muted">{t("booking.until", { date: date(type.sales_end_at) })}</p>}
      </div>
      <div className="w-44">
        <p className="text-sm">{t("tickets.reserved", { n: format.number(type.reserved), total: format.number(type.quantity) })}</p>
        <div aria-hidden className="mt-1.5 h-1.5 overflow-hidden rounded-full bg-line">
          <div className="h-full bg-door" style={{ width: `${(100 * type.reserved) / type.quantity}%` }} />
        </div>
      </div>
      <span className={type.status === "available" ? "w-28 text-sm font-medium text-success" : "w-28 text-sm font-medium text-muted"}>
        {t(`ticket_status.${type.status}`)}
      </span>
      {type.invitation_url && (
        <Button variant="secondary" size="sm" onClick={copy}>
          <Copy aria-hidden className="size-4" />
          {t("tickets.copy_invitation")}
        </Button>
      )}
      {editable && (
        <Menu>
          <MenuTrigger asChild>
            <Button variant="ghost" className="px-3" aria-label={t("tickets.actions", { name: text(type.name) })}>
              <MoreHorizontal aria-hidden className="size-5" />
            </Button>
          </MenuTrigger>
          <MenuContent align="end">
            <MenuItem onSelect={onEdit}>{t("tickets.edit")}</MenuItem>
            <MenuItem className="text-danger" onSelect={() => setConfirming(true)}>
              {t("tickets.delete")}
            </MenuItem>
          </MenuContent>
        </Menu>
      )}
      <ConfirmDialog
        open={confirming}
        onOpenChange={setConfirming}
        title={t("tickets.delete_title")}
        description={t("tickets.delete_body")}
        action={t("tickets.delete")}
        pending={remove.isPending}
        onConfirm={() =>
          remove.mutate(undefined, {
            onError: (e) => toast.error(message(e)),
            onSettled: () => setConfirming(false),
          })
        }
      />
    </li>
  );
}

/** The languages of the event, the main one first. */
const eventLanguages = (event: Event) =>
  locales.filter((l) => event.translations[l]).toSorted((a, b) => Number(b === event.default_locale) - Number(a === event.default_locale));

function TypeForm({ type, onDone }: { type: TicketType | null; onDone: () => void }) {
  const t = useTranslations();
  const { event } = useEvent();
  const languages = eventLanguages(event);
  const local = (iso?: string | null) => (iso ? toLocal(iso, event.time_zone) : "");
  const form = useForm({
    resolver: zodResolver(ticketTypeSchema(event.default_locale)),
    defaultValues: {
      category: type?.category ?? "standard",
      name: { ...Object.fromEntries(languages.map((l) => [l, ""])), ...type?.name } as Text,
      description: { ...Object.fromEntries(languages.map((l) => [l, ""])), ...type?.description } as Text,
      quantity: String(type?.quantity ?? ""),
      max_per_booking: String(type?.max_per_booking ?? 5),
      sales_start_at: local(type?.sales_start_at),
      sales_end_at: local(type?.sales_end_at),
      active: type?.active ?? true,
    },
  });
  const { errors } = form.formState;
  const category = useWatch({ control: form.control, name: "category" });
  const save = useChangeBookings(event.id, (body: object) =>
    requestData<TicketType>(`/events/${event.id}/ticket-types${type ? `/${type.id}` : ""}`, { method: type ? "PUT" : "POST", body }),
  );
  const { onSubmit, errorMessage, pending } = useSubmit(form, async (values) => {
    const instant = (v: string) => (v ? fromLocal(v, event.time_zone) : null);
    await save.mutateAsync({
      ...values,
      quantity: Number(values.quantity),
      max_per_booking: Number(values.max_per_booking),
      sales_start_at: instant(values.sales_start_at),
      sales_end_at: instant(values.sales_end_at),
    });
    toast.success(t("common.saved"));
    onDone();
  });
  const label = (key: "name" | "description", l: Locale) =>
    languages.length > 1 ? `${t(`tickets.${key}`)} (${localeNames[l]})` : t(`tickets.${key}`);
  return (
    <form noValidate onSubmit={onSubmit} className="grid gap-5">
      {errorMessage && <Alert tone="danger">{errorMessage}</Alert>}
      <SelectField
        label={t("tickets.category")}
        hint={category === "invitation" ? t("tickets.invitation_hint") : undefined}
        {...form.register("category")}
      >
        {ticketCategories.map((c) => (
          <option key={c} value={c}>
            {t(`ticket_categories.${c}`)}
          </option>
        ))}
      </SelectField>
      {languages.map((l) => (
        <div key={l} className="grid gap-5">
          <TextField label={label("name", l)} dir={direction(l)} lang={l} error={errors.name?.[l]} {...form.register(`name.${l}`)} />
          <TextArea label={label("description", l)} rows={2} dir={direction(l)} lang={l} error={errors.description?.[l]} {...form.register(`description.${l}`)} />
        </div>
      ))}
      <div className="grid grid-cols-2 gap-5">
        <TextField label={t("tickets.quantity")} inputMode="numeric" error={errors.quantity} {...form.register("quantity")} />
        <TextField label={t("tickets.max_per_booking")} inputMode="numeric" error={errors.max_per_booking} {...form.register("max_per_booking")} />
      </div>
      <TextField label={t("tickets.sales_start_at")} type="datetime-local" error={errors.sales_start_at} {...form.register("sales_start_at")} />
      <TextField
        label={t("tickets.sales_end_at")}
        hint={t("tickets.sales_hint")}
        type="datetime-local"
        error={errors.sales_end_at}
        {...form.register("sales_end_at")}
      />
      <label className="flex min-h-11 cursor-pointer items-center gap-3">
        <input type="checkbox" className="size-5 accent-door" {...form.register("active")} />
        {t("tickets.active")}
      </label>
      <Button type="submit" pending={pending}>
        {type ? t("common.save") : t("tickets.add")}
      </Button>
    </form>
  );
}
