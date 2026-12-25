"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useLocale, useTranslations } from "next-intl";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { TextField } from "@/components/ui/field";
import { request } from "@/lib/api";
import { useSubmit } from "@/lib/form";
import { registerSchema } from "@/lib/schemas";
import { acceptInvitation, login } from "./api";
import { AuthHeading } from "./auth-heading";

type Props = { invitation?: { token: string; email: string; organization: string } };

export function RegisterForm({ invitation }: Props) {
  const t = useTranslations("auth");
  const locale = useLocale();
  const router = useRouter();
  const [sentTo, setSentTo] = useState<string | null>(null);
  const form = useForm({
    resolver: zodResolver(registerSchema),
    defaultValues: { full_name: "", email: invitation?.email ?? "", password: "" },
  });
  const { errors } = form.formState;
  const { onSubmit, errorMessage, pending } = useSubmit(form, async (values) => {
    await request("/auth/register", {
      method: "POST",
      body: { ...values, locale, invitation_token: invitation?.token },
    });
    if (!invitation) {
      setSentTo(values.email);
      return;
    }
    // The invitation already proves the address, so the person can go straight in.
    await login(values);
    const { organization_id } = await acceptInvitation(invitation.token);
    router.replace(`/organizations/${organization_id}`);
    router.refresh();
  });

  if (sentTo) {
    return (
      <>
        <AuthHeading title={t("check_email.title")} body={t("check_email.body", { email: sentTo })} />
        <p className="text-sm text-muted">{t("check_email.hint")}</p>
      </>
    );
  }
  return (
    <>
      <AuthHeading
        title={t("register.title")}
        body={invitation && t("register.invited", { organization: invitation.organization })}
      />
      <form onSubmit={onSubmit} noValidate className="grid gap-5">
        {errorMessage && <Alert tone="danger">{errorMessage}</Alert>}
        <TextField label={t("full_name")} autoComplete="name" error={errors.full_name} {...form.register("full_name")} />
        <TextField
          label={t("email")}
          type="email"
          dir="ltr"
          autoComplete="username"
          readOnly={!!invitation}
          error={errors.email}
          {...form.register("email")}
        />
        <TextField
          label={t("password")}
          type="password"
          dir="ltr"
          autoComplete="new-password"
          hint={t("password_hint")}
          error={errors.password}
          {...form.register("password")}
        />
        <Button type="submit" pending={pending}>
          {t("register.submit")}
        </Button>
        <p className="border-t border-line pt-5 text-sm text-muted">
          {t("register.have_account")}{" "}
          <Link href="/login" className="font-medium text-door underline">
            {t("register.login")}
          </Link>
        </p>
      </form>
    </>
  );
}
