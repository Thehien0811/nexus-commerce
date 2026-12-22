import type { AuthResponse } from "@nexus/api-client";

export interface TokenPair {
  accessToken: string;
  refreshToken: string;
  expiresIn: number;
}

export function gatewayApiUrl(): string {
  const gateway = (process.env.API_GATEWAY_URL ?? "http://localhost:8080").replace(/\/+$/, "");
  return `${gateway}/api/v1`;
}

export async function refreshGatewayTokens(refreshToken: string): Promise<TokenPair | null> {
  if (!refreshToken) return null;
  try {
    const response = await fetch(`${gatewayApiUrl()}/auth/refresh`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ refreshToken }),
      cache: "no-store",
    });
    if (!response.ok) return null;
    const payload = (await response.json()) as { data?: AuthResponse } & Partial<AuthResponse>;
    const data = payload.data ?? payload;
    if (!data.accessToken || !data.refreshToken || !data.expiresIn) return null;
    return { accessToken: data.accessToken, refreshToken: data.refreshToken, expiresIn: data.expiresIn };
  } catch {
    return null;
  }
}

export function isTokenExpired(token: string, skewSeconds = 30): boolean {
  try {
    const encoded = token.split(".")[1];
    if (!encoded) return true;
    const base64 = encoded.replace(/-/g, "+").replace(/_/g, "/").padEnd(Math.ceil(encoded.length / 4) * 4, "=");
    const bytes = Uint8Array.from(atob(base64), (char) => char.charCodeAt(0));
    const payload = JSON.parse(new TextDecoder().decode(bytes)) as { exp?: number };
    if (typeof payload.exp !== "number") return true;
    return payload.exp * 1000 <= Date.now() + skewSeconds * 1000;
  } catch {
    return true;
  }
}
