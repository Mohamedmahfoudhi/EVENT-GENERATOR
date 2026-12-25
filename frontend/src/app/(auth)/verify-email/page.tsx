import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import { Alert } from "@/components/ui/alert";
import { AuthHeading } from "@/features/auth/auth-heading";
import { VerifyEmail } from "@/features/auth/verify-email";

export async function generateMetadata(): Promise<Metadata> {
  return { title: (await getTranslations("auth.verify"))("title") };
}

export default async function VerifyEmailPage({ searchParams }: PageProps<"/verify-email">) {
  const { token } = await searchParams;
  const t = await getTranslations("auth");
  return (
    <>
      <AuthHeading title={t("verify.title")} body={t("verify.body")} />
      {typeof token === "string" ? <VerifyEmail token={token} /> : <Alert tone="danger">{t("missing_token")}</Alert>}
    </>
  );
}
