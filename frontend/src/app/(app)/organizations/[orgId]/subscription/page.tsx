import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import { Subscription } from "@/features/subscriptions/subscription";
import { getSettings } from "@/lib/settings";

export async function generateMetadata(): Promise<Metadata> {
  return { title: (await getTranslations("subscription"))("title") };
}

export default async function SubscriptionPage() {
  return <Subscription supportEmail={(await getSettings()).support_email} />;
}
