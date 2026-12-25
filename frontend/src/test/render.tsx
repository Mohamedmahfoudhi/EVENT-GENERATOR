import { render } from "@testing-library/react";
import { NextIntlClientProvider } from "next-intl";
import type { ReactNode } from "react";
import { vi } from "vitest";
import { Providers } from "@/components/layout/providers";
import { SessionProvider } from "@/components/layout/session";
import { EventContext } from "@/features/events/api";
import type { Event, Me, Membership } from "@/lib/types";
import messages from "../../messages/en.json";

export const me = (membership: Partial<Membership> = {}): Me => ({
  user: { id: "u1", email: "amira@example.tn", full_name: "Amira", locale: "en", is_super_admin: false },
  organizations: [
    {
      organization_id: "org-1",
      name: "ATIC",
      logo_url: "",
      status: "active",
      role: "organization_admin",
      permissions: [
        "organization.view",
        "organization.update",
        "members.view",
        "members.manage",
        "events.view",
        "events.all",
        "events.create",
        "events.update",
        "events.publish",
        "events.slug",
        "events.delete",
        "events.assign",
        "tickets.manage",
        "bookings.view",
        "bookings.manage",
        "checkin.scan",
        "checkin.undo",
        "reports.view",
        "subscription.view",
        "subscription.manage",
      ],
      ...membership,
    },
  ],
});

export function renderApp(ui: ReactNode, session: Me = me()) {
  return render(
    <NextIntlClientProvider locale="en" messages={messages} timeZone="Africa/Tunis">
      <Providers dir="ltr">
        <SessionProvider me={session}>{ui}</SessionProvider>
      </Providers>
    </NextIntlClientProvider>,
  );
}

export const testEvent = (event: Partial<Event> = {}): Event => ({
  id: "e1",
  organization_id: "org-1",
  slug: "ai-conference",
  public_url: "http://localhost:3100/e/ai-conference",
  status: "draft",
  visibility: "public",
  category: "conference",
  default_locale: "fr",
  translations: {
    fr: { title: "Conférence IA", summary: "", description: "", seo_title: "", seo_description: "" },
    ar: { title: "مؤتمر الذكاء", summary: "", description: "", seo_title: "", seo_description: "" },
  },
  venue_type: "in_person",
  venue_name: "Cité de la culture",
  venue_address: "",
  venue_city: "Tunis",
  online_url: "",
  starts_at: "2027-03-10T08:00:00Z",
  ends_at: "2027-03-10T16:00:00Z",
  time_zone: "Africa/Tunis",
  capacity: null,
  seats_reserved: 0,
  cover: null,
  published_at: null,
  created_at: "2026-12-01T08:00:00Z",
  missing: [],
  ...event,
});

export const renderEvent = (ui: ReactNode, event: Partial<Event> = {}, session?: Me) =>
  renderApp(<EventContext value={testEvent(event)}>{ui}</EventContext>, session);

type Reply = { status?: number; body?: unknown };

/** Answers API calls from a table such as { "POST /auth/login": { status: 204 } }. */
export function mockApi(routes: Record<string, Reply>) {
  const fetch = vi.fn(async (url: string, init?: RequestInit) => {
    const reply = routes[`${init?.method ?? "GET"} ${url.replace("/api/v1", "").split("?")[0]}`];
    if (!reply) throw new Error(`unexpected call ${init?.method} ${url}`);
    const status = reply.status ?? 200;
    return new Response(status === 204 ? null : JSON.stringify(reply.body ?? ""), { status });
  });
  vi.stubGlobal("fetch", fetch);
  return fetch;
}

export const apiError = (status: number, code: string, fields?: object[]): Reply => ({
  status,
  body: { error: { code, message: "", fields, request_id: "r" } },
});
