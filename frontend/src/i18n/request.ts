import { cookies, headers } from "next/headers";
import { getRequestConfig } from "next-intl/server";
import { isLocale, localeCookie, matchLocale } from "./config";

export default getRequestConfig(async ({ locale: requestLocale }) => {
  const incoming = await headers();
  // In order: an explicit locale, the ?lang= of the address (see proxy.ts), the choice of the visitor, the browser.
  const wanted = [await requestLocale, incoming.get("x-lang"), (await cookies()).get(localeCookie)?.value];
  const locale = wanted.find(isLocale) ?? matchLocale(incoming.get("accept-language"));
  return {
    locale,
    timeZone: "Africa/Tunis",
    messages: (await import(`../../messages/${locale}.json`)).default,
  };
});
