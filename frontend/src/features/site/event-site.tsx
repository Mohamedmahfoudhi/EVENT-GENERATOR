"use client";

import Link from "next/link";
import { useLocale, useTranslations } from "next-intl";
import type { ComponentType } from "react";
import { direction, localeNames } from "@/i18n/config";
import { cn } from "@/lib/cn";
import type { PageSection, SectionType, SiteData } from "@/lib/types";
import { SiteContext, useSite, type Site } from "./context";
import { Hero } from "./hero";
import { languages } from "./languages";
import { Agenda, Contact, Description, Speakers, Sponsors, Venue } from "./sections";
import { bandStyle, themeStyle } from "./theme";
import { RegisterLink, Tickets } from "./tickets";
import { hasTickets } from "./tickets-data";

const renderers: Record<SectionType, ComponentType<{ section: PageSection }>> = {
  header: Header,
  hero: Hero,
  description: Description,
  agenda: Agenda,
  speakers: Speakers,
  tickets: Tickets,
  venue: Venue,
  sponsors: Sponsors,
  contact: Contact,
  footer: Footer,
};

/** Sections without anything to show disappear, and so do their links. */
const hasContent = (type: SectionType, data: SiteData) => {
  switch (type) {
    case "agenda":
    case "speakers":
    case "sponsors":
      return data.program[type === "agenda" ? "sessions" : type].length > 0;
    case "tickets":
      return hasTickets(data);
    case "contact":
      return !!(data.organizer.email || data.organizer.phone || data.organizer.website);
    default:
      return true;
  }
};

/**
 * Draws an event page from its data and its configuration. The size of the container decides the layout,
 * so the same component fits a phone, a desktop and the preview of the editor.
 */
export function EventSite(site: Site) {
  const { data } = site;
  const locale = useLocale();
  const sections = data.page.sections.filter((s) => s.visible && hasContent(s.type, data));
  return (
    <SiteContext value={site}>
      <div
        lang={locale}
        dir={direction(locale)}
        style={themeStyle(data.page.theme)}
        className="@container flex min-h-full flex-col bg-(--site-bg) text-(--site-text)"
      >
        <Notice />
        {sections.map((section) => {
          const Section = renderers[section.type];
          return <Section key={section.type} section={section} />;
        })}
      </div>
    </SiteContext>
  );
}

function Notice() {
  const t = useTranslations("site");
  const { status } = useSite().data;
  if (status === "draft" || status === "published") return null;
  return (
    <p
      role="status"
      className={cn("px-4 py-3 text-center font-medium", status === "cancelled" ? "bg-danger text-white" : "bg-ink text-white")}
    >
      {t(`notice_${status}`)}
    </p>
  );
}

function Header({ section }: { section: PageSection }) {
  const t = useTranslations("site");
  const { data, text } = useSite();
  const centered = section.variant === "centered";
  const links = data.page.sections.filter(
    (s) => s.visible && !["header", "hero", "footer"].includes(s.type) && hasContent(s.type, data),
  );
  const logo = (section.image_id && data.images[section.image_id]?.url) || data.organizer.logo_url;
  return (
    <header className="border-b border-(--site-line)">
      <div
        className={cn(
          "mx-auto flex max-w-6xl flex-wrap items-center gap-x-6 gap-y-3 px-5 py-4 @3xl:px-8",
          centered ? "@3xl:flex-col" : "justify-between",
        )}
      >
        <div className="flex min-w-0 items-center gap-3">
          {logo && (
            // eslint-disable-next-line @next/next/no-img-element
            <img src={logo} alt="" className="h-10 max-w-40 object-contain" />
          )}
          <span className="min-w-0 font-medium">{text(section.title) || data.organizer.name}</span>
        </div>
        <div className="flex flex-wrap items-center gap-x-5 gap-y-2 text-sm">
          <nav aria-label={t("menu")} className="hidden gap-5 @3xl:flex">
            {links.map((s) => (
              <a key={s.type} href={`#${s.type}`} className="hover:text-(--site-primary) hover:underline">
                {text(s.title) || t(s.type as "agenda")}
              </a>
            ))}
          </nav>
          <Languages />
          <RegisterLink className="px-4 py-2" />
        </div>
      </div>
    </header>
  );
}

function Languages() {
  const t = useTranslations("common");
  const current = useLocale();
  const { data, languageHref } = useSite();
  const all = languages(data);
  if (all.length < 2) return null;
  return (
    <nav aria-label={t("language")} className="flex gap-3">
      {all
        .filter((l) => l !== current)
        .map((l) => {
          return (
            <a key={l} href={languageHref?.(l)} hrefLang={l} lang={l} className="font-medium text-(--site-primary) hover:underline">
              {localeNames[l]}
            </a>
          );
        })}
    </nav>
  );
}

function Footer({ section }: { section: PageSection }) {
  const t = useTranslations("site");
  const { data, text } = useSite();
  const note = text(section.text);
  return (
    <footer
      style={section.variant === "band" ? bandStyle(data.page.theme) : undefined}
      className="mt-auto border-t border-(--site-line) bg-(--site-bg) text-(--site-text)"
    >
      <div className="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-4 px-5 py-8 text-sm @3xl:px-8">
        <div>
          <p className="font-medium">{data.organizer.name}</p>
          {note && <p className="mt-1 max-w-[60ch] whitespace-pre-line [unicode-bidi:plaintext] text-(--site-muted)">{note}</p>}
        </div>
        {data.credit && (
          <Link href="/" className="text-(--site-muted) hover:underline">
            {t("made_with")}
          </Link>
        )}
      </div>
    </footer>
  );
}
