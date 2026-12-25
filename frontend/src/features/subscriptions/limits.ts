import { useTranslations } from "next-intl";
import { useFormat } from "@/i18n/use-format";
import type { Plan, Subscription } from "@/lib/types";

export const limitKeys = ["max_published_events", "max_members", "max_registrations", "max_storage_mb"] as const;
export type LimitKey = (typeof limitKeys)[number];

const megabyte = 1_000_000;

/** Usage in the unit of its limit, so that the two can be compared. */
export const used = (usage: Subscription["usage"]): Record<LimitKey, number> => ({
  max_published_events: usage.published_events,
  max_members: usage.members,
  max_registrations: usage.registrations,
  max_storage_mb: usage.storage_bytes / megabyte,
});

export const reached = ({ plan, usage }: Subscription) => limitKeys.filter((k) => plan[k] !== null && used(usage)[k] >= plan[k]!);

/** Writes amounts, prices and what a plan contains. */
export function usePlanText() {
  const t = useTranslations("subscription");
  const format = useFormat();
  const amount = (key: LimitKey, value: number) => {
    if (key !== "max_storage_mb") return format.number(value);
    return value >= 1000
      ? t("gigabytes", { n: format.number(value / 1000, { maximumFractionDigits: 1 }) })
      : t("megabytes", { n: format.number(value, { maximumFractionDigits: value < 10 ? 1 : 0 }) });
  };
  const limit = (plan: Plan, key: LimitKey) => (plan[key] === null ? t("unlimited") : amount(key, plan[key]));
  const price = (plan: Plan) => {
    if (plan.price_millimes === null) return t("on_request");
    if (plan.price_millimes === 0) return t("free");
    return t("per_month", { price: format.number(plan.price_millimes / 1000, { minimumFractionDigits: 0, maximumFractionDigits: 3 }) });
  };
  return { amount, limit, price };
}
