import type { Metadata } from "next";
import { notFound, permanentRedirect } from "next/navigation";
import { getLocale } from "next-intl/server";
import { cache } from "react";
import { languages, pageLocale } from "@/features/site/languages";
import { StructuredData } from "@/features/site/structured-data";
import { SitePage } from "@/features/site/site-page";
import { serverGet } from "@/lib/server-api";
import type { SiteData } from "@/lib/types";

type Props = PageProps<"/e/[slug]">;

const load = cache(async (slug: string, key: string, invite: string) => {
  const query = new URLSearchParams({ key, invite });
  return (await serverGet<{ data: SiteData }>(`/public/events/${encodeURIComponent(slug)}?${query}`))?.data ?? null;
});

async function read({ params, searchParams }: Props) {
  const [{ slug }, { key, invite }] = await Promise.all([params, searchParams]);
  const event = await load(slug, typeof key === "string" ? key : "", typeof invite === "string" ? invite : "");
  return { slug, event };
}

export async function generateMetadata(props: Props): Promise<Metadata> {
  const { event } = await read(props);
  if (!event) return {};
  const locale = pageLocale(event, await getLocale());
  const text = event.translations[locale]!;
  const title = text.seo_title || text.title;
  const description = text.seo_description || text.summary || text.description.slice(0, 170);
  const path = `/e/${event.slug}`;
  const images = event.cover ? [event.cover.url] : undefined;
  return {
    title: { absolute: `${title} | ${event.organizer.name}` },
    description,
    robots: event.indexable ? undefined : { index: false },
    alternates: event.indexable
      ? {
          canonical: locale === event.default_locale ? path : `${path}?lang=${locale}`,
          languages: Object.fromEntries(
            languages(event).map((l) => [l, l === event.default_locale ? path : `${path}?lang=${l}`]),
          ),
        }
      : undefined,
    openGraph: { type: "website", title, description, url: path, siteName: event.organizer.name, locale, images },
    twitter: { card: images ? "summary_large_image" : "summary", title, description, images },
  };
}

export default async function PublicEventPage(props: Props) {
  const { slug, event } = await read(props);
  if (!event) notFound();
  const query = new URLSearchParams(
    Object.entries(await props.searchParams).flatMap(([k, v]) => (typeof v === "string" ? [[k, v]] : [])),
  ).toString();
  // An old address leads to the current one.
  if (event.slug !== slug) permanentRedirect(`/e/${event.slug}${query && `?${query}`}`);
  const locale = pageLocale(event, await getLocale());
  return (
    <>
      {event.indexable && <StructuredData event={event} locale={locale} />}
      <SitePage data={event} locale={locale} query={query} />
    </>
  );
}
