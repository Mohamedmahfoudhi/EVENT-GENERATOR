import { NextResponse, type NextRequest } from "next/server";
import { isLocale } from "@/i18n/config";

export function proxy(request: NextRequest) {
  const { pathname, search, searchParams } = request.nextUrl;
  // The browser only sees one origin: /api is forwarded to the Go API.
  // The address is read at runtime, so one image works in every environment.
  if (pathname.startsWith("/api/")) {
    return NextResponse.rewrite(new URL(pathname + search, process.env.API_INTERNAL_URL));
  }
  // Event and booking pages can be linked in a given language with ?lang=ar.
  const headers = new Headers(request.headers);
  headers.delete("x-lang");
  const lang = searchParams.get("lang");
  if (isLocale(lang)) headers.set("x-lang", lang);
  return NextResponse.next({ request: { headers } });
}

export const config = { matcher: ["/api/:path*", "/e/:path*", "/preview/:path*", "/booking/:path*"] };
