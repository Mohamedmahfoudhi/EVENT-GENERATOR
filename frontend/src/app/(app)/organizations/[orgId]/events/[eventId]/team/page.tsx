import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import { Assignments } from "@/features/events/assignments";

export async function generateMetadata(): Promise<Metadata> {
  return { title: (await getTranslations())("event_tabs.team") };
}

export default function AssignmentsPage() {
  return <Assignments />;
}
