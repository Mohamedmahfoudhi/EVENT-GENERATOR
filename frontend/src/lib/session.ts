import "server-only";
import { cache } from "react";
import { cookies } from "next/headers";
import { serverGet } from "./server-api";
import type { Me } from "./types";

/** Reads the signed-in user on the server. Returns null without a valid session. */
export const getSession = cache(async (): Promise<Me | null> => {
  if ((await cookies()).size === 0) return null;
  return (await serverGet<{ data: Me }>("/auth/me"))?.data ?? null;
});
