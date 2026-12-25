import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import { EventList } from "@/features/events/event-list";

export async function generateMetadata(): Promise<Metadata> {
  return { title: (await getTranslations())("events.title") };
}

export default function EventListPage() {
  return <EventList />;
}
