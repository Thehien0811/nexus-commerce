import "server-only";

import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { createNexusClient, type AuthResponse, type NexusClient, type User } from "@nexus/api-client";
import { ACCESS_COOKIE, CART_COOKIE, REFRESH_COOKIE } from "./auth-cookies";

export function gatewayUrl(): string {
  return (process.env.API_GATEWAY_URL ?? "http://localhost:8080").replace(/\/+$/, "");
}

export function gatewayApiUrl(): string {
  return `${gatewayUrl()}/api/v1`;
}

interface TokenPair {
  accessToken: string;
  refreshToken: string;
  expiresIn: number;
}

/** Calls the gateway refresh endpoint. Returns null when the refresh token is invalid. */
export async function refreshGatewayTokens(refreshToken: string): Promise<TokenPair | null> {
  if (!refreshToken) return null;
  try {
    const res = await fetch(`${gatewayApiUrl()}/auth/refresh`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ refreshToken }),
      cache: "no-store",
    });
    if (!res.ok) return null;
    const data = (await res.json()) as AuthResponse;
    if (!data.accessToken || !data.refreshToken) return null;
    return { accessToken: data.accessToken, refreshToken: data.refreshToken, expiresIn: data.expiresIn };
  } catch {
    return null;
  }
}

export function isTokenExpired(token: string, skewSeconds = 30): boolean {
  try {
    const payload = token.split(".")[1];
    if (!payload) return true;
    const decoded = JSON.parse(Buffer.from(payload, "base64url").toString("utf8")) as { exp?: number };
    if (!decoded.exp) return true;
    return decoded.exp * 1000 <= Date.now() + skewSeconds * 1000;
  } catch {
    return true;
  }
}

export interface ServerApiContext {
  api: NexusClient;
  accessToken?: string;
  cartId?: string;
  refreshed?: TokenPair;
}

/**
 * Builds a typed API client for Server Components. Tokens stay in httpOnly
 * cookies and are never sent to the browser. If the access token has expired
 * and a refresh token exists, it is transparently rotated for this request.
 */
export async function getServerApi(): Promise<ServerApiContext> {
  const cookieStore = await cookies();
  let accessToken = cookieStore.get(ACCESS_COOKIE)?.value;
  const refreshToken = cookieStore.get(REFRESH_COOKIE)?.value;
  const cartId = cookieStore.get(CART_COOKIE)?.value;
  let refreshed: TokenPair | undefined;

  if ((!accessToken || isTokenExpired(accessToken)) && refreshToken) {
    const pair = await refreshGatewayTokens(refreshToken);
    if (pair) {
      accessToken = pair.accessToken;
      refreshed = pair;
    } else if (accessToken && isTokenExpired(accessToken)) {
      accessToken = undefined;
    }
  }

  const api = createNexusClient({ baseUrl: gatewayApiUrl(), accessToken, cartId });
  return { api, accessToken, cartId, refreshed };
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
