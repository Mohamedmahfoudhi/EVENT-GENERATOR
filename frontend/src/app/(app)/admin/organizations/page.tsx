import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import { OrganizationList } from "@/features/admin/organizations";

export async function generateMetadata(): Promise<Metadata> {
  return { title: (await getTranslations())("admin.organizations.title") };
}

export default function OrganizationListPage() {
  return <OrganizationList />;
}
