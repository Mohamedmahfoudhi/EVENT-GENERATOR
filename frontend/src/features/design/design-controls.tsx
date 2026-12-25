"use client";

import { ArrowDown, ArrowUp } from "lucide-react";
import { useTranslations } from "next-intl";
import { useId } from "react";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { control, SelectField, TextArea, TextField } from "@/components/ui/field";
import { ImageField } from "@/components/ui/image-field";
import { Tab, TabList, TabPanel, Tabs } from "@/components/ui/tabs";
import { direction, localeNames, type Locale } from "@/i18n/config";
import { cn } from "@/lib/cn";
import type { Image, PageConfig, PageSection, PageTheme } from "@/lib/types";
import { changeSection, contrastProblems, fonts, layouts, moveSection, radii, variants } from "./design";

type Props = {
  value: PageConfig;
  onChange: (config: PageConfig) => void;
  locales: Locale[];
  /** Without it, sections cannot have their own image. */
  images?: { uploadTo: string; known: Record<string, Image>; onUpload: (image: Image) => void };
};

/** Every setting of a page design. It is used for events and for templates. */
export function DesignControls({ value, onChange, locales, images }: Props) {
  const t = useTranslations("design");
  return (
    <Tabs defaultValue="sections">
      <TabList aria-label={t("settings")}>
        <Tab value="sections">{t("sections")}</Tab>
        <Tab value="theme">{t("theme")}</Tab>
      </TabList>
      <TabPanel value="sections">
        <ol>
          {value.sections.map((section, index) => (
            <SectionControls
              key={section.type}
              section={section}
              locales={locales}
              images={images}
              onChange={(change) => onChange(changeSection(value, section.type, change))}
              onMove={
                index > 0 && index < value.sections.length - 1 ? (step) => onChange(moveSection(value, index, index + step)) : undefined
              }
              first={index === 1}
              last={index === value.sections.length - 2}
            />
          ))}
        </ol>
      </TabPanel>
      <TabPanel value="theme" className="grid gap-5 pt-5">
        <ThemeControls theme={value.theme} onChange={(change) => onChange({ ...value, theme: { ...value.theme, ...change } })} />
        <SelectField
          label={t("layout")}
          value={value.layout}
          onChange={(e) => onChange({ ...value, layout: e.target.value as PageConfig["layout"] })}
        >
          {layouts.map((l) => (
            <option key={l} value={l}>
              {t(`layouts.${l}`)}
            </option>
          ))}
        </SelectField>
      </TabPanel>
    </Tabs>
  );
}

function ThemeControls({ theme, onChange }: { theme: PageTheme; onChange: (change: Partial<PageTheme>) => void }) {
  const t = useTranslations("design");
  const problems = contrastProblems(theme);
  return (
    <>
      {(["primary", "accent", "background", "text"] as const).map((key) => (
        <ColorField key={key} label={t(`colors.${key}`)} value={theme[key]} onChange={(color) => onChange({ [key]: color })} />
      ))}
      {problems.map((p) => (
        <Alert key={p} tone="warning">
          {t(`contrast_${p}`)}
        </Alert>
      ))}
      <SelectField label={t("font")} value={theme.font} onChange={(e) => onChange({ font: e.target.value as PageTheme["font"] })}>
        {fonts.map((f) => (
          <option key={f} value={f}>
            {t(`fonts.${f}`)}
          </option>
        ))}
      </SelectField>
      <SelectField label={t("radius")} value={theme.radius} onChange={(e) => onChange({ radius: e.target.value as PageTheme["radius"] })}>
        {radii.map((r) => (
          <option key={r} value={r}>
            {t(`radii.${r}`)}
          </option>
        ))}
      </SelectField>
    </>
  );
}

function ColorField({ label, value, onChange }: { label: string; value: string; onChange: (color: string) => void }) {
  const id = useId();
  return (
    <div className="flex items-center justify-between gap-3">
      <label htmlFor={id} className="text-sm font-medium">
        {label}
      </label>
      <span className="flex items-center gap-2">
        <span dir="ltr" className="text-sm text-muted uppercase tabular-nums">
          {value}
        </span>
        <input
          id={id}
          type="color"
          value={value}
          onChange={(e) => onChange(e.target.value)}
          className={cn(control, "h-10 w-14 cursor-pointer p-1")}
        />
      </span>
    </div>
  );
}

type SectionProps = {
  section: PageSection;
  locales: Locale[];
  images: Props["images"];
  onChange: (change: Partial<PageSection>) => void;
  onMove?: (step: 1 | -1) => void;
  first: boolean;
  last: boolean;
};

function SectionControls({ section, locales, images, onChange, onMove, first, last }: SectionProps) {
  const t = useTranslations("design");
  const { type } = section;
  const name = t(`section_names.${type}`);
  const label = (text: string, l: Locale) => (locales.length > 1 ? `${text} (${localeNames[l]})` : text);
  const hasImage = images && (type === "hero" || type === "header");
  const hasText = type !== "header";
  return (
    <li className="border-b border-line">
      <div className="flex min-h-12 items-center gap-1">
        <label className="flex flex-1 cursor-pointer items-center gap-3 py-2">
          <input
            type="checkbox"
            checked={section.visible}
            onChange={(e) => onChange({ visible: e.target.checked })}
            className="size-4 accent-door"
          />
          <span className={cn(!section.visible && "text-muted")}>{name}</span>
        </label>
        {onMove && (
          <>
            <Button variant="ghost" size="sm" className="px-2" disabled={first} aria-label={t("up", { name })} onClick={() => onMove(-1)}>
              <ArrowUp aria-hidden className="size-4" />
            </Button>
            <Button variant="ghost" size="sm" className="px-2" disabled={last} aria-label={t("down", { name })} onClick={() => onMove(1)}>
              <ArrowDown aria-hidden className="size-4" />
            </Button>
          </>
        )}
      </div>
      {section.visible && (
        <details className="pb-3">
          <summary className="cursor-pointer text-sm text-door">{t("customize", { name })}</summary>
          <div className="grid gap-4 pt-3">
            <SelectField label={t("style")} value={section.variant} onChange={(e) => onChange({ variant: e.target.value })}>
              {variants[type].map((v) => (
                <option key={v} value={v}>
                  {t(`variants.${v as "plain"}`)}
                </option>
              ))}
            </SelectField>
            {type !== "footer" &&
              locales.map((l) => (
                <TextField
                  key={l}
                  label={label(t("section_title"), l)}
                  hint={l === locales[0] ? t("section_title_hint") : undefined}
                  dir={direction(l)}
                  maxLength={120}
                  value={section.title[l] ?? ""}
                  onChange={(e) => onChange({ title: { ...section.title, [l]: e.target.value } })}
                />
              ))}
            {hasText &&
              locales.map((l) => (
                <TextArea
                  key={l}
                  label={label(t(type === "hero" || type === "description" ? "replacement_text" : "section_text"), l)}
                  dir={direction(l)}
                  maxLength={2000}
                  rows={3}
                  value={section.text[l] ?? ""}
                  onChange={(e) => onChange({ text: { ...section.text, [l]: e.target.value } })}
                />
              ))}
            {hasImage && (
              <ImageField
                label={t(type === "hero" ? "hero_image" : "header_image")}
                hint={t(type === "hero" ? "hero_image_hint" : "header_image_hint")}
                uploadTo={images.uploadTo}
                value={section.image_id ? (images.known[section.image_id] ?? null) : null}
                onChange={(image) => {
                  if (image) images.onUpload(image);
                  onChange({ image_id: image?.id ?? null });
                }}
              />
            )}
          </div>
        </details>
      )}
    </li>
  );
}
