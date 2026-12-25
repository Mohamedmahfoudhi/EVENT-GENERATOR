"use client";

import { useRouter } from "next/navigation";
import { useFormatter, useTranslations } from "next-intl";
import { useState } from "react";
import { toast } from "sonner";
import { can, useSession } from "@/components/layout/session";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import { control } from "@/components/ui/field";
import { PageHeader } from "@/components/ui/section";
import { Skeleton } from "@/components/ui/skeleton";
import { useMembership } from "@/features/organizations/api";
import { request } from "@/lib/api";
import { cn } from "@/lib/cn";
import { useErrorMessage } from "@/lib/form";
import { roles, type Member, type Role } from "@/lib/types";
import { pageSize, useInvitations, useMembers, useTeamMutation } from "./api";
import { InviteDialog } from "./invite-dialog";

export function Team() {
  const t = useTranslations("members");
  const membership = useMembership();
  const orgId = membership.organization_id;
  const manage = can(membership, "members.manage");
  const [inviting, setInviting] = useState(false);
  return (
    <>
      <PageHeader
        title={t("title")}
        description={t("body", { organization: membership.name })}
        action={manage && <Button onClick={() => setInviting(true)}>{t("invite")}</Button>}
      />
      <MemberTable orgId={orgId} manage={manage} organization={membership.name} />
      {manage && <PendingInvitations orgId={orgId} />}
      {manage && <InviteDialog orgId={orgId} open={inviting} onOpenChange={setInviting} />}
    </>
  );
}

function MemberTable({ orgId, manage, organization }: { orgId: string; manage: boolean; organization: string }) {
  const t = useTranslations("members");
  const roleName = useTranslations("roles");
  const format = useFormatter();
  const message = useErrorMessage();
  const router = useRouter();
  const { user } = useSession();
  const [page, setPage] = useState(1);
  const [leaving, setLeaving] = useState<Member | null>(null);
  const members = useMembers(orgId, page);

  const changeRole = useTeamMutation(orgId, ({ member, role }: { member: Member; role: Role }) =>
    request(`/organizations/${orgId}/members/${member.id}`, { method: "PATCH", body: { role } }),
  );
  const remove = useTeamMutation(orgId, (member: Member) =>
    request(member.user_id === user.id ? `/organizations/${orgId}/membership` : `/organizations/${orgId}/members/${member.id}`, {
      method: "DELETE",
    }),
  );
  const onError = (error: unknown) => {
    toast.error(message(error));
  };

  if (members.isError) return <Alert tone="danger">{message(members.error)}</Alert>;
  if (!members.data) return <Skeleton className="h-64" />;
  const { data, meta } = members.data;
  const pages = Math.max(1, Math.ceil(meta.total / pageSize));
  const isSelf = leaving?.user_id === user.id;

  return (
    <>
      {/* On a phone each row becomes a small block. The roles keep it a table for screen readers. */}
      <div className="relative">
        <table role="table" className="w-full text-start max-sm:block">
          <thead className="border-b-2 border-ink text-sm max-sm:sr-only">
            <tr>
              <th className="py-2 pe-4 text-start font-medium">{t("person")}</th>
              <th className="w-56 py-2 pe-4 text-start font-medium">{t("role")}</th>
              <th className="w-36 py-2 pe-4 text-start font-medium">{t("joined")}</th>
              <th className="w-32 py-2">
                <span className="sr-only">{t("actions")}</span>
              </th>
            </tr>
          </thead>
          <tbody role="rowgroup" className="max-sm:block max-sm:border-t max-sm:border-line">
            {data.map((member) => (
              <tr
                key={member.id}
                role="row"
                className="border-b border-line max-sm:grid max-sm:grid-cols-[1fr_auto] max-sm:items-center max-sm:gap-x-2"
              >
                <td role="cell" className="py-3 pe-4 max-sm:col-span-2 max-sm:pb-0">
                  <span className="font-medium">{member.full_name}</span>
                  {member.user_id === user.id && <span className="ms-2 text-sm text-muted">({t("you")})</span>}
                  <span className="block text-sm break-all text-muted">{member.email}</span>
                </td>
                <td role="cell" className="py-3 pe-4 max-sm:pe-0">
                  {manage ? (
                    <select
                      aria-label={t("change_role", { name: member.full_name })}
                      value={member.role}
                      disabled={changeRole.isPending}
                      className={cn(control, "h-9 text-sm")}
                      onChange={(e) => {
                        const role = e.target.value as Role;
                        changeRole.mutate(
                          { member, role },
                          {
                            onError,
                            onSuccess: () => {
                              toast.success(t("role_changed", { name: member.full_name, role: roleName(role) }));
                              if (member.user_id === user.id) router.refresh();
                            },
                          },
                        );
                      }}
                    >
                      {roles.map((role) => (
                        <option key={role} value={role}>
                          {roleName(role)}
                        </option>
                      ))}
                    </select>
                  ) : (
                    roleName(member.role)
                  )}
                </td>
                <td role="cell" className="py-3 pe-4 text-sm text-muted max-sm:hidden">{format.dateTime(new Date(member.joined_at), { dateStyle: "medium" })}</td>
                <td role="cell" className="py-3 text-end">
                  {(manage || member.user_id === user.id) && (
                    <Button variant="ghost" size="sm" onClick={() => setLeaving(member)}>
                      {member.user_id === user.id ? t("leave") : t("remove")}
                    </Button>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      {pages > 1 && (
        <div className="mt-4 flex items-center gap-3 text-sm text-muted">
          <Button variant="secondary" size="sm" disabled={page === 1} onClick={() => setPage(page - 1)}>
            {t("previous")}
          </Button>
          {t("page", { page, pages })}
          <Button variant="secondary" size="sm" disabled={page >= pages} onClick={() => setPage(page + 1)}>
            {t("next")}
          </Button>
        </div>
      )}
      <ConfirmDialog
        open={!!leaving}
        onOpenChange={(open) => !open && setLeaving(null)}
        title={isSelf ? t("leave_title", { organization }) : t("remove_title", { name: leaving?.full_name ?? "" })}
        description={isSelf ? t("leave_body") : t("remove_body", { organization })}
        action={isSelf ? t("leave") : t("remove")}
        pending={remove.isPending}
        onConfirm={() =>
          leaving &&
          remove.mutate(leaving, {
            onError: (error) => {
              setLeaving(null);
              onError(error);
            },
            onSuccess: () => {
              setLeaving(null);
              if (!isSelf) {
                toast.success(t("removed", { name: leaving.full_name }));
                return;
              }
              router.replace("/dashboard");
              router.refresh();
            },
          })
        }
      />
    </>
  );
}

function PendingInvitations({ orgId }: { orgId: string }) {
  const t = useTranslations("members");
  const roleName = useTranslations("roles");
  const format = useFormatter();
  const message = useErrorMessage();
  const invitations = useInvitations(orgId, true);
  const act = useTeamMutation(orgId, ({ id, resend }: { id: string; resend: boolean }) =>
    request(`/organizations/${orgId}/invitations/${id}${resend ? "/resend" : ""}`, { method: resend ? "POST" : "DELETE" }),
  );
  if (invitations.isError) return <Alert tone="danger">{message(invitations.error)}</Alert>;
  if (!invitations.data?.length) return null;
  const run = (id: string, email: string, resend: boolean) =>
    act.mutate(
      { id, resend },
      {
        onSuccess: () => toast.success(resend ? t("sent", { email }) : t("revoked")),
        onError: (error) => toast.error(message(error)),
      },
    );
  return (
    <section className="mt-12">
      <h2 className="text-xl">{t("pending")}</h2>
      <ul className="mt-4 border-t border-line">
        {invitations.data.map((i) => (
          <li key={i.id} className="flex flex-wrap items-center gap-x-6 gap-y-2 border-b border-line py-3">
            <div className="min-w-0 flex-1 basis-60">
              <span className="block truncate font-medium">{i.email}</span>
              <span className="text-sm text-muted">{roleName(i.role)}</span>
            </div>
            <span className={cn("text-sm", i.expired ? "text-danger" : "text-muted")}>
              {i.expired ? t("expired") : t("expires", { date: format.dateTime(new Date(i.expires_at), { dateStyle: "medium" }) })}
            </span>
            <div className="flex gap-1">
              <Button variant="ghost" size="sm" disabled={act.isPending} onClick={() => run(i.id, i.email, true)}>
                {t("resend")}
              </Button>
              <Button variant="ghost" size="sm" disabled={act.isPending} onClick={() => run(i.id, i.email, false)}>
                {t("revoke")}
              </Button>
            </div>
          </li>
        ))}
      </ul>
    </section>
  );
}
