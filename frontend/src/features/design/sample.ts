import { useLocale, useTranslations } from "next-intl";
import { locales } from "@/i18n/config";
import type { PageConfig, SiteData } from "@/lib/types";

/** An invented event, clearly generic, that shows what a template looks like once it is filled in. */
export function useSample() {
  const t = useTranslations("sample");
  const locale = useLocale();
  const everywhere = (value: string) => Object.fromEntries(locales.map((l) => [l, value]));
  return (page: PageConfig, title = "", start = ""): SiteData => {
    const day = new Date(start ? `${start}Z` : "2027-03-18T08:00:00Z");
    const at = (hours: number) => new Date(day.getTime() + hours * 3600_000).toISOString();
    const session = (key: "session_1" | "session_2" | "session_3", from: number, speakers: number[]) => ({
      starts_at: at(from),
      ends_at: at(from + 1),
      title: everywhere(t(key)),
      description: {},
      room: t("room"),
      speakers,
    });
    return {
      slug: "sample",
      status: "published",
      category: "conference",
      default_locale: locale,
      translations: {
        [locale]: { title: title || t("title"), summary: t("summary"), description: t("description"), seo_title: "", seo_description: "" },
      },
      venue_type: "in_person",
      venue_name: t("venue"),
      venue_address: t("address"),
      venue_city: t("city"),
      starts_at: at(0),
      ends_at: at(8),
      time_zone: "UTC",
      cover: null,
      indexable: false,
      organizer: { name: t("organizer"), description: "", email: "contact@example.tn", phone: "", website: "", logo_url: "" },
      program: {
        speakers: (["speaker_1", "speaker_2", "speaker_3"] as const).map((key) => ({
          name: t(key),
          headline: everywhere(t("headline")),
          bio: {},
          photo: null,
        })),
        sessions: [session("session_1", 0, [0]), session("session_2", 1, [1, 2]), session("session_3", 3, [])],
        sponsors: [{ name: t("sponsor"), website: "", logo: null }],
      },
      page,
      images: {},
      credit: true,
      tickets: ([["standard", "ticket_1"], ["vip", "ticket_2"]] as const).map(([category, key]) => ({
        id: key,
        category,
        name: everywhere(t(key)),
        description: {},
        price_millimes: 0,
        sales_start_at: null,
        sales_end_at: null,
        status: "available",
        max: 5,
      })),
    };
  };
}
