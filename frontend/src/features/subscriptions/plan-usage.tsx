import { useTranslations } from "next-intl";
import { cn } from "@/lib/cn";
import type { Subscription } from "@/lib/types";
import { limitKeys, usePlanText, used } from "./limits";

/** What is used of each limit. The bar only repeats the numbers beside it. */
export function PlanUsage({ subscription: { plan, usage } }: { subscription: Subscription }) {
  const t = useTranslations("subscription");
  const text = usePlanText();
  const amounts = used(usage);
  return (
    <ul className="border-t border-line">
      {limitKeys.map((key) => {
        const limit = plan[key];
        const full = limit !== null && amounts[key] >= limit;
        return (
          <li key={key} className="grid items-center gap-x-8 gap-y-2 border-b border-line py-3 sm:grid-cols-[1fr_10rem_11rem]">
            <div>
              {t(`limits.${key}`)}
              {key === "max_registrations" && <span className="block text-sm text-muted">{t("fullest")}</span>}
            </div>
            <div aria-hidden className={cn("h-2 overflow-hidden rounded-full bg-door/15", limit === null && "invisible max-sm:hidden")}>
              <div className={cn("h-full", full ? "bg-danger" : "bg-door")} style={{ width: `${Math.min(100, (100 * amounts[key]) / (limit ?? 1))}%` }} />
            </div>
            <span className={cn("text-sm sm:text-end", full ? "font-medium text-danger" : "text-muted")}>
              {limit === null
                ? t("used_unlimited", { n: text.amount(key, amounts[key]) })
                : t("used", { n: text.amount(key, amounts[key]), limit: text.limit(plan, key) })}
            </span>
          </li>
        );
      })}
    </ul>
  );
}
