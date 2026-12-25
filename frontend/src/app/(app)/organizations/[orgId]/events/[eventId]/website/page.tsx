import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import { WebsiteEditor } from "@/features/events/website-editor";

export async function generateMetadata(): Promise<Metadata> {
  return { title: (await getTranslations())("event_tabs.website") };
}

export default function WebsiteEditorPage() {
  return <WebsiteEditor />;
}
