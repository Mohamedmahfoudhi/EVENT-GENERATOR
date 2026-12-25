import { useTranslations } from "next-intl";
import type { ComponentProps } from "react";
import { SelectField } from "@/components/ui/field";

const zones = [
  "Africa/Tunis",
  "Africa/Algiers",
  "Africa/Tripoli",
  "Africa/Casablanca",
  "Africa/Cairo",
  "Asia/Riyadh",
  "Asia/Dubai",
  "Europe/Paris",
  "Europe/London",
  "America/Toronto",
  "UTC",
];

export function TimeZoneField({ current, ...props }: { current: string } & Omit<ComponentProps<typeof SelectField>, "label">) {
  const t = useTranslations("event");
  return (
    <SelectField label={t("time_zone")} dir="ltr" {...props}>
      {[...new Set([...zones, current])].map((zone) => (
        <option key={zone} value={zone}>
          {zone.replace("_", " ")}
        </option>
      ))}
    </SelectField>
  );
}
