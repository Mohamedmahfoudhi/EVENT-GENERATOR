import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import { EventHome } from "@/features/events/event-home";

export async function generateMetadata(): Promise<Metadata> {
  return { title: (await getTranslations())("event_tabs.home") };
}

export default function EventHomePage() {
  return <EventHome />;
}
