import type { Metadata } from "next";
import { notFound, redirect } from "next/navigation";
import { getLocale, getTranslations } from "next-intl/server";
import { pageLocale } from "@/features/site/languages";
import { defaultPage } from "@/features/site/default-page";
import { SitePage } from "@/features/site/site-page";
import { serverGet } from "@/lib/server-api";
import { getSession } from "@/lib/session";
import type { PublicEvent } from "@/lib/types";

export async function generateMetadata(): Promise<Metadata> {
  return { title: (await getTranslations("site"))("preview"), robots: { index: false } };
}

/** Shows a page to the team before it is public. */
export default async function PreviewPage({ params }: PageProps<"/preview/[eventId]">) {
  const [{ eventId }, me, t, locale] = await Promise.all([params, getSession(), getTranslations("site"), getLocale()]);
  if (!me) redirect(`/login?next=${encodeURIComponent(`/preview/${eventId}`)}`);
  const event = (await serverGet<{ data: PublicEvent }>(`/events/${encodeURIComponent(eventId)}/preview`))?.data;
  if (!event) notFound();
  return (
    <>
      {event.status === "draft" && <p className="bg-glaze px-4 py-2 text-center text-sm font-medium text-ink">{t("preview_note")}</p>}
      <SitePage data={{ ...event, page: defaultPage, images: {} }} locale={pageLocale(event, locale)} query="" />
    </>
  );
}
