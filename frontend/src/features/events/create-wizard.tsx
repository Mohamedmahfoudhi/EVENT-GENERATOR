"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useRouter } from "next/navigation";
import { useLocale, useTranslations } from "next-intl";
import { useState } from "react";
import { useForm, useWatch } from "react-hook-form";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { SelectField, TextField } from "@/components/ui/field";
import { Skeleton } from "@/components/ui/skeleton";
import { useTemplates } from "@/features/design/api";
import { TemplatePicker } from "@/features/design/template-picker";
import { useMembership } from "@/features/organizations/api";
import { localeNames, locales } from "@/i18n/config";
import { requestData } from "@/lib/api";
import { cn } from "@/lib/cn";
import { fromLocal } from "@/lib/dates";
import { useErrorMessage, useSubmit } from "@/lib/form";
import { categories, venueTypes, type Event } from "@/lib/types";
import { createEventSchema } from "./schemas";
import { TimeZoneField } from "./time-zone-field";

const steps = [
  { key: "what", fields: ["title", "category", "default_locale"] },
  { key: "when", fields: ["starts_at", "ends_at", "time_zone", "venue_type"] },
  { key: "design", fields: [] },
] as const;

export function CreateWizard() {
  const t = useTranslations();
  const locale = useLocale();
  const router = useRouter();
  const message = useErrorMessage();
  const orgId = useMembership().organization_id;
  const [step, setStep] = useState(0);
  const form = useForm({
    resolver: zodResolver(createEventSchema),
    defaultValues: {
      title: "",
      category: "conference" as (typeof categories)[number],
      default_locale: locale,
      starts_at: "",
      ends_at: "",
      time_zone: "Africa/Tunis",
      venue_type: "in_person" as (typeof venueTypes)[number],
    },
  });
  const [zone, title, start, category] = useWatch({ control: form.control, name: ["time_zone", "title", "starts_at", "category"] });
  const templates = useTemplates();
  const [chosen, setChosen] = useState<string | null>(null);
  // The kind of event proposes a template until someone picks one.
  const template = chosen ?? (templates.data?.find((x) => x.category === category) ?? templates.data?.[0])?.id ?? null;
  const errors = form.formState.errors;
  const { onSubmit, errorMessage, pending } = useSubmit(form, async (values) => {
    const body = {
      ...values,
      starts_at: fromLocal(values.starts_at, values.time_zone),
      ends_at: fromLocal(values.ends_at, values.time_zone),
      template_id: template,
    };
    const event = await requestData<Event>(`/organizations/${orgId}/events`, { method: "POST", body });
    router.push(`/organizations/${orgId}/events/${event.id}`);
  });
  const last = step === steps.length - 1;

  return (
    <form
      noValidate
      className={cn("grid gap-5", step < 2 && "max-w-md")}
      onSubmit={async (e) => {
        if (last) return onSubmit(e);
        e.preventDefault();
        if (await form.trigger(steps[step].fields, { shouldFocus: true })) setStep(step + 1);
      }}
    >
      <div>
        <p className="text-sm text-muted">{t("events.step", { step: step + 1, steps: steps.length })}</p>
        <h2 className="mt-1 text-xl">{t(`events.steps.${steps[step].key}`)}</h2>
      </div>
      {errorMessage && <Alert tone="danger">{errorMessage}</Alert>}
      {step === 0 && (
        <>
          <TextField label={t("event.title")} hint={t("events.title_hint")} autoFocus error={errors.title} {...form.register("title")} />
          <SelectField label={t("event.category")} error={errors.category} {...form.register("category")}>
            {categories.map((c) => (
              <option key={c} value={c}>
                {t(`categories.${c}`)}
              </option>
            ))}
          </SelectField>
          <SelectField
            label={t("event.default_locale")}
            hint={t("events.locale_hint")}
            error={errors.default_locale}
            {...form.register("default_locale")}
          >
            {locales.map((l) => (
              <option key={l} value={l}>
                {localeNames[l]}
              </option>
            ))}
          </SelectField>
        </>
      )}
      {step === 1 && (
        <>
          <TextField
            label={t("event.starts_at")}
            type="datetime-local"
            autoFocus
            error={errors.starts_at}
            {...form.register("starts_at", {
              // Most events end the day they start.
              onChange: (e) => {
                const start: string = e.target.value;
                const end = form.getValues("ends_at");
                if (start && (!end || end <= start)) {
                  form.setValue("ends_at", new Date(Date.parse(`${start}Z`) + 2 * 3600_000).toISOString().slice(0, 16));
                }
              },
            })}
          />
          <TextField label={t("event.ends_at")} type="datetime-local" error={errors.ends_at} {...form.register("ends_at")} />
          <TimeZoneField current={zone} error={errors.time_zone} {...form.register("time_zone")} />
          <SelectField label={t("event.venue_type")} error={errors.venue_type} {...form.register("venue_type")}>
            {venueTypes.map((v) => (
              <option key={v} value={v}>
                {t(`venue_types.${v}`)}
              </option>
            ))}
          </SelectField>
        </>
      )}
      {step === 2 &&
        (templates.data ? (
          <TemplatePicker
            label={t("events.steps.design")}
            templates={templates.data}
            value={template}
            onChange={setChosen}
            title={title}
            start={start}
          />
        ) : templates.error ? (
          <Alert tone="danger">{message(templates.error)}</Alert>
        ) : (
          <Skeleton className="h-72" />
        ))}
      <div className="flex gap-3">
        {step > 0 && (
          <Button variant="secondary" onClick={() => setStep(step - 1)}>
            {t("common.back")}
          </Button>
        )}
        <Button type="submit" pending={pending}>
          {last ? t("events.create_draft") : t("common.continue")}
        </Button>
      </div>
    </form>
  );
}
