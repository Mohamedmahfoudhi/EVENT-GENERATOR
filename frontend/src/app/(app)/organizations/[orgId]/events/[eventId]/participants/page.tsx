import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import { Participants } from "@/features/bookings/participants";

export async function generateMetadata(): Promise<Metadata> {
  return { title: (await getTranslations("event_tabs"))("participants") };
}

export default function Page() {
  return <Participants />;
}
