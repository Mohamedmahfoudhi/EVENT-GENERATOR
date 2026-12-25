"use client";

import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { request, requestData } from "@/lib/api";
import type { Booking, Page, TicketType } from "@/lib/types";

export function useTicketTypes(eventId: string) {
  return useQuery({
    queryKey: ["ticket-types", eventId],
    queryFn: ({ signal }) => requestData<TicketType[]>(`/events/${eventId}/ticket-types`, { signal }),
  });
}

export type BookingFilter = { page: number; q: string; status: string; ticket_type: string; attendance: string };

export function useBookings(eventId: string, filter: BookingFilter) {
  const params = new URLSearchParams({ ...filter, page: String(filter.page), per_page: "25" });
  return useQuery({
    queryKey: ["bookings", eventId, filter],
    queryFn: ({ signal }) => request<Page<Booking>>(`/events/${eventId}/bookings?${params}`, { signal }),
    placeholderData: keepPreviousData,
  });
}

/** Runs a change that affects the number of free places, and refreshes everything that shows it. */
export function useChangeBookings<T, R>(eventId: string, change: (input: T) => Promise<R>) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: change,
    onSuccess: () =>
      Promise.all(["ticket-types", "bookings", "event"].map((key) => client.invalidateQueries({ queryKey: [key, eventId] }))),
  });
}
