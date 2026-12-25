"use client";

import { useTranslations } from "next-intl";
import { useId, type ComponentProps, type ReactNode } from "react";
import { cn } from "@/lib/cn";

export const control =
  "w-full rounded-md border border-line bg-white px-3 text-base text-ink transition-colors hover:border-muted aria-invalid:border-danger disabled:bg-wall disabled:text-muted";

type FieldProps = { label: string; hint?: string; error?: { message?: string } };

type ControlProps = { id: string; "aria-invalid"?: true; "aria-describedby"?: string };

/** Links a label, a hint and a translated error to a form control. */
function Field({ label, hint, error, children }: FieldProps & { children: (props: ControlProps) => ReactNode }) {
  const t = useTranslations("validation");
  const id = useId();
  const code = (error?.message ?? "") as "invalid";
  const note = error ? (t.has(code) ? t(code) : t("invalid")) : hint;
  return (
    <div className="grid gap-1.5">
      <label htmlFor={id} className="text-sm font-medium">
        {label}
      </label>
      {children({ id, "aria-invalid": error ? true : undefined, "aria-describedby": note ? `${id}-note` : undefined })}
      {note && (
        <p id={`${id}-note`} className={cn("text-sm", error ? "text-danger" : "text-muted")}>
          {note}
        </p>
      )}
    </div>
  );
}

export function TextField({ label, hint, error, className, ...props }: FieldProps & ComponentProps<"input">) {
  return (
    <Field label={label} hint={hint} error={error}>
      {(a11y) => <input {...a11y} {...props} className={cn(control, "h-11", className)} />}
    </Field>
  );
}

export function TextArea({ label, hint, error, className, ...props }: FieldProps & ComponentProps<"textarea">) {
  return (
    <Field label={label} hint={hint} error={error}>
      {(a11y) => <textarea rows={4} {...a11y} {...props} className={cn(control, "py-2.5", className)} />}
    </Field>
  );
}

export function SelectField({ label, hint, error, className, ...props }: FieldProps & ComponentProps<"select">) {
  return (
    <Field label={label} hint={hint} error={error}>
      {(a11y) => <select {...a11y} {...props} className={cn(control, "h-11", className)} />}
    </Field>
  );
}
