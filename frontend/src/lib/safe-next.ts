/** Accepts only paths inside this site, so that ?next= cannot redirect to another website. */
export function safeNext(next: string | null | undefined, fallback = "/dashboard"): string {
  if (!next?.startsWith("/")) return fallback;
  const base = "http://internal";
  try {
    const url = new URL(next, base);
    return url.origin === base ? url.pathname + url.search : fallback;
  } catch {
    return fallback;
  }
}
