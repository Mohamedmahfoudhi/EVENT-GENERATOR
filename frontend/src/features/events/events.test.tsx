import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import type { Program } from "@/lib/types";
import { me, mockApi, renderApp, renderEvent, testEvent } from "@/test/render";
import { defaultPage } from "@/test/page";
import { router } from "@/test/setup";
import { CreateWizard } from "./create-wizard";
import { DetailsForm } from "./details-form";
import { EventList } from "./event-list";
import { EventShell } from "./event-shell";
import { ProgramEditor } from "./program";
import { moveSpeaker, removeSpeaker } from "./program-data";
import { PublicAddress } from "./public-address";

const sent = (fetch: ReturnType<typeof mockApi>, method: string) => {
  const call = fetch.mock.calls.find(([, init]) => init?.method === method);
  return call && JSON.parse(call[1]!.body as string);
};

const template = (id: string, category: string) => ({
  id, key: id, category, name: { en: `Template ${id}` }, description: {}, config: defaultPage, position: 1, active: true,
});

describe("CreateWizard", () => {
  it("asks for the title before the dates, and sends the clock of the event", async () => {
    const fetch = mockApi({
      "GET /templates": { body: { data: [template("t1", "conference"), template("t2", "seminar")] } },
      "POST /organizations/org-1/events": { status: 201, body: { data: testEvent() } },
    });
    renderApp(<CreateWizard />);
    await userEvent.click(screen.getByRole("button", { name: "Continue" }));
    expect(await screen.findByText("Fill in this field.")).toBeVisible();
    await userEvent.type(screen.getByLabelText("Title"), "AI day");
    await userEvent.click(screen.getByRole("button", { name: "Continue" }));
    const start = await screen.findByLabelText("Starts");
    await userEvent.type(start, "2027-07-10T09:00");
    expect(screen.getByLabelText("Ends")).toHaveValue("2027-07-10T11:00");
    await userEvent.selectOptions(screen.getByLabelText("Time zone"), "Europe/Paris");
    await userEvent.click(screen.getByRole("button", { name: "Continue" }));
    expect(await screen.findByRole("radio", { name: /Template t1/ })).toBeChecked();
    await userEvent.click(screen.getByRole("radio", { name: /Template t2/ }));
    await userEvent.click(screen.getByRole("button", { name: "Create the draft" }));
    await waitFor(() => expect(router.push).toHaveBeenCalledWith("/organizations/org-1/events/e1"));
    expect(sent(fetch, "POST")).toMatchObject({ title: "AI day", starts_at: "2027-07-10T07:00:00.000Z", default_locale: "en", template_id: "t2" });
  });
});

describe("EventList", () => {
  it("invites managers to create, and tells others to wait", async () => {
    mockApi({ "GET /organizations/org-1/events": { body: { data: [], meta: { page: 1, per_page: 20, total: 0 } } } });
    const view = renderApp(<EventList />);
    expect(await screen.findByRole("link", { name: "Create an event" })).toBeVisible();
    view.unmount();
    renderApp(<EventList />, me({ role: "event_staff", permissions: ["organization.view", "events.view"] }));
    expect(await screen.findByText(/when an admin assigns them/)).toBeVisible();
    expect(screen.queryByRole("link", { name: "Create an event" })).toBeNull();
  });
});

describe("EventShell", () => {
  it("only publishes a complete draft", async () => {
    mockApi({ "GET /events/e1": { body: { data: testEvent({ missing: [{ field: "venue_name", code: "required" }] }) } } });
    renderApp(<EventShell>content</EventShell>);
    expect(await screen.findByRole("button", { name: "Publish" })).toBeDisabled();
  });

  it("asks before cancelling", async () => {
    const published = testEvent({ status: "published" });
    const fetch = mockApi({
      "GET /events/e1": { body: { data: published } },
      "PATCH /events/e1/status": { body: { data: { ...published, status: "cancelled" } } },
    });
    renderApp(<EventShell>content</EventShell>);
    await userEvent.click(await screen.findByRole("button", { name: "More actions" }));
    await userEvent.click(await screen.findByRole("menuitem", { name: "Cancel the event" }));
    const dialog = await screen.findByRole("dialog", { name: "Cancel this event?" });
    expect(sent(fetch, "PATCH")).toBeUndefined();
    await userEvent.click(within(dialog).getByRole("button", { name: "Cancel the event" }));
    expect(await screen.findByText("Cancelled")).toBeVisible();
    expect(sent(fetch, "PATCH")).toEqual({ status: "cancelled" });
  });

  it("hides what staff cannot do", async () => {
    mockApi({ "GET /events/e1": { body: { data: testEvent() } } });
    renderApp(<EventShell>content</EventShell>, me({ role: "event_staff", permissions: ["events.view"] }));
    expect(await screen.findByRole("link", { name: "Preview" })).toBeVisible();
    expect(screen.queryByRole("button")).toBeNull();
  });
});

describe("DetailsForm", () => {
  it("shows the language that has an error", async () => {
    mockApi({});
    renderEvent(<DetailsForm />);
    await userEvent.click(screen.getByRole("tab", { name: "العربية" }));
    await userEvent.clear(screen.getByLabelText("Title"));
    await userEvent.click(screen.getByRole("tab", { name: "Français" }));
    await userEvent.click(screen.getByRole("button", { name: "Save changes" }));
    expect(await screen.findByText("Fill in this field.")).toBeVisible();
    expect(screen.getByRole("tab", { name: /العربية/ })).toHaveAttribute("aria-selected", "true");
  });

  it("is locked once the event is over", () => {
    renderEvent(<DetailsForm />, { status: "completed" });
    expect(screen.getByText(/cannot change any more/)).toBeVisible();
    expect(screen.getByLabelText("Title")).toBeDisabled();
    expect(screen.queryByRole("button", { name: "Save changes" })).toBeNull();
  });
});

const program: Program = {
  speakers: ["Leila", "Sami", "Amira"].map((name) => ({ name, headline: {}, bio: {}, photo: null })),
  sessions: [
    { title: { fr: "Débat" }, description: {}, room: "", speakers: [0, 2], starts_at: "2027-03-10T08:00:00Z", ends_at: "2027-03-10T09:00:00Z" },
  ],
  sponsors: [],
};

describe("program", () => {
  it("keeps sessions linked to the same people", () => {
    const names = (p: Program) => p.sessions[0].speakers.map((i) => p.speakers[i].name);
    expect(names(moveSpeaker(program, 2, 1))).toEqual(["Leila", "Amira"]);
    expect(names(removeSpeaker(program, 1))).toEqual(["Leila", "Amira"]);
    expect(names(removeSpeaker(program, 0))).toEqual(["Amira"]);
  });

  it("adds a session with its speakers", async () => {
    const fetch = mockApi({
      "GET /events/e1/program": { body: { data: program } },
      "PUT /events/e1/program": { body: { data: program } },
    });
    renderEvent(<ProgramEditor />);
    await userEvent.click(await screen.findByRole("button", { name: "Add a session" }));
    await userEvent.type(screen.getByLabelText("Title (Français)"), "Ouverture");
    await userEvent.type(screen.getByLabelText("Ends"), "2027-03-10T10:00");
    await userEvent.click(screen.getByRole("checkbox", { name: "Sami" }));
    await userEvent.click(screen.getByRole("button", { name: "Save changes" }));
    expect(await screen.findByText("Changes saved")).toBeVisible();
    expect(sent(fetch, "PUT").sessions[1]).toMatchObject({
      title: { fr: "Ouverture" },
      speakers: [1],
      starts_at: "2027-03-10T08:00:00.000Z",
      ends_at: "2027-03-10T09:00:00.000Z",
    });
  });
});

describe("PublicAddress", () => {
  it("copies when the device cannot share", async () => {
    const user = userEvent.setup();
    const write = vi.spyOn(navigator.clipboard, "writeText").mockResolvedValue();
    renderEvent(<PublicAddress />, { status: "published" });
    await user.click(screen.getByRole("button", { name: "Share" }));
    expect(await screen.findByText("Address copied")).toBeVisible();
    expect(write).toHaveBeenCalledWith("http://localhost:3100/e/ai-conference");
  });

  it("proposes another address when one is taken", async () => {
    mockApi({ "GET /events/e1/slug-check": { body: { data: { slug: "x", available: false, reason: "taken", suggestion: "forum-k3m2p" } } } });
    renderEvent(<PublicAddress />);
    await userEvent.click(screen.getByRole("button", { name: "Change the address" }));
    const input = screen.getByLabelText("End of the address");
    await userEvent.clear(input);
    await userEvent.type(input, "forum");
    await userEvent.click(await screen.findByRole("button", { name: "Use forum-k3m2p" }));
    expect(input).toHaveValue("forum-k3m2p");
  });
});
