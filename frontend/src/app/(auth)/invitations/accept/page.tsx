import { getTranslations } from "next-intl/server";
import { Alert } from "@/components/ui/alert";
import { Invitation } from "@/features/auth/invitation";
import { getSession } from "@/lib/session";

export default async function InvitationPage({ searchParams }: PageProps<"/invitations/accept">) {
  const { token } = await searchParams;
  const [t, session] = await Promise.all([getTranslations("auth"), getSession()]);
  if (typeof token !== "string") return <Alert tone="danger">{t("missing_token")}</Alert>;
  return <Invitation token={token} signedInAs={session?.user.email ?? null} />;
}
