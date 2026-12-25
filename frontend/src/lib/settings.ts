import "server-only";
import { cache } from "react";
import { serverGet } from "./server-api";
import type { Settings } from "./types";

/** The public settings of the platform. */
export const getSettings = cache(async (): Promise<Settings> => (await serverGet<{ data: Settings }>("/settings"))!.data);
