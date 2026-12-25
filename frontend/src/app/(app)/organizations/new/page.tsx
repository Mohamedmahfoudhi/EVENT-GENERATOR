import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import { PageHeader } from "@/components/ui/section";
import { CreateOrganizationForm } from "@/features/organizations/create-form";

export async function generateMetadata(): Promise<Metadata> {
  return { title: (await getTranslations("organization.create"))("title") };
}

export default async function NewOrganizationPage() {
  const t = await getTranslations("organization.create");
  return (
    <>
      <PageHeader title={t("title")} description={t("body")} />
      <CreateOrganizationForm />
    </>
  );
}
