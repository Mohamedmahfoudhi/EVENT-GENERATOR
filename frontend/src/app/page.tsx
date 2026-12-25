import Link from "next/link";
import { getTranslations } from "next-intl/server";
import { Door } from "@/components/brand/door";
import { Logo } from "@/components/brand/logo";
import { Plaque } from "@/components/brand/plaque";
import { LanguageSelect } from "@/components/layout/language-select";
import { Button } from "@/components/ui/button";
import { getSession } from "@/lib/session";

export default async function Home() {
  const [t, session] = await Promise.all([getTranslations("landing"), getSession()]);
  return (
    <div className="flex min-h-dvh flex-col overflow-hidden bg-wall">
      <header className="mx-auto flex w-full max-w-6xl items-center justify-between px-4 py-5 sm:px-8">
        <Logo />
        <div className="flex items-center gap-4">
          <Link href="/events" className="text-sm font-medium text-door hover:underline">
            {t("browse")}
          </Link>
          <LanguageSelect />
        </div>
      </header>
      <main className="mx-auto grid w-full max-w-6xl flex-1 gap-10 px-4 sm:px-8 lg:grid-cols-[1fr_30rem]">
        <div className="self-center pt-6 lg:pb-24">
          <h1 className="max-w-[14ch] text-5xl leading-[1.1] sm:text-6xl">{t("title")}</h1>
          <p className="mt-6 max-w-[48ch] text-lg leading-relaxed text-muted">{t("body")}</p>
          <div className="mt-8 flex flex-wrap gap-3">
            {session ? (
              <Button asChild>
                <Link href="/dashboard">{t("dashboard")}</Link>
              </Button>
            ) : (
              <>
                <Button asChild>
                  <Link href="/register">{t("cta")}</Link>
                </Button>
                <Button asChild variant="secondary">
                  <Link href="/login">{t("login")}</Link>
                </Button>
              </>
            )}
          </div>
          <p className="mt-8 text-sm text-muted">{t("languages")}</p>
        </div>
        <div className="flex flex-col items-center justify-end gap-6">
          <Plaque slug="ai-conference-tunisia-2027" label={t("plaque")} />
          <Door className="w-full max-w-sm lg:max-w-none" />
        </div>
      </main>
    </div>
  );
}
