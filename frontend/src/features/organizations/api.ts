"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useParams, useRouter } from "next/navigation";
import { useSession } from "@/components/layout/session";
import { requestData } from "@/lib/api";
import type { Organization } from "@/lib/types";

/** The membership for the organization in the URL. The layout has already checked that it exists. */
export function useMembership() {
  const { orgId } = useParams<{ orgId: string }>();
  return useSession().organizations.find((o) => o.organization_id === orgId)!;
}

const key = (id: string) => ["organization", id];

export function useOrganization(id: string) {
  return useQuery({
    queryKey: key(id),
    queryFn: ({ signal }) => requestData<Organization>(`/organizations/${id}`, { signal }),
  });
}

/** Changes the organization, then refreshes the name and logo shown in the navigation. */
export function useChangeOrganization<T>(id: string, change: (input: T) => Promise<Organization>) {
  const client = useQueryClient();
  const router = useRouter();
  return useMutation({
    mutationFn: change,
    onSuccess: (organization) => {
      client.setQueryData(key(id), organization);
      router.refresh();
    },
  });
}
