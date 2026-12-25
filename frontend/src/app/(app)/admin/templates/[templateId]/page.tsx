import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import { TemplateEditor } from "@/features/admin/templates";

export async function generateMetadata(): Promise<Metadata> {
  return { title: (await getTranslations())("admin.templates.title") };
}

export default function TemplateEditorPage() {
  return <TemplateEditor />;
}
