import { redirect } from "next/navigation";
import { AppShell } from "@/components/layout/app-shell";
import { SessionProvider } from "@/components/layout/session";
import { getLocale } from "next-intl/server";
import { getSession } from "@/lib/session";
import { getSettings } from "@/lib/settings";
import { pick } from "@/lib/text";

export default async function AppLayout({ children }: LayoutProps<"/">) {
  const [me, settings, locale] = await Promise.all([getSession(), getSettings(), getLocale()]);
  if (!me) redirect("/login");
  return (
    <SessionProvider me={me}>
      <AppShell announcement={pick(settings.announcement, locale)}>{children}</AppShell>
    </SessionProvider>
  );
}
