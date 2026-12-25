import { useState } from "react";
import type { FieldValues, Path, UseFormReturn } from "react-hook-form";
import { useTranslations } from "next-intl";
import { ApiError } from "./api";

/** Returns the translated message for any error. */
export function useErrorMessage() {
  const t = useTranslations("errors");
  return (error: unknown) => {
    const code = error instanceof ApiError ? error.code : "internal_error";
    return t.has(code as "internal_error") ? t(code as "internal_error") : t("internal_error");
  };
}

/**
 * Runs a submission. Field errors from the API go to their fields, and everything else
 * becomes the form error.
 */
export function useSubmit<T extends FieldValues>(form: UseFormReturn<T>, action: (values: T) => Promise<void>) {
  const [error, setError] = useState<ApiError | null>(null);
  const message = useErrorMessage();
  const onSubmit = form.handleSubmit(async (values) => {
    setError(null);
    try {
      await action(values);
    } catch (e) {
      const known = e instanceof ApiError ? e : new ApiError(0, "internal_error");
      // "items[0].name" is written "items.0.name" by the form library.
      const fields = known.fields
        .map((f) => ({ ...f, field: f.field.replace(/\[(\w+)\]/g, ".$1") }))
        .filter((f) => f.field.split(".")[0] in values);
      fields.forEach((f, i) => form.setError(f.field as Path<T>, { message: f.code }, { shouldFocus: i === 0 }));
      if (fields.length === 0) setError(known);
    }
  });
  return { onSubmit, error, errorMessage: error && message(error), pending: form.formState.isSubmitting };
}
