"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useTranslations } from "next-intl";
import { useState } from "react";
import { useForm, useWatch, type UseFormReturn } from "react-hook-form";
import { toast } from "sonner";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { SelectField, TextArea, TextField } from "@/components/ui/field";
import { ImageField } from "@/components/ui/image-field";
import { Section } from "@/components/ui/section";
import { Tab, TabList, TabPanel, Tabs } from "@/components/ui/tabs";
import { direction, localeNames, locales, type Locale } from "@/i18n/config";
import { requestData } from "@/lib/api";
import { fromLocal, toLocal } from "@/lib/dates";
import { useSubmit } from "@/lib/form";
import { categories, venueTypes, visibilities, type Event } from "@/lib/types";
import { useChangeEvent, useEvent } from "./api";
import { eventSchema, type EventForm } from "./schemas";
import { TimeZoneField } from "./time-zone-field";

const emptyText = { title: "", summary: "", description: "", seo_title: "", seo_description: "" };

const toForm = (e: Event): EventForm => ({
  default_locale: e.default_locale,
  translations: e.translations,
  category: e.category,
  visibility: e.visibility,
  venue_type: e.venue_type,
  venue_name: e.venue_name,
  venue_address: e.venue_address,
  venue_city: e.venue_city,
  online_url: e.online_url,
  starts_at: toLocal(e.starts_at, e.time_zone),
  ends_at: toLocal(e.ends_at, e.time_zone),
  time_zone: e.time_zone,
  capacity: e.capacity ? String(e.capacity) : "",
  cover: e.cover,
});

const toRequest = ({ cover, capacity, ...v }: EventForm) => ({
  ...v,
  starts_at: fromLocal(v.starts_at, v.time_zone),
  ends_at: fromLocal(v.ends_at, v.time_zone),
  capacity: capacity ? Number(capacity) : null,
  cover_image_id: cover?.id ?? null,
});

export function DetailsForm() {
  const t = useTranslations();
  const { event, editable, over } = useEvent();
  const form = useForm<EventForm>({ resolver: zodResolver(eventSchema), defaultValues: toForm(event) });
  const change = useChangeEvent(event, (body: object) => requestData<Event>(`/events/${event.id}`, { method: "PUT", body }));
  const { onSubmit, errorMessage, pending } = useSubmit(form, async (values) => {
    form.reset(toForm(await change.mutateAsync(toRequest(values))));
    toast.success(t("common.saved"));
  });
  const [venueType, zone, cover] = useWatch({ control: form.control, name: ["venue_type", "time_zone", "cover"] });
  const errors = form.formState.errors;
  const field = (key: "starts_at" | "ends_at" | "venue_name" | "venue_address" | "venue_city" | "online_url" | "capacity") => ({
    label: t(`event.${key}`),
    error: errors[key],
    ...form.register(key),
  });

  return (
    <form onSubmit={onSubmit} noValidate>
      {!editable && (
        <div className="mb-8">
          <Alert>{over ? t("event.over") : t("event.read_only")}</Alert>
        </div>
      )}
      <fieldset disabled={!editable} className="min-w-0">
        <Section title={t("event.texts")} description={t("event.texts_body")}>
          <Texts form={form} />
        </Section>
        <Section title={t("event.presentation")}>
          <SelectField label={t("event.category")} error={errors.category} {...form.register("category")}>
            {categories.map((c) => (
              <option key={c} value={c}>
                {t(`categories.${c}`)}
              </option>
            ))}
          </SelectField>
          <ImageField
            label={t("event.cover")}
            hint={t("event.cover_hint")}
            uploadTo={`/events/${event.id}/images`}
            value={cover}
            onChange={(image) => form.setValue("cover", image, { shouldDirty: true })}
          />
        </Section>
        <Section title={t("event.dates")}>
          <TextField {...field("starts_at")} type="datetime-local" />
          <TextField {...field("ends_at")} type="datetime-local" />
          <TimeZoneField current={zone} error={errors.time_zone} {...form.register("time_zone")} />
        </Section>
        <Section title={t("event.place")}>
          <SelectField label={t("event.venue_type")} error={errors.venue_type} {...form.register("venue_type")}>
            {venueTypes.map((v) => (
              <option key={v} value={v}>
                {t(`venue_types.${v}`)}
              </option>
            ))}
          </SelectField>
          {venueType !== "online" && (
            <>
              <TextField {...field("venue_name")} />
              <TextField {...field("venue_address")} />
              <TextField {...field("venue_city")} />
            </>
          )}
          {venueType !== "in_person" && (
            <TextField {...field("online_url")} type="url" dir="ltr" hint={t("event.online_url_hint")} />
          )}
        </Section>
        <Section title={t("event.access")}>
          <SelectField label={t("event.visibility")} error={errors.visibility} {...form.register("visibility")}>
            {visibilities.map((v) => (
              <option key={v} value={v}>
                {t(`visibilities.${v}`)}
              </option>
            ))}
          </SelectField>
          <TextField {...field("capacity")} inputMode="numeric" hint={t("event.capacity_hint")} />
        </Section>
      </fieldset>
      {editable && (
        <div className="sticky bottom-0 grid gap-3 border-t border-line bg-white/95 py-4">
          {errorMessage && <Alert tone="danger">{errorMessage}</Alert>}
          <Button type="submit" pending={pending} disabled={!form.formState.isDirty} className="justify-self-start">
            {t("common.save")}
          </Button>
        </div>
      )}
    </form>
  );
}

/** One tab per language of the event. */
function Texts({ form }: { form: UseFormReturn<EventForm> }) {
  const t = useTranslations("event");
  const [translations, main] = useWatch({ control: form.control, name: ["translations", "default_locale"] });
  const used = locales.filter((l) => translations[l]);
  const [selected, setSelected] = useState<Locale>(main);
  const errors = form.formState.errors.translations;
  // After a refused submission, show the first language that has an error.
  const [seen, setSeen] = useState(form.formState.submitCount);
  if (form.formState.submitCount !== seen) {
    setSeen(form.formState.submitCount);
    const wrong = used.find((l) => errors?.[l]);
    if (wrong) setSelected(wrong);
  }

  const add = (l: Locale) => {
    form.setValue(`translations.${l}`, emptyText, { shouldDirty: true });
    setSelected(l);
  };
  const remove = (l: Locale) => {
    const rest = { ...form.getValues("translations") };
    delete rest[l];
    form.setValue("translations", rest, { shouldDirty: true });
    setSelected(main);
  };

  return (
    <>
      <Tabs value={selected} onValueChange={(v) => setSelected(v as Locale)}>
        <div className="flex flex-wrap items-center justify-between gap-2 border-b border-line">
          <TabList aria-label={t("languages")} className="border-0">
            {used.map((l) => (
              <Tab key={l} value={l} lang={l}>
                {localeNames[l]}
                {errors?.[l] && <span className="ms-1 text-danger">*</span>}
              </Tab>
            ))}
          </TabList>
          <div className="flex gap-1">
            {locales
              .filter((l) => !used.includes(l))
              .map((l) => (
                <Button key={l} variant="ghost" size="sm" onClick={() => add(l)}>
                  {t("add_language", { language: localeNames[l] })}
                </Button>
              ))}
          </div>
        </div>
        {used.map((l) => {
          const input = (key: keyof typeof emptyText) => ({
            label: t(key),
            error: errors?.[l]?.[key],
            dir: direction(l),
            lang: l,
            ...form.register(`translations.${l}.${key}`),
          });
          return (
            <TabPanel key={l} value={l} className="grid gap-5 pt-5">
              <TextField {...input("title")} />
              <TextArea {...input("summary")} rows={2} hint={t("summary_hint")} />
              <TextArea {...input("description")} rows={8} />
              <details className="grid gap-5 rounded-md border border-line px-4 py-3">
                <summary className="cursor-pointer text-sm font-medium">{t("seo")}</summary>
                <div className="grid gap-5 pt-4">
                  <TextField {...input("seo_title")} hint={t("seo_title_hint")} />
                  <TextArea {...input("seo_description")} rows={2} hint={t("seo_description_hint")} />
                </div>
              </details>
              {l !== main && (
                <Button variant="ghost" size="sm" className="justify-self-start" onClick={() => remove(l)}>
                  {t("remove_language", { language: localeNames[l] })}
                </Button>
              )}
            </TabPanel>
          );
        })}
      </Tabs>
      {used.length > 1 && (
        <SelectField label={t("default_locale")} hint={t("default_locale_hint")} {...form.register("default_locale")}>
          {used.map((l) => (
            <option key={l} value={l}>
              {localeNames[l]}
            </option>
          ))}
        </SelectField>
      )}
    </>
  );
}
