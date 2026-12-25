import type { CSSProperties } from "react";
import type { PageTheme } from "@/lib/types";

function luminance(hex: string) {
  const [r, g, b] = [1, 3, 5].map((i) => {
    const c = parseInt(hex.slice(i, i + 2), 16) / 255;
    return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

/** WCAG contrast ratio of two #rrggbb colors. */
export function contrast(a: string, b: string) {
  const [low, high] = [luminance(a), luminance(b)].sort((x, y) => x - y);
  return (high + 0.05) / (low + 0.05);
}

/** White or black, whichever is easier to read. One of the two always passes 4.5:1. */
export const readableOn = (color: string) => (contrast(color, "#ffffff") >= contrast(color, "#000000") ? "#ffffff" : "#000000");

const fonts: Record<PageTheme["font"], [heading: string, body: string]> = {
  kufi: ["var(--font-reem)", "var(--font-readex)"],
  readex: ["var(--font-readex)", "var(--font-readex)"],
  amiri: ["var(--font-amiri)", "var(--font-readex)"],
  cairo: ["var(--font-cairo)", "var(--font-cairo)"],
};
const radii = { none: "0px", small: "6px", large: "20px" };

/** Turns the theme into the CSS variables that every section uses. */
export function themeStyle(theme: PageTheme) {
  const [heading, body] = fonts[theme.font];
  return {
    ...surface(theme.background, theme.text, theme.primary),
    "--site-accent": theme.accent,
    "--site-on-accent": readableOn(theme.accent),
    "--site-radius": radii[theme.radius],
    "--site-heading": heading,
    fontFamily: `${body}, system-ui, sans-serif`,
  } as CSSProperties;
}

/** Colors of a block painted with the main color. */
export function bandStyle(theme: PageTheme) {
  const on = readableOn(theme.primary);
  // The accent only marks large text here, which needs 3:1. Otherwise it would disappear.
  const accent = contrast(theme.accent, theme.primary) >= 3 ? theme.accent : on;
  return { ...surface(theme.primary, on, on), "--site-accent": accent } as CSSProperties;
}

const surface = (background: string, text: string, primary: string) => ({
  "--site-bg": background,
  "--site-text": text,
  "--site-primary": primary,
  "--site-on-primary": readableOn(primary),
  "--site-line": `color-mix(in srgb, ${text} 20%, ${background})`,
  "--site-tint": `color-mix(in srgb, ${text} 6%, ${background})`,
  "--site-muted": `color-mix(in srgb, ${text} 80%, ${background})`,
});
