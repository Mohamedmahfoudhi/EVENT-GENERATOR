import Link from "next/link";
import { useTranslations } from "next-intl";
import { Logo } from "@/components/brand/logo";
import { Button } from "@/components/ui/button";

export default function NotFound() {
  const t = useTranslations("not_found");
  return (
    <main className="grid min-h-dvh place-content-center justify-items-start gap-4 bg-wall p-6">
      <Logo />
      <h1 className="mt-6 text-3xl">{t("title")}</h1>
      <p className="text-muted">{t("body")}</p>
      <Button asChild>
        <Link href="/dashboard">{t("action")}</Link>
      </Button>
    </main>
  );
}
