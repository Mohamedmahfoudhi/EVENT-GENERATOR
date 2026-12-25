import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import { CheckIn } from "@/features/checkin/check-in";

export async function generateMetadata(): Promise<Metadata> {
  return { title: (await getTranslations("event_tabs"))("check_in") };
}

export default function Page() {
  return <CheckIn />;
}
