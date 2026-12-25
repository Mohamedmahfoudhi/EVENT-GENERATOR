"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useParams, useSearchParams } from "next/navigation";
import { useLocale, useTimeZone, useTranslations } from "next-intl";
import { useState } from "react";
import { toast } from "sonner";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import { SelectField, TextField } from "@/components/ui/field";
import { PageHeader, Section } from "@/components/ui/section";
import { Skeleton } from "@/components/ui/skeleton";
import { PlanUsage } from "@/features/subscriptions/plan-usage";
import { useFormat } from "@/i18n/use-format";
import { ApiError, request, requestData } from "@/lib/api";
import { fromLocal } from "@/lib/dates";
import { useErrorMessage } from "@/lib/form";
import { pick } from "@/lib/text";
import type { OrganizationDetail } from "@/lib/types";
import { usePlans } from "./api";

export function OrganizationAccount() {
  const message = useErrorMessage();
  const { organizationId: id } = useParams<{ organizationId: string }>();
  const { data, error } = useQuery({
    queryKey: ["admin", "organization", id],
    queryFn: ({ signal }) => requestData<OrganizationDetail>(`/admin/organizations/${id}`, { signal }),
    staleTime: 0,
  });
  if (error) return <Alert tone="danger">{message(error)}</Alert>;
  if (!data) return <Skeleton className="h-96" />;
  return <Account organization={data} />;
}

function Account({ organization: o }: { organization: OrganizationDetail }) {
  const t = useTranslations();
  const locale = useLocale();
  const format = useFormat();
  const { subscription } = o;
  const date = (iso: string) => format.dateTime(new Date(iso), { dateStyle: "medium" });
  return (
    <>
      <PageHeader
        title={o.name}
        description={`${t(`organization_types.${o.type}`)}, ${t("admin.organizations.since", { date: date(o.created_at) })}`}
      />
      {o.status === "suspended" && (
        <div className="mb-8">
          <Alert tone="warning">{t("admin.organizations.suspended_body")}</Alert>
        </div>
      )}
      <Section title={t("admin.organizations.admins")}>
        <ul className="grid gap-2">
          {o.admins.map((a) => (
            <li key={a.email}>
              {a.full_name}{" "}
              <a href={`mailto:${a.email}`} className="text-door underline">
                <bdi>{a.email}</bdi>
              </a>
            </li>
          ))}
        </ul>
      </Section>
      <Section
        title={t("subscription.current", { plan: pick(subscription.plan.name, locale) })}
        description={subscription.ends_at ? t("subscription.until", { date: date(subscription.ends_at) }) : undefined}
      >
        <PlanUsage subscription={subscription} />
      </Section>
      <Section title={t("admin.organizations.change_plan")} description={t("admin.organizations.change_plan_body")}>
        <Activation organization={o} />
      </Section>
      {o.history.length > 0 && (
        <Section title={t("admin.organizations.history")}>
          <ul className="border-t border-line">
            {o.history.map((h) => (
              <li key={h.id} className="border-b border-line py-3">
                <span className="font-medium">{pick(h.plan_name, locale)}</span>{" "}
                <span className="text-sm text-muted">
                  {t("admin.organizations.period", { from: date(h.started_at), to: h.ended_at || h.ends_at ? date((h.ended_at ?? h.ends_at)!) : "…" })}
                </span>
                <span className="block text-sm text-muted">
                  {h.activated_by && t("admin.organizations.by", { name: h.activated_by })}
                </span>
                {h.note && (
                  <span dir="auto" className="block text-sm break-words">
                    {h.note}
                  </span>
                )}
              </li>
            ))}
          </ul>
        </Section>
      )}
      <Section title={t("admin.organizations.access")} description={t("admin.organizations.access_body")}>
        <Access organization={o} />
      </Section>
    </>
  );
}

function useSave(id: string, path: string, method: "PUT" | "PATCH") {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (body: unknown) => request(`/admin/organizations/${id}/${path}`, { method, body }),
    onSettled: () => client.invalidateQueries({ queryKey: ["admin"] }),
  });
}

function Activation({ organization: o }: { organization: OrganizationDetail }) {
  const t = useTranslations("admin.organizations");
  const locale = useLocale();
  const zone = useTimeZone()!;
  const message = useErrorMessage();
  const asked = useSearchParams().get("plan") ?? o.subscription.request?.plan_id;
  const [form, setForm] = useState({ plan_id: asked ?? o.subscription.plan.id, end: "", note: "" });
  const plans = usePlans();
  const save = useSave(o.id, "subscription", "PUT");
  if (plans.error) return <Alert tone="danger">{message(plans.error)}</Alert>;
  if (!plans.data) return <Skeleton className="h-48" />;
  const chosen = plans.data.find((p) => p.id === form.plan_id);
  const field = save.error instanceof ApiError ? save.error.fields.find((f) => f.field === "ends_at") : undefined;
  return (
    <form
      className="grid gap-5"
      onSubmit={(e) => {
        e.preventDefault();
        // The last day is included, on the clock of the platform.
        const body = { plan_id: form.plan_id, ends_at: form.end && !chosen?.is_default ? fromLocal(`${form.end}T23:59`, zone) : null, note: form.note };
        save.mutate(body, {
          onSuccess: () => {
            toast.success(t("activated", { plan: chosen ? pick(chosen.name, locale) : "" }));
            setForm({ ...form, end: "", note: "" });
          },
        });
      }}
    >
      {save.error && !field && <Alert tone="danger">{message(save.error)}</Alert>}
      <SelectField label={t("plan")} value={form.plan_id} onChange={(e) => setForm({ ...form, plan_id: e.target.value })}>
        {plans.data.map((p) => (
          <option key={p.id} value={p.id}>
            {pick(p.name, locale)}
          </option>
        ))}
      </SelectField>
      {!chosen?.is_default && (
        <>
          <TextField
            label={t("end")}
            hint={t("end_hint")}
            type="date"
            error={field && { message: field.code }}
            value={form.end}
            onChange={(e) => setForm({ ...form, end: e.target.value })}
          />
          <TextField label={t("note")} hint={t("note_hint")} maxLength={500} value={form.note} onChange={(e) => setForm({ ...form, note: e.target.value })} />
        </>
      )}
      <Button type="submit" pending={save.isPending} className="justify-self-start">
        {t("activate")}
      </Button>
    </form>
  );
}

function Access({ organization: o }: { organization: OrganizationDetail }) {
  const t = useTranslations("admin.organizations");
  const message = useErrorMessage();
  const [confirming, setConfirming] = useState(false);
  const save = useSave(o.id, "status", "PATCH");
  const set = (status: OrganizationDetail["status"]) =>
    save.mutate(
      { status },
      {
        onSuccess: () => toast.success(status === "active" ? t("reactivated") : t("suspended_done")),
        onError: (error) => toast.error(message(error)),
        onSettled: () => setConfirming(false),
      },
    );
  if (o.status === "suspended") {
    return (
      <Button variant="secondary" pending={save.isPending} onClick={() => set("active")} className="justify-self-start">
        {t("reactivate")}
      </Button>
    );
  }
  return (
    <>
      <Button variant="danger" onClick={() => setConfirming(true)} className="justify-self-start">
        {t("suspend")}
      </Button>
      <ConfirmDialog
        open={confirming}
        onOpenChange={setConfirming}
        title={t("suspend_title", { organization: o.name })}
        description={t("suspend_body")}
        action={t("suspend")}
        pending={save.isPending}
        onConfirm={() => set("suspended")}
      />
    </>
  );
}
