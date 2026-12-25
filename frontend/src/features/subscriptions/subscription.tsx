"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useLocale, useTranslations } from "next-intl";
import { useState, type ReactNode } from "react";
import { toast } from "sonner";
import { can } from "@/components/layout/session";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Dialog } from "@/components/ui/dialog";
import { TextArea } from "@/components/ui/field";
import { PageHeader } from "@/components/ui/section";
import { Skeleton } from "@/components/ui/skeleton";
import { useMembership } from "@/features/organizations/api";
import { useFormat } from "@/i18n/use-format";
import { request } from "@/lib/api";
import { useErrorMessage } from "@/lib/form";
import { pick } from "@/lib/text";
import type { Plan, Subscription as Data } from "@/lib/types";
import { subscriptionKey, useSubscription } from "./api";
import { limitKeys, usePlanText } from "./limits";
import { PlanUsage } from "./plan-usage";

export function Subscription({ supportEmail }: { supportEmail: string }) {
  const t = useTranslations("subscription");
  const message = useErrorMessage();
  const membership = useMembership();
  const { data, error } = useSubscription(membership.organization_id);
  return (
    <>
      <PageHeader title={t("title")} />
      {error ? (
        <Alert tone="danger">{message(error)}</Alert>
      ) : !data ? (
        <Skeleton className="h-96" />
      ) : (
        <Content data={data} orgId={membership.organization_id} manage={can(membership, "subscription.manage")} />
      )}
      {supportEmail && (
        <p className="mt-10 text-sm text-muted">
          {t("support")}{" "}
          <a href={`mailto:${supportEmail}`} className="font-medium text-door underline">
            <bdi>{supportEmail}</bdi>
          </a>
        </p>
      )}
    </>
  );
}

function Content({ data, orgId, manage }: { data: Data; orgId: string; manage: boolean }) {
  const t = useTranslations("subscription");
  const locale = useLocale();
  const format = useFormat();
  const message = useErrorMessage();
  const client = useQueryClient();
  const [asking, setAsking] = useState<Plan | null>(null);
  const [note, setNote] = useState("");
  const refresh = () => client.invalidateQueries({ queryKey: subscriptionKey(orgId) });
  const path = `/organizations/${orgId}/subscription/request`;
  const ask = useMutation({
    mutationFn: (plan: Plan) => request(path, { method: "POST", body: { plan_id: plan.id, message: note } }),
    onSuccess: () => {
      toast.success(t("asked"));
      setAsking(null);
      setNote("");
    },
    onSettled: refresh,
  });
  const withdraw = useMutation({
    mutationFn: () => request(path, { method: "DELETE" }),
    onSuccess: () => toast.success(t("withdrawn")),
    onError: (error) => toast.error(message(error)),
    onSettled: refresh,
  });
  const requested = data.request && data.offered.find((p) => p.id === data.request!.plan_id);
  return (
    <div className="grid grid-cols-[minmax(0,1fr)] gap-12">
      {data.request && (
        <Alert>
          <div className="flex flex-wrap items-center justify-between gap-3">
            <span>{t("waiting", { plan: requested ? pick(requested.name, locale) : "–" })}</span>
            {manage && (
              <Button size="sm" variant="secondary" pending={withdraw.isPending} onClick={() => withdraw.mutate()}>
                {t("withdraw")}
              </Button>
            )}
          </div>
        </Alert>
      )}
      <section>
        <h2 className="text-xl">{t("current", { plan: pick(data.plan.name, locale) })}</h2>
        <p className="mt-1 text-muted">
          {data.ends_at ? t("until", { date: format.dateTime(new Date(data.ends_at), { dateStyle: "long" }) }) : pick(data.plan.description, locale)}
        </p>
        <div className="mt-5 max-w-3xl">
          <PlanUsage subscription={data} />
        </div>
        <p className="mt-3 max-w-[70ch] text-sm text-muted">{t("only_new")}</p>
      </section>
      <section>
        <h2 className="text-xl">{t("plans")}</h2>
        <p className="mt-1 text-muted">{t("plans_body")}</p>
        <ul className="mt-5 grid border-t-2 border-ink md:grid-cols-[repeat(auto-fit,minmax(15rem,1fr))]">
          {data.offered.map((plan) => (
            <PlanColumn key={plan.id} plan={plan}>
              {plan.id === data.plan.id ? (
                <p className="flex h-11 items-center font-medium text-success">{t("yours")}</p>
              ) : (
                manage &&
                !data.request && (
                  <Button variant="secondary" onClick={() => setAsking(plan)}>
                    {t("ask", { plan: pick(plan.name, locale) })}
                  </Button>
                )
              )}
            </PlanColumn>
          ))}
        </ul>
      </section>
      <Dialog
        open={!!asking}
        onOpenChange={(open) => !open && setAsking(null)}
        title={t("ask_title", { plan: asking ? pick(asking.name, locale) : "" })}
        description={t("ask_body")}
      >
        <form
          className="grid gap-5"
          onSubmit={(e) => {
            e.preventDefault();
            ask.mutate(asking!);
          }}
        >
          {ask.error && <Alert tone="danger">{message(ask.error)}</Alert>}
          <TextArea label={t("message")} hint={t("message_hint")} maxLength={1000} value={note} onChange={(e) => setNote(e.target.value)} />
          <Button type="submit" pending={ask.isPending}>
            {t("send")}
          </Button>
        </form>
      </Dialog>
    </div>
  );
}

function PlanColumn({ plan, children }: { plan: Plan; children: ReactNode }) {
  const t = useTranslations("subscription");
  const locale = useLocale();
  const text = usePlanText();
  return (
    <li className="flex flex-col gap-4 border-b border-line py-6 md:border-e md:px-6 md:first:ps-0 md:last:border-e-0">
      <div>
        <h3 className="text-lg font-semibold">{pick(plan.name, locale)}</h3>
        <p>{text.price(plan)}</p>
        <p className="mt-2 text-sm text-muted">{pick(plan.description, locale)}</p>
      </div>
      <dl className="grid flex-1 content-start gap-2 text-sm">
        {limitKeys.map((key) => (
          <div key={key} className="flex justify-between gap-4">
            <dt className="text-muted">{t(`limits.${key}`)}</dt>
            <dd className="shrink-0 font-medium">{text.limit(plan, key)}</dd>
          </div>
        ))}
        {(["analytics", "custom_branding"] as const).map((key) => (
          <div key={key} className="flex justify-between gap-4">
            <dt className="text-muted">{t(`limits.${key}`)}</dt>
            <dd className="shrink-0 font-medium">{plan[key] ? t("included") : t("not_included")}</dd>
          </div>
        ))}
      </dl>
      {children}
    </li>
  );
}
