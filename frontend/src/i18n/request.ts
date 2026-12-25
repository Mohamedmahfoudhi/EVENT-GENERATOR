import { cookies, headers } from "next/headers";
import { getRequestConfig } from "next-intl/server";
import { isLocale, localeCookie, matchLocale } from "./config";

export default getRequestConfig(async () => {
  const chosen = (await cookies()).get(localeCookie)?.value;
  const locale = isLocale(chosen) ? chosen : matchLocale((await headers()).get("accept-language"));
  return {
    locale,
    timeZone: "Africa/Tunis",
    messages: (await import(`../../messages/${locale}.json`)).default,
  };
});
