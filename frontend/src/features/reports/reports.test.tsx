import { fireEvent, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import { Columns, niceMax } from "@/components/charts/columns";
import type { EventStats } from "@/lib/types";
import { mockApi, renderApp, renderEvent } from "@/test/render";
import { EventStatistics, withQuietHours } from "./event-statistics";

it("rounds the axis up to a clean number", () => {
  expect([0, 1, 3, 5, 11, 23, 87, 100, 101, 950].map(niceMax)).toEqual([1, 1, 3, 6, 20, 40, 100, 100, 200, 1000]);
});

it("shows the quiet hours of a day, but not the nights", () => {
  const at = (hour: string) => ({ hour, arrivals: 1 });
  expect(withQuietHours([at("2027-03-10T09:00"), at("2027-03-10T12:00"), at("2027-03-11T09:00")]).map((a) => [a.hour.slice(8), a.arrivals])).toEqual([
    ["10T09:00", 1], ["10T10:00", 0], ["10T11:00", 0], ["10T12:00", 1], ["11T09:00", 1],
  ]);
});

describe("Columns", () => {
  it("gives every value to the keyboard and in a table", async () => {
    const columns = [2, 0, 7].map((value, i) => ({ key: `${i}`, label: `Day ${i + 1}`, short: `${i + 1}`, value }));
    renderApp(<Columns title="Tickets per day" unit="tickets" columns={columns} />);
    const chart = screen.getByRole("group", { name: /Tickets per day/ });
    fireEvent.keyDown(chart, { key: "ArrowLeft" });
    expect(screen.getByRole("status")).toHaveTextContent("7 ticketsDay 3");
    fireEvent.keyDown(chart, { key: "ArrowLeft" });
    expect(screen.getByRole("status")).toHaveTextContent("0 ticketsDay 2");
    fireEvent.keyDown(chart, { key: "Escape" });
    expect(screen.getByRole("status")).toBeEmptyDOMElement();
    await userEvent.click(screen.getByText("Show as a table"));
    expect(screen.getByRole("row", { name: "Day 3 7" })).toBeVisible();
  });
});

it("shows the statistics of an event for a period", async () => {
  const stats: EventStats = {
    bookings: 12, cancelled_bookings: 2, tickets: 30, checked_in: 15, capacity: 120,
    types: [{ id: "k1", name: { fr: "Entrée" }, quantity: 60, tickets: 30, checked_in: 15 }],
    daily: [{ day: "2027-03-01", tickets: 30 }], arrivals: [{ hour: "2027-03-10T09:00", arrivals: 15 }],
  };
  const fetch = mockApi({ "GET /events/e1/statistics": { body: { data: stats } } });
  renderEvent(<EventStatistics />, { status: "published" });
  expect(await screen.findByText("25% of 120 places")).toBeVisible();
  expect(screen.getByText("50% of the tickets")).toBeVisible();
  expect(screen.getByText("30 of 60 booked, 15 arrived")).toBeVisible();
  await userEvent.selectOptions(screen.getByLabelText("Period"), "Last 7 days");
  expect(fetch.mock.calls.at(-1)![0]).toContain("days=7");
});
