import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { PlanEditor } from "@/features/admin/plans";
import { OrganizationStatistics } from "@/features/reports/organization-statistics";
import type { Plan, Subscription as Data } from "@/lib/types";
import { me, mockApi, renderApp } from "@/test/render";
import { PlanNotice } from "./notices";
import { Subscription } from "./subscription";

const params = vi.hoisted(() => ({ current: {} as Record<string, string> }));
vi.mock("next/navigation", async (original) => ({
  ...(await original<object>()),
  useParams: () => ({ orgId: "org-1", ...params.current }),
  useRouter: () => ({ push: vi.fn(), refresh: vi.fn() }),
}));

const plan = (change: Partial<Plan>): Plan => ({
  id: "free", name: { en: "Free" }, description: {}, price_millimes: null, max_published_events: 1, max_members: 3, max_registrations: 100,
  max_storage_mb: 2000, custom_branding: false, analytics: false, position: 1, active: true, is_default: true, ...change,
});
const free = plan({});
const pro = plan({ id: "pro", name: { en: "Pro" }, price_millimes: 49_500, max_published_events: null, analytics: true, is_default: false });
const data = (change: Partial<Data> = {}): Data => ({
  plan: free, since: null, ends_at: null, request: null, offered: [free, pro],
  usage: { published_events: 1, members: 2, registrations: 40, storage_bytes: 1_500_000 }, ...change,
});
const path = "/organizations/org-1/subscription";

describe("Subscription", () => {
  it("compares usage with the limits and asks for another plan", async () => {
    const fetch = mockApi({ [`GET ${path}`]: { body: { data: data() } }, [`POST ${path}/request`]: { status: 201, body: { data: data() } } });
    renderApp(<Subscription supportEmail="help@example.tn" />);
    expect(await screen.findByText("1 of 1")).toHaveClass("text-danger");
    expect(screen.getByText("40 of 100")).not.toHaveClass("text-danger");
    expect(screen.getByText("1.5 MB of 2 GB")).toBeVisible();
    expect(screen.getByText("49.5 TND per month")).toBeVisible();
    expect(screen.getByRole("link", { name: "help@example.tn" })).toBeVisible();
    await userEvent.click(screen.getByRole("button", { name: "Ask for Pro" }));
    await userEvent.type(within(screen.getByRole("dialog")).getByLabelText("Message"), "Call me");
    await userEvent.click(screen.getByRole("button", { name: "Send the request" }));
    const post = fetch.mock.calls.find(([, init]) => init?.method === "POST")!;
    expect(JSON.parse(post[1]!.body as string)).toEqual({ plan_id: "pro", message: "Call me" });
  });

  it("shows a pending request instead of the buttons", async () => {
    const request = { id: "r1", plan_id: "pro", message: "", created_at: "2027-01-01T00:00:00Z" };
    mockApi({ [`GET ${path}`]: { body: { data: data({ request }) } } });
    renderApp(<Subscription supportEmail="" />);
    expect(await screen.findByText(/Your request for the Pro plan/)).toBeVisible();
    expect(screen.queryByRole("button", { name: "Ask for Pro" })).toBeNull();
  });
});

describe("PlanNotice", () => {
  it("warns about a full limit and a near end", async () => {
    mockApi({ [`GET ${path}`]: { body: { data: data({ ends_at: new Date(Date.now() + 86_400_000).toISOString() }) } } });
    renderApp(<PlanNotice />);
    expect(await screen.findByText("You have published all the events of your plan.")).toBeVisible();
    expect(screen.getByText(/Your plan ends on/)).toBeVisible();
  });

  it("stays silent without a problem", async () => {
    const fetch = mockApi({ [`GET ${path}`]: { body: { data: data({ plan: pro }) } } });
    const { container } = renderApp(<PlanNotice />);
    await vi.waitFor(() => expect(fetch).toHaveBeenCalled());
    expect(container.querySelector("[role=status]")).toBeNull();
  });
});

it("explains statistics that are not in the plan", async () => {
  mockApi({ "GET /organizations/org-1/statistics": { status: 403, body: { error: { code: "plan_analytics", message: "", fields: [] } } } });
  renderApp(<OrganizationStatistics />, me({ permissions: ["reports.view"] }));
  expect(await screen.findByText("Statistics are not part of your plan.")).toBeVisible();
  expect(screen.queryByRole("link")).toBeNull(); // only admins see the subscription
});

it("saves a plan with its price in dinars and empty limits", async () => {
  params.current = { planId: "free" };
  const fetch = mockApi({ "GET /admin/plans": { body: { data: [free, pro] } }, "PUT /admin/plans/free": { body: { data: free } } });
  renderApp(<PlanEditor />);
  await userEvent.type(await screen.findByLabelText("Price per month, in dinars"), "12,345");
  await userEvent.clear(screen.getByLabelText("Team members"));
  await userEvent.clear(screen.getByLabelText("Tickets per event"));
  await userEvent.type(screen.getByLabelText("Tickets per event"), "abc");
  expect(screen.getByRole("checkbox", { name: /Default plan/ })).toBeDisabled();
  await userEvent.click(screen.getByRole("button", { name: "Save changes" }));
  const body = JSON.parse(fetch.mock.calls.find(([, init]) => init?.method === "PUT")![1]!.body as string);
  expect(body).toMatchObject({ price_millimes: 12_345, max_members: null, max_registrations: -1, max_published_events: 1 });
  expect(body).not.toHaveProperty("id");
});
