import { NextResponse, type NextRequest } from "next/server";

/**
 * Forwards /api to the Go API so that the browser only sees one origin.
 * The address is read at runtime, so one image works in every environment.
 */
export function proxy(request: NextRequest) {
  const { pathname, search } = request.nextUrl;
  return NextResponse.rewrite(new URL(pathname + search, process.env.API_INTERNAL_URL));
}

export const config = { matcher: "/api/:path*" };
