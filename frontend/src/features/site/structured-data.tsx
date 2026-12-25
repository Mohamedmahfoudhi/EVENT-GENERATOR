import type { Locale } from "@/i18n/config";
import type { SiteData } from "@/lib/types";

const attendance = { in_person: "Offline", online: "Online", hybrid: "Mixed" } as const;

/** Describes an event in the vocabulary of schema.org. */
export function eventData(event: SiteData, locale: Locale, origin: string) {
  const text = event.translations[locale] ?? event.translations[event.default_locale]!;
  const url = `${origin}/e/${event.slug}`;
  const place = event.venue_type !== "online" && {
    "@type": "Place",
    name: event.venue_name,
    address: { "@type": "PostalAddress", streetAddress: event.venue_address, addressLocality: event.venue_city, addressCountry: "TN" },
  };
  // The link of an online event is only for participants, so this points to the public page.
  const online = event.venue_type !== "in_person" && { "@type": "VirtualLocation", url };
  const open = event.tickets.filter((t) => t.status === "available" || t.status === "sold_out");
  return {
    "@context": "https://schema.org",
    "@type": "Event",
    name: text.title,
    description: text.summary || text.description.slice(0, 300),
    url,
    inLanguage: locale,
    startDate: event.starts_at,
    endDate: event.ends_at,
    eventStatus: `https://schema.org/${event.status === "cancelled" ? "EventCancelled" : "EventScheduled"}`,
    eventAttendanceMode: `https://schema.org/${attendance[event.venue_type]}EventAttendanceMode`,
    location: [place, online].filter(Boolean),
    image: event.cover ? [origin + event.cover.url] : undefined,
    organizer: { "@type": "Organization", name: event.organizer.name, url: event.organizer.website || undefined },
    offers: open.map((t) => ({
      "@type": "Offer",
      name: t.name[locale] ?? t.name[event.default_locale],
      price: t.price_millimes / 1000,
      priceCurrency: "TND",
      availability: `https://schema.org/${t.status === "available" ? "InStock" : "SoldOut"}`,
      url,
    })),
  };
}

/** Lets search engines show the date and the place of an event. */
export function StructuredData({ event, locale }: { event: SiteData; locale: Locale }) {
  const data = eventData(event, locale, process.env.APP_URL ?? "");
  // Escaping "<" keeps a title such as "</script>" inside the data.
  return <script type="application/ld+json" dangerouslySetInnerHTML={{ __html: JSON.stringify(data).replace(/</g, "\\u003c") }} />;
}
