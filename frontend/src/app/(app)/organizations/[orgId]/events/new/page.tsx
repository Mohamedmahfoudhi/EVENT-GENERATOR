import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import { PageHeader } from "@/components/ui/section";
import { CreateWizard } from "@/features/events/create-wizard";

export async function generateMetadata(): Promise<Metadata> {
  return { title: (await getTranslations("events"))("create") };
}

export default async function NewEventPage() {
  const t = await getTranslations("events");
  return (
    <>
      <PageHeader title={t("create")} description={t("create_body")} />
      <CreateWizard />
    </>
  );
}
