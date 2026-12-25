import { isLocale } from "@/i18n/config";
import { setLocale } from "@/i18n/set-locale";
import { request, requestData } from "@/lib/api";
import type { InvitationPreview, Me } from "@/lib/types";

export async function login({ email, password }: { email: string; password: string }) {
  // Forms may pass more fields than these, and the API refuses unknown ones.
  await request("/auth/login", { method: "POST", body: { email, password } });
  const me = await requestData<Me>("/auth/me");
  if (isLocale(me.user.locale)) setLocale(me.user.locale);
}

export const lookupInvitation = (token: string) =>
  requestData<InvitationPreview>("/invitations/lookup", { method: "POST", body: { token } });

export const acceptInvitation = (token: string) =>
  requestData<{ organization_id: string }>("/invitations/accept", { method: "POST", body: { token } });
