"use client";

import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import Link from "next/link";
import { useLocale, useTranslations } from "next-intl";
import { useState } from "react";
import { toast } from "sonner";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import { PageHeader } from "@/components/ui/section";
import { Skeleton } from "@/components/ui/skeleton";
import { DailyTickets, Figure, Figures, PeriodSelect } from "@/features/reports/parts";
import { useFormat } from "@/i18n/use-format";
import { request, requestData } from "@/lib/api";
import { cn } from "@/lib/cn";
import { useErrorMessage } from "@/lib/form";
import { pick } from "@/lib/text";
import type { PlanRequest, PlatformStats } from "@/lib/types";

export function PlatformOverview() {
  const t = useTranslations("admin.overview");
  const locale = useLocale();
  const format = useFormat();
  const message = useErrorMessage();
  const [days, setDays] = useState(30);
  const { data, error, isPlaceholderData } = useQuery({
    queryKey: ["admin", "statistics", days],
    queryFn: ({ signal }) => requestData<PlatformStats>(`/admin/statistics?days=${days}`, { signal }),
    placeholderData: keepPreviousData,
  });
  const recent = (n: number) => t("new", { n: format.number(n), days: format.number(days) });
  return (
    <>
      <PageHeader title={t("title")} />
      <Requests />
      {error ? (
        <Alert tone="danger">{message(error)}</Alert>
      ) : !data ? (
        <Skeleton className="h-96" />
      ) : (
        <div className={cn("grid max-w-4xl grid-cols-[minmax(0,1fr)] gap-10", isPlaceholderData && "opacity-60")}>
          <PeriodSelect value={days} onChange={setDays} />
          <Figures>
            <Figure label={t("organizations")} value={format.number(data.organizations)} note={recent(data.new_organizations)} />
            <Figure label={t("users")} value={format.number(data.users)} note={recent(data.new_users)} />
            <Figure label={t("upcoming")} value={format.number(data.upcoming)} />
            <Figure label={t("tickets")} value={format.number(data.tickets)} />
          </Figures>
          <DailyTickets daily={data.daily} />
          <section>
            <h2 className="text-xl">{t("by_plan")}</h2>
            <ul className="mt-3 border-t border-line">
              {data.plans.map((plan) => (
                <li key={plan.id} className="flex justify-between gap-6 border-b border-line py-3">
                  <span>{pick(plan.name, locale)}</span>
                  <span className="text-muted">{t("organization_count", { count: plan.organizations, n: format.number(plan.organizations) })}</span>
                </li>
              ))}
            </ul>
          </section>
        </div>
      )}
    </>
  );
}

function Requests() {
  const t = useTranslations("admin.overview");
  const locale = useLocale();
  const format = useFormat();
  const message = useErrorMessage();
  const client = useQueryClient();
  const [declining, setDeclining] = useState<PlanRequest | null>(null);
  const { data, error } = useQuery({
    queryKey: ["admin", "requests"],
    queryFn: ({ signal }) => requestData<PlanRequest[]>("/admin/subscription-requests", { signal }),
    staleTime: 0,
  });
  const decline = useMutation({
    mutationFn: (r: PlanRequest) => request(`/admin/subscription-requests/${r.id}/decline`, { method: "POST" }),
    onSuccess: () => toast.success(t("declined")),
    onError: (e) => toast.error(message(e)),
    onSettled: () => {
      setDeclining(null);
      return client.invalidateQueries({ queryKey: ["admin"] });
    },
  });
  if (error) return <Alert tone="danger">{message(error)}</Alert>;
  if (!data?.length) return null;
  return (
    <section className="mb-12 max-w-4xl">
      <h2 className="text-xl">{t("requests")}</h2>
      <ul className="mt-3 border-t border-line">
        {data.map((r) => (
          <li key={r.id} className="flex flex-wrap items-center gap-x-6 gap-y-3 border-b border-line py-4">
            <div className="min-w-0 flex-1 basis-72">
              <p className="font-medium break-words">{t("wants", { organization: r.organization_name, plan: pick(r.plan_name, locale) })}</p>
              <p className="text-sm text-muted">
                <bdi>{r.requested_by}</bdi>, {format.dateTime(new Date(r.created_at), { dateStyle: "medium" })}
              </p>
              <p className="text-sm break-all text-muted">
                <bdi>{r.email}</bdi>
              </p>
              {r.message && (
                <p dir="auto" className="mt-1 text-sm break-words whitespace-pre-line">
                  {r.message}
                </p>
              )}
            </div>
            <Button asChild size="sm">
              <Link href={`/admin/organizations/${r.organization_id}?plan=${r.plan_id}`}>{t("answer")}</Link>
            </Button>
            <Button size="sm" variant="ghost" onClick={() => setDeclining(r)}>
              {t("decline")}
            </Button>
          </li>
        ))}
      </ul>
      <ConfirmDialog
        open={!!declining}
        onOpenChange={(open) => !open && setDeclining(null)}
        title={t("decline_title")}
        description={t("decline_body", { organization: declining?.organization_name ?? "" })}
        action={t("decline")}
        pending={decline.isPending}
        onConfirm={() => decline.mutate(declining!)}
      />
    </section>
  );
}
