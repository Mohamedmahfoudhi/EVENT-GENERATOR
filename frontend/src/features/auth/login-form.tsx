"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useTranslations } from "next-intl";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { TextField } from "@/components/ui/field";
import { request } from "@/lib/api";
import { useSubmit } from "@/lib/form";
import { loginSchema } from "@/lib/schemas";
import { login } from "./api";

export function LoginForm({ next, notice }: { next: string; notice?: "verified" | "reset_done" }) {
  const t = useTranslations("auth");
  const router = useRouter();
  const [resent, setResent] = useState(false);
  const form = useForm({ resolver: zodResolver(loginSchema), defaultValues: { email: "", password: "" } });
  const { errors } = form.formState;
  const submit = useSubmit(form, async (values) => {
    await login(values);
    router.replace(next);
    router.refresh();
  });
  const resend = useSubmit(form, async ({ email }) => {
    await request("/auth/resend-verification", { method: "POST", body: { email } });
    setResent(true);
  });
  const failure = resend.errorMessage ?? submit.errorMessage;

  return (
    <form onSubmit={submit.onSubmit} noValidate className="grid gap-5">
      {notice && !failure && <Alert tone="success">{t(`login.${notice}`)}</Alert>}
      {failure && !resent && (
        <Alert tone="danger">
          <p>{failure}</p>
          {submit.error?.code === "email_not_verified" && (
            <button type="button" onClick={resend.onSubmit} className="mt-2 font-medium text-door underline">
              {t("login.resend")}
            </button>
          )}
        </Alert>
      )}
      {resent && <Alert>{t("login.resent")}</Alert>}
      <TextField label={t("email")} type="email" dir="ltr" autoComplete="username" error={errors.email} {...form.register("email")} />
      <TextField
        label={t("password")}
        type="password"
        dir="ltr"
        autoComplete="current-password"
        error={errors.password}
        {...form.register("password")}
      />
      <Button type="submit" pending={submit.pending}>
        {t("login.submit")}
      </Button>
      <Link href="/forgot-password" className="justify-self-start text-sm text-door underline">
        {t("login.forgot")}
      </Link>
      <p className="border-t border-line pt-5 text-sm text-muted">
        {t("login.no_account")}{" "}
        <Link href="/register" className="font-medium text-door underline">
          {t("login.register")}
        </Link>
      </p>
    </form>
  );
}
