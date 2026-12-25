"use client";

import { useQuery } from "@tanstack/react-query";
import { requestData } from "@/lib/api";
import type { Template } from "@/lib/types";

/** Templates offered to organizations, or all of them for Super Admins. */
export function useTemplates(all = false) {
  return useQuery({
    queryKey: ["templates", all],
    queryFn: ({ signal }) => requestData<Template[]>(all ? "/admin/templates" : "/templates", { signal }),
  });
}
