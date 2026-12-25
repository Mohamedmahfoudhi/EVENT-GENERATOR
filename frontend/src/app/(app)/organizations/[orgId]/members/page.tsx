import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import { Team } from "@/features/members/team";

export async function generateMetadata(): Promise<Metadata> {
  return { title: (await getTranslations("members"))("title") };
}

export default function MembersPage() {
  return <Team />;
}
