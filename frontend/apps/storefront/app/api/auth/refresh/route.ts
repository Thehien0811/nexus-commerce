import { NextResponse, type NextRequest } from "next/server";
import { REFRESH_COOKIE, clearAuthCookies, setAuthCookies } from "@/lib/auth-cookies";
import { refreshGatewayTokens } from "@/lib/api";

export async function POST(request: NextRequest) {
  const refreshToken = request.cookies.get(REFRESH_COOKIE)?.value;
  if (!refreshToken) {
    const res = NextResponse.json({ error: "unauthorized", message: "No refresh token" }, { status: 401 });
    clearAuthCookies(res);
    return res;
  }
  const pair = await refreshGatewayTokens(refreshToken);
  if (!pair) {
    const res = NextResponse.json({ error: "unauthorized", message: "Session expired" }, { status: 401 });
    clearAuthCookies(res);
    return res;
  }
  const res = NextResponse.json({ success: true });
  setAuthCookies(res, pair.accessToken, pair.refreshToken, pair.expiresIn);
  return res;
}
