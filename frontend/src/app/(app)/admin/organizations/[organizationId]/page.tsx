import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import { OrganizationAccount } from "@/features/admin/organization";

export async function generateMetadata(): Promise<Metadata> {
  return { title: (await getTranslations())("admin.organizations.title") };
}

export default function OrganizationAccountPage() {
  return <OrganizationAccount />;
}
