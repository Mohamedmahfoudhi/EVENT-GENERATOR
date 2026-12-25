"use client";

import { useMutation } from "@tanstack/react-query";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useTranslations } from "next-intl";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { request } from "@/lib/api";
import { useErrorMessage } from "@/lib/form";

/** Asks for a click, because mail scanners open links and would use the token. */
export function VerifyEmail({ token }: { token: string }) {
  const t = useTranslations();
  const router = useRouter();
  const message = useErrorMessage();
  const verify = useMutation({
    mutationFn: () => request("/auth/verify-email", { method: "POST", body: { token } }),
    onSuccess: () => router.replace("/login?notice=verified"),
  });
  if (verify.isError) {
    return (
      <div className="grid gap-5">
        <Alert tone="danger">{message(verify.error)}</Alert>
        <Link href="/login" className="text-door underline">
          {t("common.back_to_login")}
        </Link>
      </div>
    );
  }
  return (
    <Button className="w-full" pending={verify.isPending || verify.isSuccess} onClick={() => verify.mutate()}>
      {t("auth.verify.submit")}
    </Button>
  );
}
