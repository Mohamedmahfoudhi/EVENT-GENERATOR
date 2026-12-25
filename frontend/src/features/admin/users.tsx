"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useTranslations } from "next-intl";
import { useState } from "react";
import { toast } from "sonner";
import { useSession } from "@/components/layout/session";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import { Empty } from "@/components/ui/empty";
import { Pagination } from "@/components/ui/pagination";
import { PageHeader } from "@/components/ui/section";
import { Skeleton } from "@/components/ui/skeleton";
import { useFormat } from "@/i18n/use-format";
import { request } from "@/lib/api";
import { useErrorMessage } from "@/lib/form";
import type { Account } from "@/lib/types";
import { useAdminList } from "./api";
import { Search } from "./search";

export function UserList() {
  const t = useTranslations("admin.users");
  const all = useTranslations("admin");
  const format = useFormat();
  const message = useErrorMessage();
  const { user } = useSession();
  const client = useQueryClient();
  const { list, search, setPage } = useAdminList<Account>("users");
  const [disabling, setDisabling] = useState<Account | null>(null);
  const change = useMutation({
    mutationFn: ({ id, status }: { id: string; status: Account["status"] }) => request(`/admin/users/${id}/status`, { method: "PATCH", body: { status } }),
    onSuccess: (_, { status }) => toast.success(status === "active" ? t("enabled") : t("disabled_done")),
    onError: (error) => toast.error(message(error)),
    onSettled: () => {
      setDisabling(null);
      return client.invalidateQueries({ queryKey: ["admin", "users"] });
    },
  });
  return (
    <>
      <PageHeader title={t("title")} />
      <Search label={t("search")} {...search} />
      {list.error ? (
        <Alert tone="danger">{message(list.error)}</Alert>
      ) : !list.data ? (
        <Skeleton className="h-64" />
      ) : list.data.data.length === 0 ? (
        <Empty title={all("nothing")} />
      ) : (
        <>
          <ul className="border-t border-line">
            {list.data.data.map((u) => (
              <li key={u.id} className="flex flex-wrap items-center gap-x-6 gap-y-1 border-b border-line px-1 py-3">
                <div className="min-w-0 flex-1 basis-60">
                  <span className="font-medium break-words">{u.full_name}</span>
                  {u.is_super_admin && <span className="ms-2 text-sm text-door">{t("super_admin")}</span>}
                  {u.status === "disabled" && <span className="ms-2 text-sm font-medium text-danger">{t("disabled")}</span>}
                  <span className="block text-sm break-all text-muted">
                    <bdi>{u.email}</bdi>
                  </span>
                </div>
                <span className="text-sm text-muted">
                  {u.last_login_at ? t("last_login", { date: format.dateTime(new Date(u.last_login_at), { dateStyle: "medium" }) }) : t("never")}
                </span>
                {u.id !== user.id && (
                  <Button
                    size="sm"
                    variant="ghost"
                    aria-label={`${u.status === "active" ? t("disable") : t("enable")}: ${u.full_name}`}
                    onClick={() => (u.status === "active" ? setDisabling(u) : change.mutate({ id: u.id, status: "active" }))}
                  >
                    {u.status === "active" ? t("disable") : t("enable")}
                  </Button>
                )}
              </li>
            ))}
          </ul>
          <Pagination meta={list.data.meta} onPage={setPage} />
        </>
      )}
      <ConfirmDialog
        open={!!disabling}
        onOpenChange={(open) => !open && setDisabling(null)}
        title={t("disable_title", { name: disabling?.full_name ?? "" })}
        description={t("disable_body")}
        action={t("disable")}
        pending={change.isPending}
        onConfirm={() => change.mutate({ id: disabling!.id, status: "disabled" })}
      />
    </>
  );
}
