"use client";

import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { request, requestData } from "@/lib/api";
import type { Account, OrganizationLine, Page, Plan } from "@/lib/types";
import { useDebounced } from "@/lib/use-debounced";

/** A searched, paginated list of the administration. */
export function useAdminList<T extends Account | OrganizationLine>(name: "users" | "organizations") {
  const [filter, setFilter] = useState({ page: 1, q: "" });
  const q = useDebounced(filter.q);
  const list = useQuery({
    queryKey: ["admin", name, filter.page, q],
    queryFn: ({ signal }) => request<Page<T>>(`/admin/${name}?${new URLSearchParams({ page: `${filter.page}`, per_page: "25", q })}`, { signal }),
    placeholderData: keepPreviousData,
  });
  return {
    list,
    search: { value: filter.q, onChange: (value: string) => setFilter({ page: 1, q: value }) },
    setPage: (page: number) => setFilter({ ...filter, page }),
  };
}

export const usePlans = () =>
  useQuery({ queryKey: ["admin", "plans"], queryFn: ({ signal }) => requestData<Plan[]>("/admin/plans", { signal }) });
