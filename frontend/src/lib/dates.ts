/** Milliseconds between UTC and a time zone at a given instant. */
function offset(instant: number, timeZone: string) {
  const parts = new Intl.DateTimeFormat("en-US", {
    timeZone,
    hourCycle: "h23",
    year: "numeric",
    month: "numeric",
    day: "numeric",
    hour: "numeric",
    minute: "numeric",
    second: "numeric",
  }).formatToParts(instant);
  const get = (type: string) => Number(parts.find((p) => p.type === type)!.value);
  const wall = Date.UTC(get("year"), get("month") - 1, get("day"), get("hour"), get("minute"), get("second"));
  return wall - Math.floor(instant / 1000) * 1000;
}

/** Gives the value of a datetime-local input: the wall clock of the event, not of the browser. */
export function toLocal(iso: string, timeZone: string) {
  const instant = new Date(iso).getTime();
  return new Date(instant + offset(instant, timeZone)).toISOString().slice(0, 16);
}

/** Reads a datetime-local input as the wall clock of a time zone. */
export function fromLocal(local: string, timeZone: string) {
  const wall = new Date(`${local}Z`).getTime();
  // The offset depends on the instant we are looking for, so the first estimate is corrected once.
  const estimate = wall - offset(wall, timeZone);
  return new Date(wall - offset(estimate, timeZone)).toISOString();
}

export const sameDay = (a: string, b: string, timeZone: string) =>
  toLocal(a, timeZone).slice(0, 10) === toLocal(b, timeZone).slice(0, 10);
