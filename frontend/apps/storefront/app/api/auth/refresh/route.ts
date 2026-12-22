import { NextResponse, type NextRequest } from "next/server";
import { REFRESH_COOKIE, clearAuthCookies, setAuthCookies } from "@/lib/auth-cookies";
import { refreshGatewayTokens } from "@/lib/api";
import { errorEnvelope, successEnvelope } from "@/lib/api-response";

export async function POST(request: NextRequest) {
  const refreshToken = request.cookies.get(REFRESH_COOKIE)?.value;
  if (!refreshToken) {
    const res = NextResponse.json(errorEnvelope("unauthorized", "No refresh token"), { status: 401 });
    clearAuthCookies(res);
    return res;
  }
  const pair = await refreshGatewayTokens(refreshToken);
  if (!pair) {
    const res = NextResponse.json(errorEnvelope("unauthorized", "Session expired"), { status: 401 });
    clearAuthCookies(res);
    return res;
  }
  const res = NextResponse.json(successEnvelope({ refreshed: true }));
  setAuthCookies(res, pair.accessToken, pair.refreshToken, pair.expiresIn);
  return res;
}
