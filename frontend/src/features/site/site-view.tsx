"use client";

import type { SiteData } from "@/lib/types";
import { EventSite } from "./event-site";

/** Keeps the other parameters of the address, such as the key of a private event, in language links. */
export function SiteView({ data, query, preview }: { data: SiteData; query: string; preview: boolean }) {
  const now = new URLSearchParams(query);
  return (
    <EventSite
      data={data}
      booking={preview ? undefined : { key: now.get("key") ?? "", invite: now.get("invite") ?? "" }}
      languageHref={(locale) => {
        const params = new URLSearchParams(query);
        params.set("lang", locale);
        return `?${params}`;
      }}
    />
  );
}
