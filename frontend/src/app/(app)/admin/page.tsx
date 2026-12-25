import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import { PlatformOverview } from "@/features/admin/overview";

export async function generateMetadata(): Promise<Metadata> {
  return { title: (await getTranslations())("nav.administration") };
}

export default function PlatformOverviewPage() {
  return <PlatformOverview />;
}
