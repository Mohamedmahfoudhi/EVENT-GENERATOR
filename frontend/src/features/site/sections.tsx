import { useTranslations } from "next-intl";
import type { ReactNode } from "react";
import { useFormat } from "@/i18n/use-format";
import { cn } from "@/lib/cn";
import { toLocal } from "@/lib/dates";
import type { PageSection, Session } from "@/lib/types";
import { useSite } from "./context";
import { bandStyle } from "./theme";

/** Shared frame: heading, introduction, and the layout chosen for the whole page. */
export function Block({ section, children }: { section: PageSection; children: ReactNode }) {
  const t = useTranslations("site");
  const { data, text } = useSite();
  const { layout, theme } = data.page;
  const intro = section.type === "description" ? "" : text(section.text);
  return (
    <section
      id={section.type}
      aria-labelledby={`${section.type}-title`}
      style={section.variant === "band" ? bandStyle(theme) : undefined}
      className="scroll-mt-4 bg-(--site-bg) text-(--site-text)"
    >
      <div
        className={cn(
          "mx-auto grid max-w-6xl gap-x-12 gap-y-8 px-5 py-12 @3xl:px-8 @3xl:py-16",
          layout === "columns" && "@4xl:grid-cols-[16rem_minmax(0,1fr)]",
        )}
      >
        <div>
          <h2 id={`${section.type}-title`} className="text-3xl" style={{ fontFamily: "var(--site-heading)" }}>
            {text(section.title) || t(section.type as "agenda")}
          </h2>
          {intro && <p className="mt-3 max-w-[60ch] whitespace-pre-line [unicode-bidi:plaintext] text-(--site-muted)">{intro}</p>}
        </div>
        <div className="min-w-0">{children}</div>
      </div>
    </section>
  );
}

export function Description({ section }: { section: PageSection }) {
  const { content, text } = useSite();
  const body = text(section.text) || content.description;
  if (!body) return null;
  return (
    <Block section={section}>
      <p className={cn("max-w-[70ch] leading-relaxed whitespace-pre-line [unicode-bidi:plaintext]", section.variant === "large" && "text-xl")}>{body}</p>
    </Block>
  );
}

export function Agenda({ section }: { section: PageSection }) {
  const { data } = useSite();
  const format = useFormat();
  const timeZone = data.time_zone;
  const days = Map.groupBy(data.program.sessions, (s) => toLocal(s.starts_at, timeZone).slice(0, 10));
  return (
    <Block section={section}>
      <div className="grid gap-10">
        {[...days].map(([day, sessions]) => (
          <div key={day}>
            {days.size > 1 && (
              <h3 className="mb-3 text-lg font-semibold">
                {format.dateTime(new Date(sessions[0].starts_at), { weekday: "long", day: "numeric", month: "long", timeZone })}
              </h3>
            )}
            <ol className="border-t border-(--site-line)">
              {sessions.map((s, i) => (
                <AgendaItem key={i} session={s} compact={section.variant === "compact"} />
              ))}
            </ol>
          </div>
        ))}
      </div>
    </Block>
  );
}

function AgendaItem({ session, compact }: { session: Session; compact: boolean }) {
  const { data, text } = useSite();
  const format = useFormat();
  const time = (iso: string) =>
    format.dateTime(new Date(iso), { hour: "2-digit", minute: "2-digit", hourCycle: "h23", timeZone: data.time_zone });
  const speakers = session.speakers.map((i) => data.program.speakers[i]?.name).filter(Boolean);
  const description = text(session.description);
  return (
    <li className={cn("grid gap-x-6 gap-y-1 border-b border-(--site-line) @xl:grid-cols-[7.5rem_1fr]", compact ? "py-3" : "py-5")}>
      <p className="text-(--site-primary) tabular-nums">
        <bdi>
          {time(session.starts_at)} – {time(session.ends_at)}
        </bdi>
      </p>
      <div>
        <p className={cn("font-medium", !compact && "text-lg")}>{text(session.title)}</p>
        {!compact && description && <p className="mt-1 max-w-[65ch] whitespace-pre-line [unicode-bidi:plaintext] text-(--site-muted)">{description}</p>}
        {(speakers.length > 0 || session.room) && (
          <p className="mt-1 flex flex-wrap gap-x-4 text-sm text-(--site-muted)">
            {speakers.length > 0 && <span>{format.list(speakers)}</span>}
            {session.room && <span>{session.room}</span>}
          </p>
        )}
      </div>
    </li>
  );
}

export function Speakers({ section }: { section: PageSection }) {
  const { data, text } = useSite();
  const list = section.variant === "list";
  return (
    <Block section={section}>
      <ul className={cn("grid gap-8", list ? "" : "grid-cols-2 @2xl:grid-cols-3")}>
        {data.program.speakers.map((s, i) => {
          const headline = text(s.headline);
          const bio = text(s.bio);
          return (
            <li key={i} className={cn(list && "grid grid-cols-[4.5rem_1fr] gap-5")}>
              <Portrait name={s.name} url={s.photo?.url} />
              <div className={cn(!list && "mt-3")}>
                <h3 className="font-semibold">{s.name}</h3>
                {headline && <p className="text-sm text-(--site-muted)">{headline}</p>}
                {list && bio && <p className="mt-2 max-w-[65ch] whitespace-pre-line [unicode-bidi:plaintext]">{bio}</p>}
                {!list && bio && (
                  <details className="mt-2 text-sm">
                    <summary className="cursor-pointer text-(--site-primary)">
                      <BioLabel />
                    </summary>
                    <p className="mt-1 whitespace-pre-line [unicode-bidi:plaintext]">{bio}</p>
                  </details>
                )}
              </div>
            </li>
          );
        })}
      </ul>
    </Block>
  );
}

function BioLabel() {
  return useTranslations("site")("bio");
}

function Portrait({ name, url }: { name: string; url?: string }) {
  const box = "aspect-square w-full rounded-(--site-radius)";
  if (url) {
    // eslint-disable-next-line @next/next/no-img-element
    return <img src={url} alt="" loading="lazy" className={cn(box, "object-cover")} />;
  }
  return (
    <span
      aria-hidden
      className={cn(box, "@container grid place-items-center bg-(--site-tint) text-(--site-primary)")}
      style={{ fontFamily: "var(--site-heading)" }}
    >
      <span className="text-[40cqw]">{Array.from(name)[0]?.toUpperCase()}</span>
    </span>
  );
}

export function Venue({ section }: { section: PageSection }) {
  const t = useTranslations("site");
  const { data } = useSite();
  const address = [data.venue_address, data.venue_city].filter(Boolean).join(", ");
  const query = [data.venue_name, address].filter(Boolean).join(", ");
  return (
    <Block section={section}>
      {data.venue_type !== "online" && query && (
        <div>
          <p className="text-xl font-medium">{data.venue_name}</p>
          <p className="mt-1 text-(--site-muted)">{address}</p>
          <a
            href={`https://www.google.com/maps/search/?api=1&query=${encodeURIComponent(query)}`}
            target="_blank"
            rel="noreferrer"
            className="mt-4 inline-block font-medium text-(--site-primary) underline underline-offset-4"
          >
            {t("map")}
          </a>
        </div>
      )}
      {data.venue_type !== "in_person" && (
        <p className={cn("max-w-[60ch]", data.venue_type === "hybrid" && "mt-6")}>
          {data.venue_type === "online" ? t("online_body") : t("hybrid_body")}
        </p>
      )}
    </Block>
  );
}

export function Sponsors({ section }: { section: PageSection }) {
  const { data } = useSite();
  const names = section.variant === "names";
  return (
    <Block section={section}>
      <ul className="flex flex-wrap items-center gap-x-10 gap-y-6">
        {data.program.sponsors.map((s, i) => {
          const body =
            s.logo && !names ? (
              // eslint-disable-next-line @next/next/no-img-element
              <img src={s.logo.url} alt={s.name} loading="lazy" className="h-16 max-w-44 object-contain" />
            ) : (
              <span className="text-xl font-medium">{s.name}</span>
            );
          return (
            <li key={i}>
              {s.website ? (
                <a href={s.website} target="_blank" rel="noreferrer" className="block hover:opacity-75">
                  {body}
                </a>
              ) : (
                body
              )}
            </li>
          );
        })}
      </ul>
    </Block>
  );
}

export function Contact({ section }: { section: PageSection }) {
  const t = useTranslations("site");
  const { organizer } = useSite().data;
  const links = [
    { label: t("email"), text: organizer.email, href: `mailto:${organizer.email}` },
    { label: t("phone"), text: organizer.phone, href: `tel:${organizer.phone.replace(/[^+\d]/g, "")}` },
    { label: t("website"), text: organizer.website.replace(/^https?:\/\/|\/$/g, ""), href: organizer.website },
  ].filter((l) => l.text);
  return (
    <Block section={section}>
      <p className="text-xl font-medium">{organizer.name}</p>
      {organizer.description && (
        <p className="mt-2 max-w-[65ch] whitespace-pre-line [unicode-bidi:plaintext] text-(--site-muted)">{organizer.description}</p>
      )}
      <dl className="mt-6 flex flex-wrap gap-x-12 gap-y-4">
        {links.map((l) => (
          <div key={l.href}>
            <dt className="text-sm text-(--site-muted)">{l.label}</dt>
            <dd>
              <a href={l.href} dir="ltr" className="font-medium break-all text-(--site-primary) hover:underline">
                {l.text}
              </a>
            </dd>
          </div>
        ))}
      </dl>
    </Block>
  );
}
