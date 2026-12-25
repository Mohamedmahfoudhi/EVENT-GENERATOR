import { z } from "zod";
import { locales } from "@/i18n/config";
import { ticketCategories } from "@/lib/types";

// Messages are keys of the "validation" translations. The API applies the same rules again.
const text = (max: number) => z.string().trim().max(max, "max");

export const bookingSchema = z.object({
  full_name: text(120).min(1, "required"),
  email: z.string().trim().min(1, "required").pipe(z.email("email")),
  phone: z.literal("").or(z.string().regex(/^\+?[0-9][0-9 ()./-]{5,23}$/, "phone")),
  names: z.array(text(120)),
});

/** The name is required in the main language of the event. */
export const ticketTypeSchema = (main: (typeof locales)[number]) =>
  z
    .object({
      category: z.enum(ticketCategories),
      name: z.partialRecord(z.enum(locales), text(120)),
      description: z.partialRecord(z.enum(locales), text(500)),
      quantity: z.string().regex(/^[1-9][0-9]{0,5}$/, "count"),
      max_per_booking: z.string().regex(/^([1-9]|[1-4][0-9]|50)$/, "max_50"),
      sales_start_at: z.string(),
      sales_end_at: z.string(),
      active: z.boolean(),
    })
    .refine((v) => !!v.name[main], { error: "required", path: ["name", main], when: () => true })
    .refine((v) => !v.sales_start_at || !v.sales_end_at || v.sales_end_at > v.sales_start_at, {
      error: "gtfield",
      path: ["sales_end_at"],
      when: () => true,
    });
