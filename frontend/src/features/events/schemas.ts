import { z } from "zod";
import { locales } from "@/i18n/config";
import { categories, venueTypes, visibilities } from "@/lib/types";

// Messages are keys of the "validation" translations. The API applies the same rules again.
const text = (max: number) => z.string().trim().max(max, "max");
const url = (max: number) => z.literal("").or(z.url({ protocol: /^https?$/, error: "http_url" }).max(max, "max"));
const title = text(160).min(1, "required");
const local = z.string().min(1, "required");

const inOrder = { error: "gtfield", path: ["ends_at"], when: () => true };
const endsAfterStart = (v: { starts_at: string; ends_at: string }) => !v.starts_at || !v.ends_at || v.ends_at > v.starts_at;

export const createEventSchema = z
  .object({
    title,
    category: z.enum(categories),
    default_locale: z.enum(locales),
    starts_at: local,
    ends_at: local,
    time_zone: z.string(),
    venue_type: z.enum(venueTypes),
  })
  .refine(endsAfterStart, inOrder);

export const eventSchema = z
  .object({
    default_locale: z.enum(locales),
    translations: z.partialRecord(
      z.enum(locales),
      z.object({
        title,
        summary: text(300),
        description: text(10000),
        seo_title: text(70),
        seo_description: text(170),
      }),
    ),
    category: z.enum(categories),
    visibility: z.enum(visibilities),
    venue_type: z.enum(venueTypes),
    venue_name: text(160),
    venue_address: text(200),
    venue_city: text(100),
    online_url: url(500),
    starts_at: local,
    ends_at: local,
    time_zone: z.string(),
    capacity: z.literal("").or(z.string().regex(/^[1-9][0-9]{0,5}$/, "count")),
    cover: z.object({ id: z.string(), url: z.string() }).nullable(),
  })
  .refine(endsAfterStart, inOrder);

export type EventForm = z.infer<typeof eventSchema>;

const localized = (max: number) => z.partialRecord(z.enum(locales), text(max));
const image = z.object({ id: z.string(), url: z.string() }).nullable();

export const speakerSchema = z.object({ name: text(120).min(1, "required"), headline: localized(160), bio: localized(2000), photo: image });
export const sponsorSchema = z.object({ name: text(120).min(1, "required"), website: url(300), logo: image });

/** The title is required in the main language of the event. */
export const sessionSchema = (main: (typeof locales)[number]) =>
  z
    .object({
      starts_at: local,
      ends_at: local,
      title: localized(200),
      description: localized(2000),
      room: text(100),
      speakers: z.array(z.string()),
    })
    .refine(endsAfterStart, inOrder)
    .refine((v) => !!v.title[main], { error: "required", path: ["title", main], when: () => true });
