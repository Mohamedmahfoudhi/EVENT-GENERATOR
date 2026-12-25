import { useTranslations } from "next-intl";
import { useEventDates } from "@/features/events/format";
import { useFormat } from "@/i18n/use-format";
import { cn } from "@/lib/cn";
import type { PageSection } from "@/lib/types";
import { useSite } from "./context";
import { RegisterLink } from "./tickets";
import { bandStyle } from "./theme";

export function Hero({ section }: { section: PageSection }) {
  const { data, content, text } = useSite();
  const image = (section.image_id && data.images[section.image_id]?.url) || data.cover?.url;
  const title = text(section.title) || content.title;
  const summary = text(section.text) || content.summary;
  const heading = (className: string) => (
    <h1 className={cn("max-w-[18ch] leading-[1.12] break-words", className)} style={{ fontFamily: "var(--site-heading)" }}>
      {title}
    </h1>
  );
  const picture = (className: string) =>
    image && (
      // eslint-disable-next-line @next/next/no-img-element
      <img src={image} alt="" fetchPriority="high" className={cn("w-full object-cover", className)} />
    );

  // A cover needs a picture. Without one, the poster fills the space with color and the date.
  const variant = section.variant === "cover" && !image ? "poster" : section.variant;

  if (variant === "cover") {
    return (
      <section className="relative isolate bg-black text-white" style={{ "--site-muted": "#ffffff" } as object}>
        {picture("absolute inset-0 -z-10 h-full opacity-45")}
        <div className="mx-auto flex min-h-104 max-w-6xl flex-col justify-end px-5 py-12 @3xl:min-h-136 @3xl:px-8 @3xl:py-16">
          {heading("text-4xl @3xl:text-6xl")}
          {summary && <p className="mt-5 max-w-[55ch] text-lg">{summary}</p>}
          <Facts className="mt-8" />
        </div>
      </section>
    );
  }
  if (variant === "poster") {
    return (
      <section style={bandStyle(data.page.theme)} className="bg-(--site-bg) text-(--site-text)">
        <div className="mx-auto grid max-w-6xl gap-10 px-5 py-14 @3xl:grid-cols-[auto_1fr] @3xl:gap-16 @3xl:px-8 @3xl:py-20">
          <DateBlock className="text-(--site-accent)" />
          <div className="self-center">
            {heading("text-4xl @3xl:text-6xl")}
            {summary && <p className="mt-5 max-w-[55ch] text-lg">{summary}</p>}
            <Facts className="mt-8" />
          </div>
        </div>
        {picture("max-h-120")}
      </section>
    );
  }
  if (variant === "centered") {
    return (
      <section className="mx-auto w-full max-w-6xl px-5 pt-14 pb-6 text-center @3xl:px-8 @3xl:pt-20">
        {heading("mx-auto text-4xl @3xl:text-6xl")}
        {summary && <p className="mx-auto mt-5 max-w-[55ch] text-lg text-(--site-muted)">{summary}</p>}
        <Facts className="mt-8 justify-center" />
        {picture("mt-12 max-h-120 rounded-(--site-radius)")}
      </section>
    );
  }
  return (
    <section className="mx-auto grid w-full max-w-6xl items-center gap-10 px-5 py-12 @3xl:grid-cols-[1.1fr_1fr] @3xl:px-8 @3xl:py-16">
      <div>
        {heading("text-4xl @3xl:text-5xl")}
        {summary && <p className="mt-5 max-w-[55ch] text-lg text-(--site-muted)">{summary}</p>}
        <Facts className="mt-8" />
      </div>
      {picture("aspect-4/3 rounded-(--site-radius)") || (
        <div
          style={bandStyle(data.page.theme)}
          className="grid aspect-4/3 place-content-center rounded-(--site-radius) bg-(--site-bg) text-(--site-text)"
        >
          <DateBlock className="text-center" />
        </div>
      )}
    </section>
  );
}

/** The day of the event, large enough to be read from the other side of the street. */
function DateBlock({ className }: { className?: string }) {
  const { starts_at, time_zone: timeZone } = useSite().data;
  const format = useFormat();
  const start = new Date(starts_at);
  return (
    <p aria-hidden className={cn("leading-none", className)} style={{ fontFamily: "var(--site-heading)" }}>
      <span className="block text-[8rem] font-bold tabular-nums @3xl:text-[11rem]">
        {format.dateTime(start, { day: "numeric", timeZone })}
      </span>
      <span className="mt-3 block text-2xl @3xl:text-3xl">{format.dateTime(start, { month: "long", year: "numeric", timeZone })}</span>
    </p>
  );
}

function Facts({ className }: { className?: string }) {
  const t = useTranslations("site");
  const { data } = useSite();
  const { days, hours, oneDay } = useEventDates(data);
  const place = data.venue_type === "online" ? t("online") : [data.venue_name, data.venue_city].filter(Boolean).join(", ");
  return (
    <>
    <dl className={cn("flex flex-wrap gap-x-10 gap-y-4 text-start", className)}>
      <div>
        <dt className="text-sm text-(--site-muted)">{t("date")}</dt>
        <dd className="font-medium">
          <time dateTime={data.starts_at}>{days}</time>
          {oneDay && (
            <span className="block">
              <bdi>{hours}</bdi>
            </span>
          )}
        </dd>
      </div>
      {place && (
        <div>
          <dt className="text-sm text-(--site-muted)">{t("place")}</dt>
          <dd className="font-medium">
            {place}
            {data.venue_type === "hybrid" && <span className="block">{t("also_online")}</span>}
          </dd>
        </div>
      )}
    </dl>
    <RegisterLink className="mt-8 px-6 py-3 text-lg" />
    </>
  );
}
