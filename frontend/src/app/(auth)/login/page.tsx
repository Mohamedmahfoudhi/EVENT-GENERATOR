import type { Metadata } from "next";
import { redirect } from "next/navigation";
import { getTranslations } from "next-intl/server";
import { AuthHeading } from "@/features/auth/auth-heading";
import { LoginForm } from "@/features/auth/login-form";
import { safeNext } from "@/lib/safe-next";
import { getSession } from "@/lib/session";

export async function generateMetadata(): Promise<Metadata> {
  return { title: (await getTranslations("auth.login"))("title") };
}

export default async function LoginPage({ searchParams }: PageProps<"/login">) {
  const { next, notice } = await searchParams;
  const target = safeNext(typeof next === "string" ? next : null);
  if (await getSession()) redirect(target);
  const t = await getTranslations("auth.login");
  return (
    <>
      <AuthHeading title={t("title")} />
      <LoginForm next={target} notice={notice === "verified" || notice === "reset_done" ? notice : undefined} />
    </>
  );
}
