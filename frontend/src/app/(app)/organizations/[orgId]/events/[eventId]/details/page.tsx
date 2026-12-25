import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import { DetailsForm } from "@/features/events/details-form";

export async function generateMetadata(): Promise<Metadata> {
  return { title: (await getTranslations())("event_tabs.details") };
}

export default function DetailsFormPage() {
  return <DetailsForm />;
}
