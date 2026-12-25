import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import { PlatformSettings } from "@/features/admin/settings";

export async function generateMetadata(): Promise<Metadata> {
  return { title: (await getTranslations())("admin.settings.title") };
}

export default function PlatformSettingsPage() {
  return <PlatformSettings />;
}
