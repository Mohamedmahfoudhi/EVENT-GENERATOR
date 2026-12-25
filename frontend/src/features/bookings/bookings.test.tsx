import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { EventSite } from "@/features/site/event-site";
import type { Booking, OwnBooking, SiteData, TicketOffer, TicketType } from "@/lib/types";
import { defaultPage } from "@/test/page";
import { apiError, me, mockApi, renderApp, renderEvent, testEvent } from "@/test/render";
import { BookingView } from "./booking-view";
import { Participants } from "./participants";
import { TicketTypes } from "./ticket-types";

const organizer = { name: "ATIC", description: "", email: "contact@atic.tn", phone: "", website: "", logo_url: "" };
const offer = (change: Partial<TicketOffer> = {}): TicketOffer => ({
  id: "k1", category: "standard", name: { en: "Seat" }, description: {}, price_millimes: 0,
  sales_start_at: null, sales_end_at: null, status: "available", max: 3, ...change,
});
const site = (tickets: TicketOffer[], change: Partial<SiteData> = {}): SiteData => ({
  ...testEvent({ status: "published" }), indexable: true, organizer, page: defaultPage, images: {}, tickets, credit: true,
  program: { speakers: [], sessions: [], sponsors: [] }, ...change,
});
const book = "POST /public/events/ai-conference/bookings";
const calls = (fetch: ReturnType<typeof mockApi>, method: string) => fetch.mock.calls.filter(([, init]) => init?.method === method).map(([, init]) => init!);

describe("booking on the event page", () => {
  it("repeats a request with the same key, and changes the key with the content", async () => {
    const fetch = mockApi({ [book]: apiError(500, "internal_error") });
    renderApp(<EventSite data={site([offer()])} booking={{ key: "secret", invite: "" }} />);
    await userEvent.click(screen.getByRole("button", { name: "Confirm my registration" }));
    expect(await screen.findAllByText("Fill in this field.")).toHaveLength(2);
    await userEvent.type(screen.getByLabelText("Full name"), "Amira");
    await userEvent.type(screen.getByLabelText("Email address"), "amira@example.tn");
    const send = screen.getByRole("button", { name: "Confirm my registration" });
    await userEvent.click(send);
    await screen.findByText(/Something went wrong/);
    await userEvent.click(send);
    await waitFor(() => expect(calls(fetch, "POST")).toHaveLength(2));
    await userEvent.type(screen.getByLabelText("Full name"), " B");
    await userEvent.click(send);
    await waitFor(() => expect(calls(fetch, "POST")).toHaveLength(3));
    const keys = calls(fetch, "POST").map((c) => (c.headers as Record<string, string>)["Idempotency-Key"]);
    expect(keys[0]).toMatch(/^[0-9a-f]{32}$/);
    expect(keys[1]).toBe(keys[0]);
    expect(keys[2]).not.toBe(keys[0]);
    expect(JSON.parse(calls(fetch, "POST")[0].body as string)).toMatchObject({ key: "secret", items: [{ ticket_type_id: "k1", quantity: 1 }] });
  });

  it("books several tickets with names, up to the limit", async () => {
    const assign = vi.spyOn(window.location, "assign").mockImplementation(() => {});
    const fetch = mockApi({ [book]: { status: 201, body: { data: { reference: "ABCD2345", token: "tok" } } } });
    renderApp(<EventSite data={site([offer(), offer({ id: "k2", name: { en: "VIP" }, max: 1 })])} booking={{ key: "", invite: "" }} />);
    expect(screen.queryByLabelText("Full name")).toBeNull();
    const seats = within(screen.getByRole("group", { name: "Number of tickets, Seat" }));
    await userEvent.click(seats.getByRole("button", { name: "One more" }));
    const vip = within(screen.getByRole("group", { name: "Number of tickets, VIP" }));
    await userEvent.click(vip.getByRole("button", { name: "One more" }));
    expect(vip.getByRole("button", { name: "One more" })).toBeDisabled();
    await userEvent.type(screen.getByLabelText("Full name"), "Amira");
    await userEvent.type(screen.getByLabelText("Email address"), "amira@example.tn");
    await userEvent.type(screen.getByLabelText("Person 2, VIP"), "Sami");
    await userEvent.click(screen.getByRole("button", { name: "Confirm 2 tickets" }));
    await waitFor(() => expect(assign).toHaveBeenCalledWith("/booking/ABCD2345?token=tok&lang=en"));
    expect(JSON.parse(calls(fetch, "POST")[0].body as string).items).toEqual([
      { ticket_type_id: "k1", quantity: 1, names: [""] },
      { ticket_type_id: "k2", quantity: 1, names: ["Sami"] },
    ]);
  });

  it("offers nothing when tickets are gone or registration is closed", () => {
    const view = renderApp(<EventSite data={site([offer({ status: "sold_out", max: 0 })])} booking={{ key: "", invite: "" }} />);
    expect(screen.getByRole("region", { name: "Tickets" })).toHaveTextContent("Full");
    expect(screen.queryByRole("link", { name: "Register" })).toBeNull();
    view.unmount();
    renderApp(<EventSite data={site([offer()], { status: "closed" })} booking={{ key: "", invite: "" }} />);
    expect(screen.queryByRole("region", { name: "Tickets" })).toBeNull();
  });

  it("does not book from a preview", () => {
    renderApp(<EventSite data={site([offer()])} />);
    expect(screen.getByRole("button", { name: "Confirm my registration" })).toBeDisabled();
  });
});

const own: OwnBooking = {
  reference: "ABCD2345", status: "confirmed", full_name: "Amira", email: "amira@example.tn", event: testEvent({ status: "published" }), organizer,
  online_url: "", can_cancel: true,
  tickets: [{ id: "t1", holder_name: "Amira", type_id: "k1", type_name: { en: "Seat" }, category: "standard", status: "valid", checked_in_at: null, qr: "data:image/png;base64,AA" }],
};

it("a participant cancels with the key of the link", async () => {
  const cancelled = { ...own, status: "cancelled", can_cancel: false, tickets: [{ ...own.tickets[0], status: "cancelled", qr: "" }] };
  const fetch = mockApi({ "POST /public/bookings/ABCD2345/cancel": { body: { data: cancelled } } });
  renderApp(<BookingView initial={own} token="tok" />);
  expect(screen.getByRole("img", { name: "QR code of the ticket of Amira" })).toBeVisible();
  await userEvent.click(screen.getByRole("button", { name: "Cancel my registration" }));
  await userEvent.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Cancel my registration" }));
  expect(await screen.findByText("This ticket is no longer valid.")).toBeVisible();
  expect(screen.queryByRole("img")).toBeNull();
  expect(screen.queryByRole("button", { name: "Cancel my registration" })).toBeNull();
  expect(calls(fetch, "POST")[0].headers).toMatchObject({ "Booking-Token": "tok" });
});

const type: TicketType = {
  ...offer({ name: { fr: "Entrée" } }), quantity: 10, reserved: 4, max_per_booking: 5, active: true,
};

describe("TicketTypes", () => {
  it("creates a ticket in the languages and the clock of the event", async () => {
    const fetch = mockApi({
      "GET /events/e1/ticket-types": { body: { data: [] } },
      "POST /events/e1/ticket-types": { status: 201, body: { data: type } },
    });
    renderEvent(<TicketTypes />);
    await userEvent.click(await screen.findByRole("button", { name: "Add a ticket" }));
    const dialog = within(screen.getByRole("dialog"));
    await userEvent.type(dialog.getByLabelText("Quantity"), "80");
    await userEvent.click(dialog.getByRole("button", { name: "Add a ticket" }));
    expect(await dialog.findByText("Fill in this field.")).toBeVisible();
    await userEvent.type(dialog.getByLabelText("Name (Français)"), "Entrée");
    await userEvent.type(dialog.getByLabelText("Registration closes (optional)"), "2027-03-09T18:00");
    await userEvent.click(dialog.getByRole("button", { name: "Add a ticket" }));
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    expect(JSON.parse(calls(fetch, "POST")[0].body as string)).toMatchObject({
      category: "standard", name: { fr: "Entrée" }, quantity: 80, max_per_booking: 5, active: true, sales_start_at: null, sales_end_at: "2027-03-09T17:00:00.000Z",
    });
  });

  it("only shows numbers to people who cannot change them", async () => {
    mockApi({ "GET /events/e1/ticket-types": { body: { data: [type] } } });
    renderEvent(<TicketTypes />, { capacity: 50, seats_reserved: 4 }, me({ role: "event_staff", permissions: ["events.view"] }));
    expect(await screen.findByText("4 of 10 booked")).toBeVisible();
    expect(screen.getByText("Places taken: 4 of 50")).toBeVisible();
    expect(screen.queryByRole("button")).toBeNull();
  });
});

it("an organizer cancels a registration", async () => {
  const booking: Booking = {
    id: "b1", reference: "ABCD2345", status: "confirmed", full_name: "Sami", email: "sami@example.tn", phone: "", cancelled_at: null, cancelled_by: null,
    created_at: "2027-01-01T08:00:00Z", tickets: [{ ...own.tickets[0], holder_name: "Sami" }],
  };
  const fetch = mockApi({
    "GET /events/e1/bookings": { body: { data: [booking], meta: { page: 1, per_page: 25, total: 1 } } },
    "GET /events/e1/ticket-types": { body: { data: [type] } },
    "POST /events/e1/bookings/b1/cancel": { body: { data: booking } },
  });
  renderEvent(<Participants />, { status: "published" });
  await userEvent.click(await screen.findByRole("button", { name: "Actions for Sami" }));
  await userEvent.click(await screen.findByRole("menuitem", { name: "Cancel the registration" }));
  await userEvent.click(within(await screen.findByRole("dialog")).getByRole("button", { name: "Cancel the registration" }));
  await waitFor(() => expect(calls(fetch, "POST")).toHaveLength(1));
});
