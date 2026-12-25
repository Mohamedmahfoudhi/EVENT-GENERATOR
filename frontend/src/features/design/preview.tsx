"use client";

import { useQuery } from "@tanstack/react-query";
import { NextIntlClientProvider } from "next-intl";
import { useLayoutEffect, useRef, useState } from "react";
import { EventSite } from "@/features/site/event-site";
import { siteFonts } from "@/features/site/fonts";
import type { Locale } from "@/i18n/config";
import { cn } from "@/lib/cn";
import type { SiteData } from "@/lib/types";

/**
 * Draws a page at the width of a real screen, then shrinks it to the space available. Nothing inside
 * can be clicked or focused.
 */
export function SitePreview({ data, locale, width, className }: { data: SiteData; locale: Locale; width: number; className?: string }) {
  const box = useRef<HTMLDivElement>(null);
  const [zoom, setZoom] = useState(0);
  const messages = useQuery({
    queryKey: ["site-messages", locale],
    queryFn: async () => (await import(`../../../messages/${locale}.json`)).default,
    staleTime: Infinity,
  });
  useLayoutEffect(() => {
    const element = box.current!;
    const observer = new ResizeObserver(() => setZoom(Math.min(1, element.clientWidth / width)));
    observer.observe(element);
    return () => observer.disconnect();
  }, [width]);
  return (
    <div ref={box} className={cn("overflow-x-hidden bg-white", className)}>
      {zoom > 0 && messages.data && (
        <div inert style={{ width, zoom }} className={cn(siteFonts, "mx-auto text-start")}>
          <NextIntlClientProvider locale={locale} messages={messages.data} timeZone="Africa/Tunis">
            <EventSite data={data} />
          </NextIntlClientProvider>
        </div>
      )}
    </div>
  );
}
