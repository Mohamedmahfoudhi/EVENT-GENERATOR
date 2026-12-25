import { redirect } from "next/navigation";
import { getSession } from "@/lib/session";

/** Sends people to their organization, or to the creation of the first one. */
export default async function DashboardPage() {
  const me = await getSession();
  if (!me) redirect("/login");
  const first = me.organizations[0];
  redirect(first ? `/organizations/${first.organization_id}` : "/organizations/new");
}
