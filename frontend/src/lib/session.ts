import "server-only";
import { cache } from "react";
import { headers } from "next/headers";
import type { Me } from "./types";

/** Reads the signed-in user on the server. Returns null without a valid session. */
export const getSession = cache(async (): Promise<Me | null> => {
  const incoming = await headers();
  const cookie = incoming.get("cookie");
  if (!cookie) return null;
  const forwardedFor = incoming.get("x-forwarded-for");
  const response = await fetch(new URL("/api/v1/auth/me", process.env.API_INTERNAL_URL), {
    headers: { cookie, ...(forwardedFor && { "x-forwarded-for": forwardedFor }) },
    cache: "no-store",
  });
  if (response.status === 401) return null;
  if (!response.ok) throw new Error(`The API answered ${response.status} to /auth/me`);
  return (await response.json()).data;
});
