import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import type { Scan, ScannedTicket, ScanResult } from "@/lib/types";
import { me, mockApi, renderEvent } from "@/test/render";
import { CheckIn } from "./check-in";

const ticket: ScannedTicket = {
  id: "t1", holder_name: "Sami", type_name: { en: "Seat" }, category: "standard", status: "valid", reference: "ABCD2345", checked_in_at: null,
};
const api = (result: ScanResult, entered: string | null) =>
  mockApi({
    "GET /events/e1/check-ins": { body: { data: { expected: 20, checked_in: 3 } } },
    "GET /events/e1/check-ins/search": { body: { data: [ticket] } },
    "POST /events/e1/check-ins": { body: { data: { result, ticket: { ...ticket, checked_in_at: entered } } satisfies Scan } },
    "DELETE /events/e1/check-ins/t1": { status: 204 },
  });

async function enterByName() {
  await userEvent.type(screen.getByLabelText("Name, email or reference"), "sami");
  await userEvent.click(await screen.findByRole("button", { name: "Check in Sami" }));
}

describe("CheckIn", () => {
  it("lets a person in by name, and corrects a mistake", async () => {
    const fetch = api("accepted", "2027-03-10T08:12:00Z");
    renderEvent(<CheckIn />, { status: "published" });
    expect(await screen.findByText("3 of 20 people have arrived")).toBeVisible();
    await enterByName();
    const answer = (await screen.findByText("Welcome")).parentElement!;
    expect(answer).toHaveTextContent("Sami");
    await userEvent.click(screen.getByRole("button", { name: "Undo" }));
    await waitFor(() => expect(screen.queryByText("Welcome")).toBeNull());
    expect(fetch.mock.calls.some(([, init]) => init?.method === "DELETE")).toBe(true);
  });

  it("warns about a used ticket, and staff cannot undo", async () => {
    api("already", "2027-03-10T08:12:00Z");
    renderEvent(<CheckIn />, { status: "published" }, me({ role: "event_staff", permissions: ["events.view", "checkin.scan"] }));
    await enterByName();
    const answer = (await screen.findByText("Already used")).parentElement!;
    expect(within(answer).getByText(/Entered .*09:12/)).toBeVisible();
    expect(screen.queryByRole("button", { name: "Undo" })).toBeNull();
  });

  it("explains why the camera does not start", async () => {
    api("accepted", null);
    renderEvent(<CheckIn />, { status: "published" });
    vi.stubGlobal("navigator", Object.assign(Object.create(navigator), { mediaDevices: undefined }));
    await userEvent.click(screen.getByRole("button", { name: "Start the camera" }));
    expect(await screen.findByText(/only works over a secure connection/)).toBeVisible();
  });
});
