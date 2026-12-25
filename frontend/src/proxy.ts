import { NextResponse, type NextRequest } from "next/server";
import { isLocale } from "@/i18n/config";

export function proxy(request: NextRequest) {
  const { pathname, search, searchParams } = request.nextUrl;
  // The browser only sees one origin: /api is forwarded to the Go API.
  // The address is read at runtime, so one image works in every environment.
  if (pathname.startsWith("/api/")) {
    return NextResponse.rewrite(new URL(pathname + search, process.env.API_INTERNAL_URL));
  }
  const headers = new Headers(request.headers);
  // Event and booking pages can be linked in a given language with ?lang=ar.
  headers.delete("x-lang");
  const lang = searchParams.get("lang");
  if (isLocale(lang) && /^\/(e|preview|booking)\//.test(pathname)) headers.set("x-lang", lang);
  // Next.js finds the nonce in the policy of the request, and adds it to its own scripts.
  const policy = contentPolicy(btoa(crypto.randomUUID()));
  headers.set("Content-Security-Policy", policy);
  const response = NextResponse.next({ request: { headers } });
  response.headers.set("Content-Security-Policy", policy);
  return response;
}

/**
 * Only scripts of this page run. Styles may be inline, because the colors of an event are written in
 * style attributes, and their values are checked by the API. Images include QR codes (data:) and
 * previews of uploads (blob:).
 */
function contentPolicy(nonce: string) {
  const development = process.env.NODE_ENV === "development";
  return [
    "default-src 'self'",
    `script-src 'self' 'nonce-${nonce}' 'strict-dynamic'${development ? " 'unsafe-eval'" : ""}`,
    "style-src 'self' 'unsafe-inline'",
    "img-src 'self' data: blob:",
    "media-src 'self' blob:",
    "object-src 'none'",
    "base-uri 'none'",
    "form-action 'self'",
    "frame-ancestors 'none'",
  ].join("; ");
}

// Everything except static files.
export const config = { matcher: ["/((?!_next/static|_next/image|favicon.ico).*)"] };
