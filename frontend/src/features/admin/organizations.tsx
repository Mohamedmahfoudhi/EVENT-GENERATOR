"use client";

import Link from "next/link";
import { useLocale, useTranslations } from "next-intl";
import { Alert } from "@/components/ui/alert";
import { Empty } from "@/components/ui/empty";
import { Pagination } from "@/components/ui/pagination";
import { PageHeader } from "@/components/ui/section";
import { Skeleton } from "@/components/ui/skeleton";
import { useFormat } from "@/i18n/use-format";
import { useErrorMessage } from "@/lib/form";
import { pick } from "@/lib/text";
import type { OrganizationLine } from "@/lib/types";
import { useAdminList } from "./api";
import { Search } from "./search";

export function OrganizationList() {
  const t = useTranslations();
  const locale = useLocale();
  const format = useFormat();
  const message = useErrorMessage();
  const { list, search, setPage } = useAdminList<OrganizationLine>("organizations");
  return (
    <>
      <PageHeader title={t("admin.organizations.title")} />
      <Search label={t("admin.organizations.search")} {...search} />
      {list.error ? (
        <Alert tone="danger">{message(list.error)}</Alert>
      ) : !list.data ? (
        <Skeleton className="h-64" />
      ) : list.data.data.length === 0 ? (
        <Empty title={t("admin.nothing")} />
      ) : (
        <>
          <ul className="border-t border-line">
            {list.data.data.map((o) => (
              <li key={o.id} className="relative flex flex-wrap items-baseline gap-x-6 gap-y-1 border-b border-line px-1 py-3 hover:bg-wall">
                <div className="min-w-0 flex-1 basis-60">
                  <Link href={`/admin/organizations/${o.id}`} className="font-medium break-words after:absolute after:inset-0">
                    {o.name}
                  </Link>
                  <span className="block text-sm text-muted">{t(`organization_types.${o.type}`)}</span>
                </div>
                {o.status === "suspended" && <span className="text-sm font-medium text-danger">{t("admin.organizations.suspended")}</span>}
                <span className="text-sm sm:w-32">{pick(o.plan_name, locale)}</span>
                <span className="text-sm text-muted sm:w-56 sm:text-end">
                  {t("admin.organizations.line", { members: format.number(o.members), events: format.number(o.events) })}
                </span>
              </li>
            ))}
          </ul>
          <Pagination meta={list.data.meta} onPage={setPage} />
        </>
      )}
    </>
  );
}
