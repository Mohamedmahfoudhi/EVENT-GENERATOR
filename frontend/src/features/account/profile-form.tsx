"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useRouter } from "next/navigation";
import { useTranslations } from "next-intl";
import { useForm } from "react-hook-form";
import { toast } from "sonner";
import { useSession } from "@/components/layout/session";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { SelectField, TextField } from "@/components/ui/field";
import { Section } from "@/components/ui/section";
import { localeNames, locales } from "@/i18n/config";
import { setLocale } from "@/i18n/set-locale";
import { request } from "@/lib/api";
import { useSubmit } from "@/lib/form";
import { accountSchema } from "@/lib/schemas";

export function ProfileForm() {
  const t = useTranslations();
  const router = useRouter();
  const { user } = useSession();
  const form = useForm({
    resolver: zodResolver(accountSchema),
    defaultValues: { full_name: user.full_name, locale: user.locale },
  });
  const { onSubmit, errorMessage, pending } = useSubmit(form, async (values) => {
    await request("/users/me", { method: "PUT", body: values });
    form.reset(values);
    setLocale(values.locale);
    router.refresh();
    toast.success(t("common.saved"));
  });
  return (
    <form onSubmit={onSubmit} noValidate>
      <Section title={t("account.profile")} description={t("account.profile_body")}>
        {errorMessage && <Alert tone="danger">{errorMessage}</Alert>}
        <TextField
          label={t("auth.full_name")}
          autoComplete="name"
          error={form.formState.errors.full_name}
          {...form.register("full_name")}
        />
        <SelectField label={t("common.language")} {...form.register("locale")}>
          {locales.map((l) => (
            <option key={l} value={l}>
              {localeNames[l]}
            </option>
          ))}
        </SelectField>
        <Button type="submit" pending={pending} disabled={!form.formState.isDirty} className="justify-self-start">
          {t("common.save")}
        </Button>
      </Section>
    </form>
  );
}
