"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import Link from "next/link";
import { notFound, useParams, useRouter } from "next/navigation";
import { useLocale, useTranslations } from "next-intl";
import { useState } from "react";
import { toast } from "sonner";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { TextField } from "@/components/ui/field";
import { PageHeader, Section } from "@/components/ui/section";
import { Skeleton } from "@/components/ui/skeleton";
import { limitKeys, usePlanText, type LimitKey } from "@/features/subscriptions/limits";
import { ApiError, requestData } from "@/lib/api";
import { useErrorMessage } from "@/lib/form";
import { pick } from "@/lib/text";
import type { Plan } from "@/lib/types";
import { usePlans } from "./api";
import { TextFields } from "./text-fields";

export function PlanList() {
  const t = useTranslations();
  const locale = useLocale();
  const message = useErrorMessage();
  const text = usePlanText();
  const plans = usePlans();
  return (
    <>
      <PageHeader
        title={t("admin.plans.title")}
        description={t("admin.plans.body")}
        action={
          <Button asChild>
            <Link href="/admin/plans/new">{t("admin.plans.new")}</Link>
          </Button>
        }
      />
      {plans.error ? (
        <Alert tone="danger">{message(plans.error)}</Alert>
      ) : !plans.data ? (
        <Skeleton className="h-64" />
      ) : (
        <ul className="border-t border-line">
          {plans.data.map((plan) => (
            <li key={plan.id} className="relative flex flex-wrap items-baseline gap-x-6 gap-y-1 border-b border-line px-1 py-4 hover:bg-wall">
              <div className="min-w-0 flex-1 basis-72">
                <Link href={`/admin/plans/${plan.id}`} className="font-medium after:absolute after:inset-0">
                  {pick(plan.name, locale)}
                </Link>
                <span className="block text-sm text-muted">
                  {limitKeys.map((key) => `${t(`subscription.limits.${key}`)}: ${text.limit(plan, key)}`).join(locale === "ar" ? "، " : ", ")}
                </span>
              </div>
              <span className="text-sm">{text.price(plan)}</span>
              <span className="text-sm text-muted sm:w-28 sm:text-end">
                {plan.is_default ? t("admin.plans.default") : plan.active ? t("admin.templates.offered") : t("admin.templates.hidden")}
              </span>
            </li>
          ))}
        </ul>
      )}
    </>
  );
}

const emptyPlan: Omit<Plan, "id"> = {
  name: {}, description: {}, price_millimes: null, max_published_events: null, max_members: null, max_registrations: null,
  max_storage_mb: null, custom_branding: false, analytics: false, position: 10, active: true, is_default: false,
};

export function PlanEditor() {
  const { planId } = useParams<{ planId: string }>();
  const message = useErrorMessage();
  const plans = usePlans();
  if (plans.error) return <Alert tone="danger">{message(plans.error)}</Alert>;
  if (!plans.data) return <Skeleton className="h-96" />;
  const plan = plans.data.find((p) => p.id === planId);
  if (!plan && planId !== "new") notFound();
  return <Editor key={planId} plan={plan} />;
}

const written = (value: number | null) => (value === null ? "" : String(value));

/** Reads a typed number. Anything else becomes a value that the API refuses, next to its field. */
const read = (value: string) => {
  const text = value.trim().replace(",", ".");
  if (text === "") return null;
  return /^\d+(\.\d+)?$/.test(text) ? Number(text) : -1;
};

function Editor({ plan }: { plan?: Plan }) {
  const t = useTranslations();
  const locale = useLocale();
  const router = useRouter();
  const client = useQueryClient();
  const message = useErrorMessage();
  const [draft, setDraft] = useState<Omit<Plan, "id">>(plan ?? emptyPlan);
  // Numbers stay text while they are typed. The price is typed in dinars.
  const [numbers, setNumbers] = useState(() => ({
    price: draft.price_millimes === null ? "" : String(draft.price_millimes / 1000),
    ...(Object.fromEntries(limitKeys.map((k) => [k, written(draft[k])])) as Record<LimitKey, string>),
  }));
  const save = useMutation({
    mutationFn: () => {
      const price = read(numbers.price);
      const whole = (value: string) => {
        const n = read(value);
        return n !== null && !Number.isInteger(n) ? -1 : n;
      };
      const body = {
        ...draft,
        id: undefined, // the address says which plan it is
        price_millimes: price === null ? null : Math.round(price * 1000),
        ...Object.fromEntries(limitKeys.map((k) => [k, whole(numbers[k])])),
      };
      return requestData<Plan>(plan ? `/admin/plans/${plan.id}` : "/admin/plans", { method: plan ? "PUT" : "POST", body });
    },
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: ["admin"] });
      toast.success(t("common.saved"));
      router.push("/admin/plans");
    },
  });
  const fieldError = (name: string) => {
    const found = save.error instanceof ApiError && save.error.fields.find((f) => f.field === name);
    return found ? { message: name === "name" ? "required" : "count_or_empty" } : undefined;
  };
  const check = (key: "custom_branding" | "analytics" | "active" | "is_default", label: string, hint?: string) => (
    <label className="flex items-start gap-3">
      <input
        type="checkbox"
        className="mt-1 size-4 accent-door"
        checked={draft[key]}
        disabled={key === "is_default" && plan?.is_default}
        onChange={(e) => setDraft({ ...draft, [key]: e.target.checked })}
      />
      <span>
        {label}
        {hint && <span className="block text-sm text-muted">{hint}</span>}
      </span>
    </label>
  );
  return (
    <>
      <PageHeader title={plan ? pick(plan.name, locale) : t("admin.plans.new")} />
      <form
        noValidate
        onSubmit={(e) => {
          e.preventDefault();
          save.mutate();
        }}
      >
        <Section title={t("admin.plans.presentation")}>
          <TextFields label={t("admin.templates.name")} maxLength={60} error={fieldError("name")} value={draft.name} onChange={(name) => setDraft({ ...draft, name })} />
          <TextFields label={t("event.description")} maxLength={300} value={draft.description} onChange={(description) => setDraft({ ...draft, description })} />
          <TextField
            label={t("admin.plans.price")}
            hint={t("admin.plans.price_hint")}
            inputMode="decimal"
            error={fieldError("price_millimes")}
            value={numbers.price}
            onChange={(e) => setNumbers({ ...numbers, price: e.target.value })}
          />
        </Section>
        <Section title={t("admin.plans.limits")} description={t("admin.plans.limits_body")}>
          {limitKeys.map((key) => (
            <TextField
              key={key}
              label={key === "max_storage_mb" ? t("admin.plans.storage") : t(`subscription.limits.${key}`)}
              inputMode="numeric"
              error={fieldError(key)}
              value={numbers[key]}
              onChange={(e) => setNumbers({ ...numbers, [key]: e.target.value })}
            />
          ))}
          {check("analytics", t("subscription.limits.analytics"))}
          {check("custom_branding", t("subscription.limits.custom_branding"), t("admin.plans.branding_hint"))}
        </Section>
        <Section title={t("admin.plans.availability")}>
          {check("active", t("admin.plans.active"), t("admin.plans.active_hint"))}
          {check("is_default", t("admin.plans.is_default"), t("admin.plans.is_default_hint"))}
          <TextField
            label={t("admin.templates.position")}
            type="number"
            min={0}
            value={draft.position}
            onChange={(e) => setDraft({ ...draft, position: Math.max(0, Math.round(Number(e.target.value))) })}
          />
          {save.error && <Alert tone="danger">{message(save.error)}</Alert>}
          <div className="flex gap-3">
            <Button type="submit" pending={save.isPending}>
              {t("common.save")}
            </Button>
            <Button asChild variant="ghost">
              <Link href="/admin/plans">{t("common.cancel")}</Link>
            </Button>
          </div>
        </Section>
      </form>
    </>
  );
}
