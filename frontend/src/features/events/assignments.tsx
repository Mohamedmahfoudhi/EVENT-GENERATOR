"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useTranslations } from "next-intl";
import { useState } from "react";
import { toast } from "sonner";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { request, requestData } from "@/lib/api";
import { useErrorMessage } from "@/lib/form";
import type { Assignee, Member, Page } from "@/lib/types";
import { useAssignees, useEvent } from "./api";

export function Assignments() {
  const message = useErrorMessage();
  const { event } = useEvent();
  const assignees = useAssignees(event.id);
  const members = useQuery({
    queryKey: ["members", event.organization_id, "all"],
    queryFn: ({ signal }) => allMembers(event.organization_id, signal),
  });
  const error = assignees.error ?? members.error;
  if (error) return <Alert tone="danger">{message(error)}</Alert>;
  if (!assignees.data || !members.data) return <Skeleton className="h-64 max-w-xl" />;
  return <AssignmentForm eventId={event.id} members={members.data} assigned={assignees.data.map((a) => a.member_id)} />;
}

async function allMembers(orgId: string, signal: AbortSignal) {
  const list: Member[] = [];
  for (let page = 1; ; page++) {
    const { data, meta } = await request<Page<Member>>(`/organizations/${orgId}/members?page=${page}&per_page=100`, { signal });
    list.push(...data);
    if (list.length >= meta.total || data.length === 0) return list;
  }
}

function AssignmentForm({ eventId, members, assigned }: { eventId: string; members: Member[]; assigned: string[] }) {
  const t = useTranslations();
  const message = useErrorMessage();
  const client = useQueryClient();
  const [chosen, setChosen] = useState(new Set(assigned));
  const save = useMutation({
    mutationFn: () =>
      requestData<Assignee[]>(`/events/${eventId}/assignments`, { method: "PUT", body: { member_ids: [...chosen] } }),
    onSuccess: (list) => {
      client.setQueryData(["assignees", eventId], list);
      toast.success(t("common.saved"));
    },
    onError: (error) => toast.error(message(error)),
  });
  // Admins already have access to every event.
  const others = members.filter((m) => m.role !== "organization_admin");
  return (
    <form
      className="max-w-xl"
      onSubmit={(e) => {
        e.preventDefault();
        save.mutate();
      }}
    >
      <h2 className="text-xl">{t("assignments.title")}</h2>
      <p className="mt-1 text-muted">{t("assignments.body")}</p>
      {others.length === 0 ? (
        <p className="mt-6 border-t border-line pt-4">{t("assignments.nobody")}</p>
      ) : (
        <>
          <ul className="my-6 border-t border-line">
            {others.map((m) => (
              <li key={m.id} className="border-b border-line">
                <label className="flex min-h-14 cursor-pointer items-center gap-4 px-1 py-2 hover:bg-wall">
                  <input
                    type="checkbox"
                    className="size-5 accent-door"
                    checked={chosen.has(m.id)}
                    onChange={(e) => {
                      const next = new Set(chosen);
                      if (e.target.checked) next.add(m.id);
                      else next.delete(m.id);
                      setChosen(next);
                    }}
                  />
                  <span className="min-w-0 flex-1">
                    <span className="block font-medium">{m.full_name}</span>
                    <span className="block truncate text-sm text-muted">{m.email}</span>
                  </span>
                  <span className="text-sm text-muted">{t(`roles.${m.role}`)}</span>
                </label>
              </li>
            ))}
          </ul>
          <Button type="submit" pending={save.isPending}>
            {t("common.save")}
          </Button>
        </>
      )}
    </form>
  );
}
