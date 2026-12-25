import { useTranslations } from "next-intl";
import { cn } from "@/lib/cn";
import type { EventStatus } from "@/lib/types";

const tones: Record<EventStatus, string> = {
  draft: "bg-line/60 text-ink",
  published: "bg-success text-white",
  closed: "bg-glaze text-ink",
  completed: "bg-ink text-white",
  cancelled: "bg-danger text-white",
};

export function StatusBadge({ status }: { status: EventStatus }) {
  const t = useTranslations("event_status");
  return <span className={cn("inline-block rounded px-2 py-0.5 text-sm font-medium whitespace-nowrap", tones[status])}>{t(status)}</span>;
}
