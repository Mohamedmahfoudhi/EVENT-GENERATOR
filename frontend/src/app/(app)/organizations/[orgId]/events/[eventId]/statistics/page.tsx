import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import { EventStatistics } from "@/features/reports/event-statistics";

export async function generateMetadata(): Promise<Metadata> {
  return { title: (await getTranslations("event_tabs"))("statistics") };
}

export default function Page() {
  return <EventStatistics />;
}
