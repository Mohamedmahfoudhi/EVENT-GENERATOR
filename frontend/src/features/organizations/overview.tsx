"use client";

import { Check } from "lucide-react";
import Link from "next/link";
import { useTranslations } from "next-intl";
import { can } from "@/components/layout/session";
import { Alert } from "@/components/ui/alert";
import { PageHeader } from "@/components/ui/section";
import { Skeleton } from "@/components/ui/skeleton";
import { useMembers } from "@/features/members/api";
import { cn } from "@/lib/cn";
import { useErrorMessage } from "@/lib/form";
import { PlanNotice } from "@/features/subscriptions/notices";
import { OrganizationStatistics } from "@/features/reports/organization-statistics";
import { useMembership, useOrganization } from "./api";

export function Overview() {
  const t = useTranslations();
  const membership = useMembership();
  const id = membership.organization_id;
  return (
    <>
      <PageHeader
        title={membership.name}
        description={`${t("organization.overview.your_role")}: ${t(`roles.${membership.role}`)}`}
      />
      {can(membership, "subscription.view") && <PlanNotice />}
      {can(membership, "reports.view") && <OrganizationStatistics />}
      {can(membership, "organization.update") && <Checklist id={id} />}
    </>
  );
}

function Checklist({ id }: { id: string }) {
  const t = useTranslations("organization.overview");
  const message = useErrorMessage();
  const organization = useOrganization(id);
  const members = useMembers(id, 1);
  const error = organization.error ?? members.error;
  if (error) return <Alert tone="danger">{message(error)}</Alert>;
  if (!organization.data || !members.data) return <Skeleton className="h-72 max-w-xl" />;

  const o = organization.data;
  const settings = `/organizations/${id}/settings`;
  const items = [
    { key: "complete_logo", done: !!o.logo_url, href: settings },
    { key: "complete_description", done: !!o.description, href: settings },
    { key: "complete_contact", done: !!o.email, href: settings },
    { key: "complete_address", done: !!(o.address_line && o.city), href: settings },
    { key: "complete_team", done: members.data.meta.total > 1, href: `/organizations/${id}/members` },
  ] as const;

  if (items.every((item) => item.done)) return <Alert tone="success">{t("done")}</Alert>;
  return (
    <section className="max-w-xl">
      <h2 className="text-xl">{t("ready")}</h2>
      <p className="mt-1 text-muted">{t("ready_body")}</p>
      <ul className="mt-6 border-t border-line">
        {items.map(({ key, done, href }) => (
          <li key={key} className="border-b border-line">
            <Link href={href} className="flex min-h-14 items-center gap-4 px-1 hover:text-door">
              <span
                className={cn(
                  "grid size-6 shrink-0 place-items-center rounded-full border-2",
                  done ? "border-success bg-success text-white" : "border-line",
                )}
              >
                {done && <Check aria-hidden className="size-4" />}
              </span>
              <span className={cn("flex-1", done && "text-muted")}>{t(key)}</span>
              {done && <span className="text-sm text-success">{t("item_done")}</span>}
            </Link>
          </li>
        ))}
      </ul>
    </section>
  );
}
