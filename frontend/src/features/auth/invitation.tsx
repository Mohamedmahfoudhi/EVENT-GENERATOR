"use client";

import { useMutation, useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useTranslations } from "next-intl";
import { useState } from "react";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { request } from "@/lib/api";
import { useErrorMessage } from "@/lib/form";
import { acceptInvitation, lookupInvitation } from "./api";
import { AuthHeading } from "./auth-heading";
import { RegisterForm } from "./register-form";

/** Three cases: signed in with the invited address, signed in with another one, or signed out. */
export function Invitation({ token, signedInAs }: { token: string; signedInAs: string | null }) {
  const t = useTranslations("auth.invitation");
  const roles = useTranslations("roles");
  const router = useRouter();
  const message = useErrorMessage();
  const [registering, setRegistering] = useState(false);
  const invitation = useQuery({ queryKey: ["invitation", token], queryFn: () => lookupInvitation(token), retry: false });
  const accept = useMutation({
    mutationFn: () => acceptInvitation(token),
    onSuccess: ({ organization_id }) => {
      router.replace(`/organizations/${organization_id}`);
      router.refresh();
    },
  });
  const logout = useMutation({
    mutationFn: () => request("/auth/logout", { method: "POST" }),
    onSuccess: () => router.refresh(),
  });

  if (invitation.isPending) return <Skeleton className="h-40" />;
  if (invitation.isError) return <Alert tone="danger">{message(invitation.error)}</Alert>;
  const { email, organization_name: organization, role } = invitation.data;
  if (registering && !signedInAs) return <RegisterForm invitation={{ token, email, organization }} />;

  const loginUrl = `/login?next=${encodeURIComponent(`/invitations/accept?token=${token}`)}`;
  const failure = accept.error ?? logout.error;
  return (
    <>
      <AuthHeading title={t("title", { organization })} body={t("body", { role: roles(role) })} />
      <div className="grid gap-4">
        {failure && <Alert tone="danger">{message(failure)}</Alert>}
        {!signedInAs && (
          <>
            <p className="text-sm text-muted">{t("for", { email })}</p>
            <Button onClick={() => setRegistering(true)}>{t("register")}</Button>
            <Button asChild variant="secondary">
              <Link href={loginUrl}>{t("login")}</Link>
            </Button>
          </>
        )}
        {signedInAs === email && (
          <Button pending={accept.isPending || accept.isSuccess} onClick={() => accept.mutate()}>
            {t("accept")}
          </Button>
        )}
        {signedInAs && signedInAs !== email && (
          <>
            <Alert tone="warning">{t("wrong_account", { email: signedInAs })}</Alert>
            <Button pending={logout.isPending} onClick={() => logout.mutate()}>
              {t("switch")}
            </Button>
          </>
        )}
      </div>
    </>
  );
}
