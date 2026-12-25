import Link from "next/link";
import { useTranslations } from "next-intl";
import { useFormat } from "@/i18n/use-format";
import type { PublicSummary } from "@/lib/types";
import { eventTitle } from "./format";

export function PublicEventCard({ event, locale }: { event: PublicSummary; locale: string }) {
  const t = useTranslations();
  const format = useFormat();
  const start = new Date(event.starts_at);
  const timeZone = event.time_zone;
  return (
    <li className="group relative">
      {event.cover ? (
        // eslint-disable-next-line @next/next/no-img-element
        <img src={event.cover.url} alt="" loading="lazy" className="aspect-3/2 w-full rounded-md object-cover" />
      ) : (
        <div aria-hidden className="grid aspect-3/2 place-content-center rounded-md bg-door text-center font-display text-white">
          <span className="text-7xl leading-none font-bold">{format.dateTime(start, { day: "numeric", timeZone })}</span>
          <span className="mt-2 text-xl">{format.dateTime(start, { month: "long", timeZone })}</span>
        </div>
      )}
      <h2 className="mt-4 text-lg group-hover:text-door">
        <Link href={`/e/${event.slug}`} className="after:absolute after:inset-0">
          {eventTitle(event, locale)}
        </Link>
      </h2>
      <p className="mt-1 text-sm text-muted">
        {format.dateTime(start, { dateStyle: "long", timeZone })}
        <br />
        {event.venue_type === "online" ? t("venue_types.online") : event.venue_city}
      </p>
    </li>
  );
}
