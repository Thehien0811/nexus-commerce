"use client";

import * as React from "react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import type { User } from "@nexus/api-client";
import { SessionProvider } from "@/features/auth/hooks/use-auth";

export function Providers({ initialUser, children }: { initialUser: User | null; children: React.ReactNode }) {
  const [queryClient] = React.useState(
    () =>
      new QueryClient({
        defaultOptions: {
          queries: {
            staleTime: 30_000,
            retry: 1,
            refetchOnWindowFocus: false,
          },
        },
      }),
  );

  return (
    <QueryClientProvider client={queryClient}>
      <SessionProvider initialUser={initialUser}>{children}</SessionProvider>
    </QueryClientProvider>
  );
}
