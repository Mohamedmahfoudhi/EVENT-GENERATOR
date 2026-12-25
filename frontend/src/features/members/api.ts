"use client";

import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { request, requestData } from "@/lib/api";
import type { Invitation, Member, Page } from "@/lib/types";

export const pageSize = 20;

export function useMembers(orgId: string, page: number) {
  return useQuery({
    queryKey: ["members", orgId, page],
    queryFn: ({ signal }) =>
      request<Page<Member>>(`/organizations/${orgId}/members?page=${page}&per_page=${pageSize}`, { signal }),
    placeholderData: keepPreviousData,
  });
}

export function useInvitations(orgId: string, enabled: boolean) {
  return useQuery({
    queryKey: ["invitations", orgId],
    queryFn: ({ signal }) => requestData<Invitation[]>(`/organizations/${orgId}/invitations`, { signal }),
    enabled,
  });
}

/** Runs a change to the team and reloads the lists, also after a failure caused by stale data. */
export function useTeamMutation<T, R = unknown>(orgId: string, change: (input: T) => Promise<R>) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: change,
    onSettled: () =>
      Promise.all([
        client.invalidateQueries({ queryKey: ["members", orgId] }),
        client.invalidateQueries({ queryKey: ["invitations", orgId] }),
      ]),
  });
}
