"use client";

import Link from "next/link";
import { useTranslations } from "next-intl";
import { can } from "@/components/layout/session";
import { Alert } from "@/components/ui/alert";
import { useMembership } from "@/features/organizations/api";
import { useFormat } from "@/i18n/use-format";
import { useSubscription } from "./api";
import { reached } from "./limits";

/** Days before the end of a plan when its organization is told. */
const warnDays = 14;
export const endsSoon = (endsAt: string | null) => !!endsAt && Date.parse(endsAt) - Date.now() < warnDays * 86_400_000;

function SubscriptionLink() {
  const t = useTranslations("subscription");
  const membership = useMembership();
  if (!can(membership, "subscription.view")) return null;
  return (
    <Link href={`/organizations/${membership.organization_id}/subscription`} className="font-medium underline">
      {t("see")}
    </Link>
  );
}

/** Replaces the statistics when the plan does not include them. */
export function NoAnalytics() {
  const t = useTranslations("subscription");
  return (
    <div className="mb-10 max-w-xl">
      <Alert>
        {t("no_analytics")} <SubscriptionLink />
      </Alert>
    </div>
  );
}

/** Tells an admin what is about to stop them, before it does. */
export function PlanNotice() {
  const t = useTranslations("subscription");
  const format = useFormat();
  const { data } = useSubscription(useMembership().organization_id);
  if (!data) return null;
  const full = reached(data);
  if (full.length === 0 && !endsSoon(data.ends_at)) return null;
  return (
    <div className="mb-10 max-w-xl">
      <Alert tone="warning">
        {endsSoon(data.ends_at) && <p>{t("ends_soon", { date: format.dateTime(new Date(data.ends_at!), { dateStyle: "long" }) })}</p>}
        {full.map((key) => (
          <p key={key}>{t(`full.${key}`)}</p>
        ))}
        <SubscriptionLink />
      </Alert>
    </div>
  );
}
