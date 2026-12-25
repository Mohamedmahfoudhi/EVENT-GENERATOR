import { render } from "@testing-library/react";
import { NextIntlClientProvider } from "next-intl";
import type { ReactNode } from "react";
import { vi } from "vitest";
import { Providers } from "@/components/layout/providers";
import { SessionProvider } from "@/components/layout/session";
import type { Me, Membership } from "@/lib/types";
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
      permissions: ["organization.view", "organization.update", "members.view", "members.manage"],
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
