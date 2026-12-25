import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import { ProgramEditor } from "@/features/events/program";

export async function generateMetadata(): Promise<Metadata> {
  return { title: (await getTranslations())("event_tabs.program") };
}

export default function ProgramEditorPage() {
  return <ProgramEditor />;
}
