import type { Metadata } from "next";
import { Readex_Pro, Reem_Kufi } from "next/font/google";
import { NextIntlClientProvider } from "next-intl";
import { getLocale, getTranslations } from "next-intl/server";
import { Providers } from "@/components/layout/providers";
import { direction } from "@/i18n/config";
import "./globals.css";

// Both families draw Latin and Arabic, so the three languages share one voice.
const readex = Readex_Pro({ subsets: ["latin", "latin-ext", "arabic"], variable: "--font-readex" });
const reem = Reem_Kufi({ subsets: ["latin", "latin-ext", "arabic"], variable: "--font-reem" });

export async function generateMetadata(): Promise<Metadata> {
  const t = await getTranslations("meta");
  return {
    metadataBase: new URL(process.env.APP_URL ?? "http://localhost:3000"),
    title: { default: t("title"), template: `%s | ${t("title")}` }, description: t("description"),
  };
}

export default async function RootLayout({ children }: LayoutProps<"/">) {
  const locale = await getLocale();
  const dir = direction(locale);
  return (
    <html lang={locale} dir={dir} className={`${readex.variable} ${reem.variable}`}>
      <body>
        <NextIntlClientProvider>
          <Providers dir={dir}>{children}</Providers>
        </NextIntlClientProvider>
      </body>
    </html>
  );
}
