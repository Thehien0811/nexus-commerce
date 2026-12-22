"use client";

import * as React from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import type { LoginRequest, RegisterRequest, User } from "@nexus/api-client";
import { getErrorMessage } from "@nexus/api-client";

interface SessionContextValue {
  user: User | null;
  setUser: (user: User | null) => void;
}

const SessionContext = React.createContext<SessionContextValue | null>(null);

async function postJson<T>(url: string, body?: unknown): Promise<T> {
  const res = await fetch(url, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: body === undefined ? undefined : JSON.stringify(body),
    credentials: "same-origin",
  });
  const data = await res.json().catch(() => null);
  if (!res.ok) {
    throw new Error(getErrorMessage(data, "Request failed"));
  }
  if (data && typeof data === "object" && "success" in data && data.success === true && "data" in data) {
    return data.data as T;
  }
  return data as T;
}

export function SessionProvider({
  initialUser,
  children,
}: {
  initialUser: User | null;
  children: React.ReactNode;
}) {
  const [user, setUser] = React.useState<User | null>(initialUser);
  React.useEffect(() => {
    setUser(initialUser);
  }, [initialUser]);
  const value = React.useMemo(() => ({ user, setUser }), [user]);
  return <SessionContext.Provider value={value}>{children}</SessionContext.Provider>;
}

export function useSession(): SessionContextValue {
  const ctx = React.useContext(SessionContext);
  if (!ctx) throw new Error("useSession must be used inside SessionProvider");
  return ctx;
}

export function useLogin() {
  const { setUser } = useSession();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (values: LoginRequest) => {
      const data = await postJson<{ user: User }>("/api/auth/login", values);
      return data.user;
    },
    onSuccess: (user) => {
      setUser(user);
      queryClient.clear();
    },
  });
}

export function useRegister() {
  const { setUser } = useSession();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (values: RegisterRequest) => {
      const data = await postJson<{ user: User }>("/api/auth/register", values);
      return data.user;
    },
    onSuccess: (user) => {
      setUser(user);
      queryClient.clear();
    },
  });
}

export function useLogout() {
  const { setUser } = useSession();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async () => {
      await postJson<{ success: boolean }>("/api/auth/logout");
    },
    onSuccess: () => {
      setUser(null);
      queryClient.clear();
    },
  });
}
