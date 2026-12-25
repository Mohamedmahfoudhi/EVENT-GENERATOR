import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import { apiError, me, mockApi, renderApp } from "@/test/render";
import { Team } from "./team";

const member = (id: string, user_id: string, full_name: string, role: string) => ({
  id, user_id, full_name, role, email: `${id}@example.tn`, joined_at: "2026-12-01T10:00:00Z",
});
const list = {
  body: {
    data: [member("m1", "u1", "Amira", "organization_admin"), member("m2", "u2", "Sami", "event_staff")],
    meta: { page: 1, per_page: 20, total: 2 },
  },
};
const base = { "GET /organizations/org-1/members": list, "GET /organizations/org-1/invitations": { body: { data: [] } } };

describe("Team", () => {
  it("lets an admin remove someone after a confirmation", async () => {
    const fetch = mockApi({ ...base, "DELETE /organizations/org-1/members/m2": { status: 204 } });
    renderApp(<Team />);
    await userEvent.click(await screen.findByRole("button", { name: "Remove" }));
    const dialog = await screen.findByRole("dialog", { name: "Remove Sami?" });
    expect(fetch.mock.calls.some(([, init]) => init?.method === "DELETE")).toBe(false);
    await userEvent.click(within(dialog).getByRole("button", { name: "Remove" }));
    expect(await screen.findByText("Sami was removed")).toBeVisible();
  });

  it("explains why the last admin cannot change role", async () => {
    mockApi({ ...base, "PATCH /organizations/org-1/members/m1": apiError(409, "last_admin") });
    renderApp(<Team />);
    await userEvent.selectOptions(await screen.findByLabelText("Role of Amira"), "event_staff");
    expect(await screen.findByText(/needs at least one admin/)).toBeVisible();
    expect(screen.getByLabelText("Role of Amira")).toHaveValue("organization_admin");
  });

  it.each([
    ["an event manager", { role: "event_manager" as const, permissions: ["organization.view" as const, "members.view" as const] }],
    ["a suspended organization", { status: "suspended" as const }],
  ])("is read-only for %s", async (_, membership) => {
    mockApi(base);
    renderApp(<Team />, me(membership));
    expect(await screen.findByText("Sami")).toBeVisible();
    expect(screen.queryByRole("button", { name: "Invite someone" })).toBeNull();
    expect(screen.queryByRole("button", { name: "Remove" })).toBeNull();
    expect(screen.queryByRole("combobox")).toBeNull();
  });
});
