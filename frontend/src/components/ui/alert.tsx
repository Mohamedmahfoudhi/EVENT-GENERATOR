import type { ReactNode } from "react";
import { cn } from "@/lib/cn";

const tones = {
  info: "border-door bg-wall",
  success: "border-success bg-success/8",
  warning: "border-glaze bg-glaze/15",
  danger: "border-danger bg-danger/6",
};

export function Alert({ tone = "info", children }: { tone?: keyof typeof tones; children: ReactNode }) {
  return (
    <div role={tone === "danger" ? "alert" : "status"} className={cn("border-s-4 px-4 py-3 text-sm", tones[tone])}>
      {children}
    </div>
  );
}
