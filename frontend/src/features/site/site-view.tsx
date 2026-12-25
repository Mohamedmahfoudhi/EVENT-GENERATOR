"use client";

import type { SiteData } from "@/lib/types";
import { EventSite } from "./event-site";

/** Keeps the other parameters of the address, such as the key of a private event, in language links. */
export function SiteView({ data, query }: { data: SiteData; query: string }) {
  return (
    <EventSite
      data={data}
      languageHref={(locale) => {
        const params = new URLSearchParams(query);
        params.set("lang", locale);
        return `?${params}`;
      }}
    />
  );
}
