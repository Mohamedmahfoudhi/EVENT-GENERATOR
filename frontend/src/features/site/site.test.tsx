import { render, screen } from "@testing-library/react";
import { NextIntlClientProvider } from "next-intl";
import { describe, expect, it } from "vitest";
import type { Locale } from "@/i18n/config";
import type { PageSection, SiteData } from "@/lib/types";
import ar from "../../../messages/ar.json";
import fr from "../../../messages/fr.json";
import { defaultPage } from "@/test/page";
import { testEvent } from "@/test/render";
import { EventSite } from "./event-site";
import { pageLocale } from "./languages";
import { eventData, StructuredData } from "./structured-data";
import { bandStyle, contrast, readableOn } from "./theme";

const data = (change: Partial<SiteData> = {}): SiteData => ({
  ...testEvent({ status: "published" }),
  indexable: true,
  organizer: { name: "ATIC", description: "", email: "contact@atic.tn", phone: "", website: "", logo_url: "" },
  program: {
    speakers: [{ name: "Leila", headline: { fr: "Chercheuse" }, bio: {}, photo: null }],
    sessions: [
      { title: { fr: "Ouverture" }, description: {}, room: "", speakers: [0], starts_at: "2027-03-10T08:00:00Z", ends_at: "2027-03-10T09:00:00Z" },
    ],
    sponsors: [],
  },
  page: defaultPage,
  images: {},
  credit: true,
  tickets: [],
  ...change,
});

const show = (site: SiteData, locale: Locale = "fr") =>
  render(
    <NextIntlClientProvider locale={locale} messages={locale === "ar" ? ar : fr} timeZone="UTC">
      <EventSite data={site} languageHref={(l) => `?lang=${l}`} />
    </NextIntlClientProvider>,
  );

describe("EventSite", () => {
  it("shows the event with its own clock and hides empty sections", () => {
    show(data());
    expect(screen.getByRole("heading", { level: 1, name: "Conférence IA" })).toBeVisible();
    expect(screen.getByRole("region", { name: "Programme" })).toHaveTextContent("09:00 – 10:00");
    expect(screen.queryByRole("region", { name: "Partenaires" })).toBeNull();
    expect(screen.getByRole("link", { name: "العربية" })).toHaveAttribute("href", "?lang=ar");
  });

  it("falls back to the main language and reads from right to left in Arabic", () => {
    const { container } = show(data(), "ar");
    expect(container.firstElementChild).toHaveAttribute("dir", "rtl");
    expect(screen.getByRole("heading", { level: 1, name: "مؤتمر الذكاء" })).toBeVisible();
    expect(screen.getByText("Ouverture")).toBeVisible();
  });

  it("follows the configuration", () => {
    const sections: PageSection[] = defaultPage.sections
      .map((s) => (s.type === "speakers" ? { ...s, visible: false } : s.type === "agenda" ? { ...s, title: { fr: "Déroulé" } } : s))
      .toReversed();
    show(data({ page: { ...defaultPage, sections } }));
    const names = screen.getAllByRole("heading", { level: 2 }).map((h) => h.textContent);
    expect(names).toEqual(["Organisateur", "Lieu", "Déroulé"]);
  });

  it("announces a cancelled event", () => {
    show(data({ status: "cancelled" }));
    expect(screen.getByRole("status")).toHaveTextContent("Cet événement est annulé.");
  });

  it("never turns texts into markup", () => {
    const texts = { ...testEvent().translations.fr!, description: "<img src=x onerror=alert(1)>" };
    const { container } = show(data({ translations: { fr: texts } }));
    expect(container.querySelector("img[src=x]")).toBeNull();
  });
});

it("chooses a language the event has", () => {
  const event = data({ translations: { fr: testEvent().translations.fr } });
  expect(pageLocale(event, "ar")).toBe("fr");
});

it("drops an accent that would disappear on the main color", () => {
  const accent = (theme: object) => (bandStyle({ ...defaultPage.theme, ...theme }) as Record<string, string>)["--site-accent"];
  expect(accent({})).toBe("#f2b632");
  expect(accent({ primary: "#f2b632" })).toBe("#000000");
});

it("always finds readable text for a color", () => {
  for (const color of ["#0b57a4", "#f2b632", "#777777", "#757575", "#ffffff", "#000000"]) {
    expect(contrast(color, readableOn(color))).toBeGreaterThanOrEqual(4.5);
  }
});

describe("structured data", () => {
  it("describes the event without the link for participants", () => {
    const site = data({
      venue_type: "hybrid",
      cover: { id: "c", url: "/api/v1/files/c.png" },
      tickets: [{ id: "k", category: "standard", name: { fr: "Entrée" }, description: {}, price_millimes: 0, sales_start_at: null, sales_end_at: null, status: "sold_out", max: 0 }],
    });
    const found = eventData(site, "fr", "https://ie.tn");
    expect(found).toMatchObject({
      name: "Conférence IA",
      image: ["https://ie.tn/api/v1/files/c.png"],
      eventAttendanceMode: "https://schema.org/MixedEventAttendanceMode",
      location: [{ "@type": "Place" }, { "@type": "VirtualLocation", url: "https://ie.tn/e/ai-conference" }],
      offers: [{ name: "Entrée", price: 0, priceCurrency: "TND", availability: "https://schema.org/SoldOut" }],
    });
  });

  it("cannot be closed by a title", () => {
    const site = data();
    site.translations = { fr: { ...site.translations.fr!, title: "</script><script>alert(1)</script>" } };
    const { container } = render(<StructuredData event={site} locale="fr" />);
    expect(container.innerHTML.match(/<\/script>/g)).toHaveLength(1);
    expect(JSON.parse(container.textContent!).name).toBe("</script><script>alert(1)</script>");
  });
});
