import { NextResponse, type NextRequest } from "next/server";
import { REFRESH_COOKIE, clearAuthCookies } from "@/lib/auth-cookies";
import { gatewayApiUrl } from "@/lib/api";
import { successEnvelope } from "@/lib/api-response";

export async function POST(request: NextRequest) {
  const refreshToken = request.cookies.get(REFRESH_COOKIE)?.value;
  if (refreshToken) {
    await fetch(`${gatewayApiUrl()}/auth/logout`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ refreshToken }),
      cache: "no-store",
    }).catch(() => null);
  }
  const res = NextResponse.json(successEnvelope({ loggedOut: true }));
  clearAuthCookies(res);
  return res;
}
