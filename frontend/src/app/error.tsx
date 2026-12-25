"use client";

import { useTranslations } from "next-intl";
import { Button } from "@/components/ui/button";

export default function ErrorPage({ reset }: { error: Error; reset: () => void }) {
  const t = useTranslations();
  return (
    <main className="grid min-h-dvh place-content-center justify-items-start gap-4 p-6">
      <h1 className="text-3xl">{t("error_page.title")}</h1>
      <p className="text-muted">{t("errors.internal_error")}</p>
      <Button onClick={reset}>{t("common.retry")}</Button>
    </main>
  );
}
