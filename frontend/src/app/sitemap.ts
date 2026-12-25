import type { MetadataRoute } from "next";
import { serverGet } from "@/lib/server-api";
import type { Page, PublicSummary } from "@/lib/types";

const perPage = 100;
/** The most pages read for one sitemap. The nearest events come first. */
const maxPages = 50;

/** Lists the public events to come. Unlisted and private events are not in the public list of the API. */
export default async function sitemap(): Promise<MetadataRoute.Sitemap> {
  const origin = process.env.APP_URL;
  const events: PublicSummary[] = [];
  for (let page = 1; page <= maxPages; page++) {
    const answer = await serverGet<Page<PublicSummary>>(`/public/events?page=${page}&per_page=${perPage}`);
    events.push(...(answer?.data ?? []));
    if (!answer || page * perPage >= answer.meta.total) break;
  }
  return [
    { url: `${origin}/`, priority: 1 },
    { url: `${origin}/events`, changeFrequency: "daily" },
    ...events.map((event) => {
      const url = `${origin}/e/${event.slug}`;
      const others = Object.keys(event.translations).map((l) => [l, l === event.default_locale ? url : `${url}?lang=${l}`]);
      return { url, alternates: { languages: Object.fromEntries(others) } };
    }),
  ];
}
