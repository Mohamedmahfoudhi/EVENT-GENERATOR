import "server-only";
import { headers } from "next/headers";

/**
 * Reads the API on the server on behalf of the visitor. Returns null when the item does not exist
 * or the visitor is not signed in.
 */
export async function serverGet<T>(path: string, extra: Record<string, string> = {}): Promise<T | null> {
  const incoming = await headers();
  const forwarded = Object.fromEntries(
    ["cookie", "x-forwarded-for"].flatMap((name) => {
      const value = incoming.get(name);
      return value ? [[name, value]] : [];
    }),
  );
  const response = await fetch(new URL(`/api/v1${path}`, process.env.API_INTERNAL_URL), {
    headers: { ...forwarded, ...extra },
    cache: "no-store",
  });
  if (response.status === 401 || response.status === 404) return null;
  if (!response.ok) throw new Error(`The API answered ${response.status} to ${path.split("?")[0]}`);
  return response.json();
}
