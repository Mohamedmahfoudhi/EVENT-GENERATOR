"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useTranslations } from "next-intl";
import { useForm } from "react-hook-form";
import { toast } from "sonner";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { TextField } from "@/components/ui/field";
import { Section } from "@/components/ui/section";
import { request } from "@/lib/api";
import { useSubmit } from "@/lib/form";
import { changePasswordSchema } from "@/lib/schemas";

export function PasswordForm() {
  const t = useTranslations();
  const form = useForm({
    resolver: zodResolver(changePasswordSchema),
    defaultValues: { current_password: "", new_password: "" },
  });
  const { errors } = form.formState;
  const { onSubmit, errorMessage, pending } = useSubmit(form, async (values) => {
    await request("/users/me/password", { method: "POST", body: values });
    form.reset();
    toast.success(t("account.password_changed"));
  });
  return (
    <form onSubmit={onSubmit} noValidate>
      <Section title={t("account.password")} description={t("account.password_body")}>
        {errorMessage && <Alert tone="danger">{errorMessage}</Alert>}
        <TextField
          label={t("account.current_password")}
          type="password"
          dir="ltr"
          autoComplete="current-password"
          error={errors.current_password}
          {...form.register("current_password")}
        />
        <TextField
          label={t("auth.new_password")}
          type="password"
          dir="ltr"
          autoComplete="new-password"
          hint={t("auth.password_hint")}
          error={errors.new_password}
          {...form.register("new_password")}
        />
        <Button type="submit" pending={pending} className="justify-self-start">
          {t("account.change_password")}
        </Button>
      </Section>
    </form>
  );
}
