import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import { Alert } from "@/components/ui/alert";
import { AuthHeading } from "@/features/auth/auth-heading";
import { ResetPasswordForm } from "@/features/auth/reset-password-form";

export async function generateMetadata(): Promise<Metadata> {
  return { title: (await getTranslations("auth.reset"))("title") };
}

export default async function ResetPasswordPage({ searchParams }: PageProps<"/reset-password">) {
  const { token } = await searchParams;
  const t = await getTranslations("auth");
  return (
    <>
      <AuthHeading title={t("reset.title")} body={t("reset.body")} />
      {typeof token === "string" ? <ResetPasswordForm token={token} /> : <Alert tone="danger">{t("missing_token")}</Alert>}
    </>
  );
}
