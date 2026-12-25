"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useRouter } from "next/navigation";
import { useTranslations } from "next-intl";
import { useForm } from "react-hook-form";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { TextField } from "@/components/ui/field";
import { request } from "@/lib/api";
import { useSubmit } from "@/lib/form";
import { resetSchema } from "@/lib/schemas";

export function ResetPasswordForm({ token }: { token: string }) {
  const t = useTranslations("auth");
  const router = useRouter();
  const form = useForm({ resolver: zodResolver(resetSchema), defaultValues: { password: "" } });
  const { onSubmit, errorMessage, pending } = useSubmit(form, async ({ password }) => {
    await request("/auth/reset-password", { method: "POST", body: { token, password } });
    router.replace("/login?notice=reset_done");
  });
  return (
    <form onSubmit={onSubmit} noValidate className="grid gap-5">
      {errorMessage && <Alert tone="danger">{errorMessage}</Alert>}
      <TextField
        label={t("new_password")}
        type="password"
        dir="ltr"
        autoComplete="new-password"
        hint={t("password_hint")}
        error={form.formState.errors.password}
        {...form.register("password")}
      />
      <Button type="submit" pending={pending}>
        {t("reset.submit")}
      </Button>
    </form>
  );
}
