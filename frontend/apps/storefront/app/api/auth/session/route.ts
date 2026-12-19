import { NextResponse, type NextRequest } from "next/server";
import type { User } from "@nexus/api-client";
import { ACCESS_COOKIE, REFRESH_COOKIE, clearAuthCookies, setAuthCookies } from "@/lib/auth-cookies";
import { gatewayApiUrl, refreshGatewayTokens } from "@/lib/api";

export async function GET(request: NextRequest) {
  const accessToken = request.cookies.get(ACCESS_COOKIE)?.value;
  const refreshToken = request.cookies.get(REFRESH_COOKIE)?.value;
  let rotated: { accessToken: string; refreshToken: string; expiresIn: number } | null = null;

  const loadUser = async (token?: string): Promise<NextResponse | null> => {
    if (!token) return null;
    const upstream = await fetch(`${gatewayApiUrl()}/auth/me`, {
      headers: { Authorization: `Bearer ${token}` },
      cache: "no-store",
    });
    if (!upstream.ok) return null;
    const user = (await upstream.json()) as User;
    return NextResponse.json(user);
  };

  let result = await loadUser(accessToken);
  if (!result && refreshToken) {
    rotated = await refreshGatewayTokens(refreshToken);
    if (rotated) {
      result = await loadUser(rotated.accessToken);
    }
  }
  if (!result) {
    const res = NextResponse.json({ error: "unauthorized", message: "Not authenticated" }, { status: 401 });
    clearAuthCookies(res);
    return res;
  }
  if (rotated) {
    setAuthCookies(result, rotated.accessToken, rotated.refreshToken, rotated.expiresIn);
  }
  return result;
}
