import { useFormat } from "@/i18n/use-format";
import { sameDay } from "@/lib/dates";
import type { Event } from "@/lib/types";

/** The title in the language of the interface, or else in the main language of the event. */
export function eventTitle(event: Pick<Event, "translations" | "default_locale">, locale: string) {
  const own = event.translations[locale as "en"];
  return (own ?? event.translations[event.default_locale])?.title ?? "";
}

/** Formats dates with the clock of the event, wherever the reader is. */
export function useEventDates({ starts_at, ends_at, time_zone: timeZone }: Pick<Event, "starts_at" | "ends_at" | "time_zone">) {
  const format = useFormat();
  const start = new Date(starts_at);
  const end = new Date(ends_at);
  const day = { weekday: "long", day: "numeric", month: "long", year: "numeric" } as const;
  const oneDay = sameDay(starts_at, ends_at, timeZone);
  return {
    oneDay,
    days: oneDay
      ? format.dateTime(start, { ...day, timeZone })
      : format.dateTimeRange(start, end, { day: "numeric", month: "long", year: "numeric", timeZone }),
    hours: format.dateTimeRange(start, end, { hour: "2-digit", minute: "2-digit", hourCycle: "h23", timeZone }),
    short: format.dateTime(start, { dateStyle: "medium", timeZone }),
  };
}
