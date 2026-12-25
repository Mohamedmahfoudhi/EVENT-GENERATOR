import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import { TicketTypes } from "@/features/bookings/ticket-types";

export async function generateMetadata(): Promise<Metadata> {
  return { title: (await getTranslations("event_tabs"))("tickets") };
}

export default function Page() {
  return <TicketTypes />;
}
