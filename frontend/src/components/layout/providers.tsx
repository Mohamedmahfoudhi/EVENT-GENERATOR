"use client";

import { MutationCache, QueryCache, QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { Direction } from "radix-ui";
import { useState, type ReactNode } from "react";
import { Toaster } from "sonner";
import { ApiError } from "@/lib/api";

function onError(error: unknown) {
  if (error instanceof ApiError && error.status === 401) {
    const here = window.location.pathname + window.location.search;
    // A full load on purpose: it drops every cached piece of data of the ended session.
    // eslint-disable-next-line @next/next/no-location-assign-relative-destination
    window.location.assign(`/login?next=${encodeURIComponent(here)}`);
  }
}

export function Providers({ dir, children }: { dir: "ltr" | "rtl"; children: ReactNode }) {
  const [client] = useState(
    () =>
      new QueryClient({
        queryCache: new QueryCache({ onError }),
        mutationCache: new MutationCache({ onError }),
        defaultOptions: {
          queries: {
            staleTime: 30_000,
            // Retrying a refusal cannot help. Only network and server failures are worth it.
            retry: (count, error) => count < 2 && !(error instanceof ApiError && error.status >= 400 && error.status < 500),
          },
        },
      }),
  );
  return (
    <Direction.Provider dir={dir}>
      <QueryClientProvider client={client}>
        {children}
        <Toaster dir={dir} position="bottom-center" toastOptions={{ className: "font-sans!" }} />
      </QueryClientProvider>
    </Direction.Provider>
  );
}
