import { z } from "zod";
import { locales } from "@/i18n/config";
import { organizationTypes, roles } from "./types";

// Messages are keys of the "validation" translations. The API applies the same rules again.
const text = (max: number) => z.string().trim().max(max, "max");
const email = z.string().trim().min(1, "required").pipe(z.email("email"));
const optional = (schema: z.ZodType<string>) => z.literal("").or(schema);

export const loginSchema = z.object({ email, password: z.string().min(1, "required") });
export const emailSchema = z.object({ email });
export const passwordSchema = z.string().min(1, "required").min(10, "min").max(128, "max");
export const registerSchema = z.object({
  full_name: text(120).min(1, "required"),
  email,
  password: passwordSchema,
});
export const resetSchema = z.object({ password: passwordSchema });
export const changePasswordSchema = z.object({
  current_password: z.string().min(1, "required"),
  new_password: passwordSchema,
});
export const accountSchema = z.object({ full_name: text(120).min(1, "required"), locale: z.enum(locales) });
export const createOrganizationSchema = z.object({
  name: text(160).min(1, "required").min(2, "too_short"),
  type: z.enum(organizationTypes),
});
export const organizationSchema = createOrganizationSchema.extend({
  description: text(2000),
  email: optional(z.email("email")),
  phone: optional(z.string().regex(/^\+?[0-9][0-9 ()./-]{5,23}$/, "phone")),
  website: optional(z.url({ protocol: /^https?$/, error: "http_url" })),
  address_line: text(200),
  city: text(100),
  postal_code: text(12),
  country: z.string(),
});
export const inviteSchema = z.object({ email, role: z.enum(roles) });
