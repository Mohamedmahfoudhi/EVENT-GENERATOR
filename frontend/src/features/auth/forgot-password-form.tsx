"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import Link from "next/link";
import { useTranslations } from "next-intl";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { TextField } from "@/components/ui/field";
import { request } from "@/lib/api";
import { useSubmit } from "@/lib/form";
import { emailSchema } from "@/lib/schemas";

export function ForgotPasswordForm() {
  const t = useTranslations();
  const [sentTo, setSentTo] = useState<string | null>(null);
  const form = useForm({ resolver: zodResolver(emailSchema), defaultValues: { email: "" } });
  const { onSubmit, errorMessage, pending } = useSubmit(form, async (values) => {
    await request("/auth/forgot-password", { method: "POST", body: values });
    setSentTo(values.email);
  });
  return (
    <form onSubmit={onSubmit} noValidate className="grid gap-5">
      {errorMessage && <Alert tone="danger">{errorMessage}</Alert>}
      {sentTo ? (
        <Alert tone="success">{t("auth.forgot.sent", { email: sentTo })}</Alert>
      ) : (
        <>
          <TextField
            label={t("auth.email")}
            type="email"
            dir="ltr"
            autoComplete="username"
            error={form.formState.errors.email}
            {...form.register("email")}
          />
          <Button type="submit" pending={pending}>
            {t("auth.forgot.submit")}
          </Button>
        </>
      )}
      <Link href="/login" className="text-sm text-door underline">
        {t("common.back_to_login")}
      </Link>
    </form>
  );
}
