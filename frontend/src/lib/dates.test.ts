import { describe, expect, it } from "vitest";
import { fromLocal, sameDay, toLocal } from "./dates";

describe("wall clock of the event", () => {
  it.each([
    ["2027-03-10T09:00", "Africa/Tunis", "2027-03-10T08:00:00.000Z"],
    ["2027-07-10T09:00", "Europe/Paris", "2027-07-10T07:00:00.000Z"],
    ["2027-03-28T03:30", "Europe/Paris", "2027-03-28T01:30:00.000Z"], // just after the clocks change
    ["2027-01-01T00:15", "Asia/Tokyo", "2026-12-31T15:15:00.000Z"],
  ])("%s in %s", (local, zone, iso) => {
    expect(fromLocal(local, zone)).toBe(iso);
    expect(toLocal(iso, zone)).toBe(local);
  });

  it("compares days in the time zone of the event", () => {
    expect(sameDay("2027-01-01T22:00:00Z", "2027-01-01T23:30:00Z", "Africa/Tunis")).toBe(false);
    expect(sameDay("2027-01-01T22:00:00Z", "2027-01-01T23:30:00Z", "UTC")).toBe(true);
  });
});
