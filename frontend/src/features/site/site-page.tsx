import { NextIntlClientProvider } from "next-intl";
import { getMessages } from "next-intl/server";
import type { Locale } from "@/i18n/config";
import type { SiteData } from "@/lib/types";
import { SiteView } from "./site-view";
import { siteFonts } from "./fonts";

type Props = { data: SiteData; locale: Locale; query?: string; preview?: boolean };

/** Server entry of an event page: it speaks the language of the event, not always that of the interface. */
export async function SitePage({ data, locale, query = "", preview = false }: Props) {
  return (
    <NextIntlClientProvider locale={locale} messages={await getMessages({ locale })}>
      <div className={`${siteFonts} flex min-h-dvh flex-col *:flex-1`}>
        <SiteView data={data} query={query} preview={preview} />
      </div>
    </NextIntlClientProvider>
  );
}
