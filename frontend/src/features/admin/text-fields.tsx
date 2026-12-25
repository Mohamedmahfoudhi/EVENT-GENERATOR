import { TextField } from "@/components/ui/field";
import { direction, localeNames, locales } from "@/i18n/config";
import type { Text } from "@/lib/types";

type Props = { label: string; value: Text; onChange: (value: Text) => void; maxLength: number; error?: { message?: string } };

/** One field per language. */
export function TextFields({ label, value, onChange, maxLength, error }: Props) {
  return locales.map((l, i) => (
    <TextField
      key={l}
      label={`${label} (${localeNames[l]})`}
      dir={direction(l)}
      lang={l}
      maxLength={maxLength}
      error={i === 0 ? error : undefined}
      value={value[l] ?? ""}
      onChange={(e) => onChange({ ...value, [l]: e.target.value })}
    />
  ));
}
