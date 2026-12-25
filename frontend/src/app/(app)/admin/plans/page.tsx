import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import { PlanList } from "@/features/admin/plans";

export async function generateMetadata(): Promise<Metadata> {
  return { title: (await getTranslations())("admin.plans.title") };
}

export default function PlanListPage() {
  return <PlanList />;
}
