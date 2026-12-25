import { notFound } from "next/navigation";
import { getTranslations } from "next-intl/server";
import { Alert } from "@/components/ui/alert";
import { getSession } from "@/lib/session";

export default async function OrganizationLayout({ children, params }: LayoutProps<"/organizations/[orgId]">) {
  const [{ orgId }, me, t] = await Promise.all([params, getSession(), getTranslations("organization")]);
  const membership = me?.organizations.find((o) => o.organization_id === orgId);
  if (!membership) notFound();
  return (
    <>
      {membership.status === "suspended" && (
        <div className="mb-8">
          <Alert tone="warning">{t("suspended")}</Alert>
        </div>
      )}
      {children}
    </>
  );
}
