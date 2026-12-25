import type { Metadata } from "next";
import { redirect } from "next/navigation";
import { getTranslations } from "next-intl/server";
import { AuthHeading } from "@/features/auth/auth-heading";
import { RegisterForm } from "@/features/auth/register-form";
import { getSession } from "@/lib/session";
import { getSettings } from "@/lib/settings";

export async function generateMetadata(): Promise<Metadata> {
  return { title: (await getTranslations("auth.register"))("title") };
}

export default async function RegisterPage() {
  if (await getSession()) redirect("/dashboard");
  const settings = await getSettings();
  if (!settings.registrations_open) {
    const t = await getTranslations("auth.register");
    return (
      <>
        <AuthHeading title={t("closed")} body={t("closed_body")} />
        {settings.support_email && (
          <a href={`mailto:${settings.support_email}`} className="font-medium text-door underline">
            <bdi>{settings.support_email}</bdi>
          </a>
        )}
      </>
    );
  }
  return <RegisterForm />;
}
