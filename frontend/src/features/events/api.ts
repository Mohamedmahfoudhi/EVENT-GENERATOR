"use client";

import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createContext, useContext } from "react";
import { can } from "@/components/layout/session";
import { useMembership } from "@/features/organizations/api";
import { request, requestData } from "@/lib/api";
import type { Assignee, Event, Page, Permission, Program } from "@/lib/types";

export function useEvents(orgId: string, filter: { page: number; status: string; q: string }) {
  const params = new URLSearchParams({ page: String(filter.page), per_page: "20", status: filter.status, q: filter.q });
  return useQuery({
    queryKey: ["events", orgId, filter],
    queryFn: ({ signal }) => request<Page<Event>>(`/organizations/${orgId}/events?${params}`, { signal }),
    placeholderData: keepPreviousData,
  });
}

export function useEventQuery(id: string) {
  return useQuery({
    queryKey: ["event", id],
    queryFn: ({ signal }) => requestData<Event>(`/events/${id}`, { signal }),
  });
}

/** Runs a change that answers with the event, and shows the result everywhere. */
export function useChangeEvent<T>(event: Event, change: (input: T) => Promise<Event>) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: change,
    onSuccess: (updated) => {
      client.setQueryData(["event", event.id], updated);
      return client.invalidateQueries({ queryKey: ["events", event.organization_id] });
    },
  });
}

export function useProgram(id: string) {
  return useQuery({
    queryKey: ["program", id],
    queryFn: ({ signal }) => requestData<Program>(`/events/${id}/program`, { signal }),
  });
}

export function useAssignees(id: string) {
  return useQuery({
    queryKey: ["assignees", id],
    queryFn: ({ signal }) => requestData<Assignee[]>(`/events/${id}/assignments`, { signal }),
  });
}

export const EventContext = createContext<Event | null>(null);

/** The event of the URL. The layout has already loaded it. */
export function useEvent() {
  const event = useContext(EventContext);
  if (!event) throw new Error("useEvent must be used inside EventShell");
  const membership = useMembership();
  const over = event.status === "completed" || event.status === "cancelled";
  return {
    event,
    over,
    base: `/organizations/${event.organization_id}/events/${event.id}`,
    can: (permission: Permission) => can(membership, permission),
    /** The content of an event that is over cannot change any more. */
    editable: can(membership, "events.update") && !over,
  };
}
