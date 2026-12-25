import { contrast } from "@/features/site/theme";
import type { PageConfig, PageSection, PageTheme, SectionType } from "@/lib/types";

/** Ways to draw each section. The API refuses any other value. */
export const variants: Record<SectionType, string[]> = {
  header: ["bar", "centered"],
  hero: ["split", "cover", "centered", "poster"],
  description: ["plain", "large"],
  agenda: ["timeline", "compact"],
  speakers: ["grid", "list"],
  tickets: ["cards", "list"],
  venue: ["plain", "band"],
  sponsors: ["logos", "names"],
  contact: ["plain", "band"],
  footer: ["plain", "band"],
};
export const fonts: PageTheme["font"][] = ["kufi", "readex", "amiri", "cairo"];
export const radii: PageTheme["radius"][] = ["none", "small", "large"];
export const layouts: PageConfig["layout"][] = ["stacked", "columns"];

/** Colors that would be hard to read. The API applies the same limits. */
export function contrastProblems({ text, primary, background }: PageTheme) {
  const problems: ("text" | "primary")[] = [];
  if (contrast(text, background) < 7) problems.push("text");
  if (contrast(primary, background) < 4.5) problems.push("primary");
  return problems;
}

/** Takes the look of a template and keeps what the team has written. */
export function applyTemplate(current: PageConfig, template: PageConfig): PageConfig {
  return {
    ...template,
    sections: template.sections.map((s) => {
      const own = current.sections.find((c) => c.type === s.type);
      return own ? { ...s, title: own.title, text: own.text, image_id: own.image_id } : s;
    }),
  };
}

/** Moves a section. The header stays first and the footer stays last. */
export function moveSection(config: PageConfig, from: number, to: number): PageConfig {
  if (to < 1 || to > config.sections.length - 2 || from < 1 || from > config.sections.length - 2) return config;
  const sections = [...config.sections];
  sections.splice(to, 0, ...sections.splice(from, 1));
  return { ...config, sections };
}

export const changeSection = (config: PageConfig, type: SectionType, change: Partial<PageSection>): PageConfig => ({
  ...config,
  sections: config.sections.map((s) => (s.type === type ? { ...s, ...change } : s)),
});
