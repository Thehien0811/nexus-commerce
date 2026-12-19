import "server-only";

import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { createNexusClient, type NexusClient, type User } from "@nexus/api-client";
import { ACCESS_COOKIE, CART_COOKIE } from "./auth-cookies";
import { gatewayApiUrl } from "./auth-token";
export { gatewayApiUrl, isTokenExpired, refreshGatewayTokens } from "./auth-token";

export interface ServerApiContext {
  api: NexusClient;
  accessToken?: string;
  cartId?: string;
}

/**
 * Builds a typed API client for Server Components. Middleware refreshes expired
 * access tokens first and writes the rotated token pair to httpOnly cookies.
 */
export async function getServerApi(): Promise<ServerApiContext> {
  const cookieStore = await cookies();
  const accessToken = cookieStore.get(ACCESS_COOKIE)?.value;
  const cartId = cookieStore.get(CART_COOKIE)?.value;
  const api = createNexusClient({ baseUrl: gatewayApiUrl(), accessToken, cartId });
  return { api, accessToken, cartId };
}

/** Returns the current user or null. */
export async function getSession(): Promise<User | null> {
  try {
    const { api, accessToken } = await getServerApi();
    if (!accessToken) return null;
    const { data } = await api.GET("/auth/me");
    return data ?? null;
  } catch {
    return null;
  }
}

/** Ensures the visitor is authenticated, otherwise redirects to login. */
export async function requireUser(nextPath?: string): Promise<User> {
  const user = await getSession();
  if (!user) {
    const next = nextPath ? `?next=${encodeURIComponent(nextPath)}` : "";
    redirect(`/login${next}`);
  }
  return user;
}

/** Ensures the visitor is an admin, otherwise redirects. */
export async function requireAdmin(): Promise<User> {
  const user = await requireUser("/admin");
  if (user.role !== "admin") {
    redirect("/");
  }
  return user;
}
