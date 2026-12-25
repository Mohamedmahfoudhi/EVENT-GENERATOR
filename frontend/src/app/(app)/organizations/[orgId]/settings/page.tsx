import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import { PageHeader } from "@/components/ui/section";
import { OrganizationSettings } from "@/features/organizations/settings";

export async function generateMetadata(): Promise<Metadata> {
  return { title: (await getTranslations("organization.settings"))("title") };
}

export default async function SettingsPage() {
  const t = await getTranslations("organization.settings");
  return (
    <>
      <PageHeader title={t("title")} />
      <OrganizationSettings />
    </>
  );
}
