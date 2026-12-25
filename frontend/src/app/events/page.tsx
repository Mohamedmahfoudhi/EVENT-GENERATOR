import type { Metadata } from "next";
import Link from "next/link";
import { getLocale, getTranslations } from "next-intl/server";
import { Logo } from "@/components/brand/logo";
import { LanguageSelect } from "@/components/layout/language-select";
import { Button } from "@/components/ui/button";
import { Empty } from "@/components/ui/empty";
import { control } from "@/components/ui/field";
import { PublicEventCard } from "@/features/events/public-event-card";
import { cn } from "@/lib/cn";
import { serverGet } from "@/lib/server-api";
import { categories, type Page, type PublicSummary } from "@/lib/types";

export async function generateMetadata(): Promise<Metadata> {
  const t = await getTranslations("browse");
  return { title: t("title"), description: t("body"), alternates: { canonical: "/events" } };
}

/** Everything here works without JavaScript: the filters are a plain form. */
export default async function EventsPage({ searchParams }: PageProps<"/events">) {
  const [params, t, locale] = await Promise.all([searchParams, getTranslations(), getLocale()]);
  const one = (key: string) => (typeof params[key] === "string" ? params[key] : "");
  const [q, category, page] = [one("q"), one("category"), Math.max(1, Math.floor(Number(one("page"))) || 1)];
  const query = (p: number) => new URLSearchParams({ q, category, page: String(p), per_page: "24" }).toString();
  const events = await serverGet<Page<PublicSummary>>(`/public/events?${query(page)}`);
  const total = events?.meta.total ?? 0;
  return (
    <div className="min-h-dvh">
      <header className="bg-wall">
        <div className="mx-auto flex max-w-6xl items-center justify-between px-4 py-5 sm:px-8">
          <Logo />
          <LanguageSelect />
        </div>
      </header>
      <main className="mx-auto max-w-6xl px-4 py-10 sm:px-8">
        <h1 className="text-4xl">{t("browse.title")}</h1>
        <p className="mt-2 text-muted">{t("browse.body")}</p>
        <form className="mt-8 flex flex-wrap gap-3" role="search">
          <input
            type="search"
            name="q"
            defaultValue={q}
            aria-label={t("browse.search")}
            placeholder={t("browse.search")}
            className={cn(control, "h-11 min-w-56 flex-1")}
          />
          <select name="category" defaultValue={category} aria-label={t("event.category")} className={cn(control, "h-11 w-auto")}>
            <option value="">{t("browse.all_categories")}</option>
            {categories.map((c) => (
              <option key={c} value={c}>
                {t(`categories.${c}`)}
              </option>
            ))}
          </select>
          <Button type="submit">{t("browse.submit")}</Button>
        </form>
        {events?.data.length ? (
          <ul className="mt-10 grid gap-x-8 gap-y-12 sm:grid-cols-2 lg:grid-cols-3">
            {events.data.map((event) => (
              <PublicEventCard key={event.slug} event={event} locale={locale} />
            ))}
          </ul>
        ) : (
          <div className="mt-10">
            <Empty title={q || category ? t("browse.no_match") : t("browse.empty")} />
          </div>
        )}
        <nav aria-label={t("common.pagination")} className="mt-10 flex gap-3">
          {page > 1 && (
            <Button asChild variant="secondary" size="sm">
              <Link href={`/events?${query(page - 1)}`}>{t("common.previous")}</Link>
            </Button>
          )}
          {page * 24 < total && (
            <Button asChild variant="secondary" size="sm">
              <Link href={`/events?${query(page + 1)}`}>{t("common.next")}</Link>
            </Button>
          )}
        </nav>
      </main>
    </div>
  );
}
