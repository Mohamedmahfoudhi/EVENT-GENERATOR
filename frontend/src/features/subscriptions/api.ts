"use client";

import { useQuery } from "@tanstack/react-query";
import { requestData } from "@/lib/api";
import type { Subscription } from "@/lib/types";

export const subscriptionKey = (orgId: string) => ["subscription", orgId];

export function useSubscription(orgId: string, enabled = true) {
  return useQuery({
    queryKey: subscriptionKey(orgId),
    queryFn: ({ signal }) => requestData<Subscription>(`/organizations/${orgId}/subscription`, { signal }),
    staleTime: 0, // publishing an event or inviting someone changes it
    enabled,
  });
}
