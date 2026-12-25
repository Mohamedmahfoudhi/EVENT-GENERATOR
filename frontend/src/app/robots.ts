import type { MetadataRoute } from "next";
import { connection } from "next/server";

export default async function robots(): Promise<MetadataRoute.Robots> {
  await connection(); // the address of the site is only known at run time
  return {
    rules: { userAgent: "*", allow: ["/", "/api/v1/files/"], disallow: ["/api/", "/admin", "/organizations/", "/account", "/preview/", "/booking/"] },
    sitemap: `${process.env.APP_URL}/sitemap.xml`,
  };
}
