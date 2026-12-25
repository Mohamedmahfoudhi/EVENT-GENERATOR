import type { PageConfig, PageSection, SectionType } from "@/lib/types";

const section = (type: SectionType, variant: string): PageSection => ({
  type,
  variant,
  visible: true,
  title: {},
  text: {},
  image_id: null,
});

export const defaultPage: PageConfig = {
  theme: {
    primary: "#0b57a4",
    accent: "#f2b632",
    background: "#ffffff",
    text: "#10243e",
    font: "kufi",
    radius: "small",
  },
  layout: "columns",
  sections: [
    section("header", "bar"),
    section("hero", "split"),
    section("description", "plain"),
    section("agenda", "timeline"),
    section("speakers", "grid"),
    section("tickets", "cards"),
    section("venue", "plain"),
    section("sponsors", "logos"),
    section("contact", "plain"),
    section("footer", "plain"),
  ],
};
