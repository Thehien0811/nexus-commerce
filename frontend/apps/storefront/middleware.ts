import { NextResponse, type NextRequest } from "next/server";
import { ACCESS_COOKIE, REFRESH_COOKIE } from "@/lib/auth-constants";
import { gatewayApiUrl, isTokenExpired } from "@/lib/auth-token";

function clearAuthCookies(response: NextResponse): void {
  for (const name of [ACCESS_COOKIE, REFRESH_COOKIE]) {
    response.cookies.set(name, "", { httpOnly: true, sameSite: "lax", secure: process.env.NODE_ENV === "production", path: "/", maxAge: 0 });
  }
}

function setAuthCookies(response: NextResponse, accessToken: string, refreshToken: string, expiresIn: number): void {
  response.cookies.set(ACCESS_COOKIE, accessToken, { httpOnly: true, sameSite: "lax", secure: process.env.NODE_ENV === "production", path: "/", maxAge: Math.max(60, expiresIn) });
  response.cookies.set(REFRESH_COOKIE, refreshToken, { httpOnly: true, sameSite: "lax", secure: process.env.NODE_ENV === "production", path: "/", maxAge: 7 * 24 * 60 * 60 });
}

function requestHeadersWithTokens(request: NextRequest, accessToken?: string, refreshToken?: string): Headers {
  const cookies = request.cookies
    .getAll()
    .filter(({ name }) => name !== ACCESS_COOKIE && name !== REFRESH_COOKIE)
    .map(({ name, value }) => `${name}=${value}`);
  if (accessToken) cookies.push(`${ACCESS_COOKIE}=${accessToken}`);
  if (refreshToken) cookies.push(`${REFRESH_COOKIE}=${refreshToken}`);

  const headers = new Headers(request.headers);
  if (cookies.length) headers.set("cookie", cookies.join("; "));
  else headers.delete("cookie");
  return headers;
}

function skipRefresh(pathname: string): boolean {
  if (pathname.startsWith("/api/auth/")) return true;
  return [
    "/api/backend/auth/login",
    "/api/backend/auth/register",
    "/api/backend/auth/refresh",
    "/api/backend/auth/logout",
  ].includes(pathname);
}

export async function middleware(request: NextRequest) {
  const pathname = request.nextUrl.pathname;
  if (skipRefresh(pathname)) return NextResponse.next();

  const accessToken = request.cookies.get(ACCESS_COOKIE)?.value;
  const refreshToken = request.cookies.get(REFRESH_COOKIE)?.value;
  if (accessToken && !isTokenExpired(accessToken, 30)) return NextResponse.next();
  if (!accessToken && !refreshToken) return NextResponse.next();

  if (!refreshToken) {
    const response = NextResponse.next({
      request: { headers: requestHeadersWithTokens(request) },
    });
    clearAuthCookies(response);
    return response;
  }

  let upstream: Response;
  try {
    upstream = await fetch(`${gatewayApiUrl()}/auth/refresh`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ refreshToken }),
      cache: "no-store",
      signal: AbortSignal.timeout(5000),
    });
  } catch {
    // Keep the current cookies on transient network errors so the next request can retry.
    return NextResponse.next();
  }

  if (upstream.status === 401) {
    const response = NextResponse.next({
      request: { headers: requestHeadersWithTokens(request) },
    });
    clearAuthCookies(response);
    return response;
  }
  if (!upstream.ok) return NextResponse.next();

  const payload = (await upstream.json()) as {
    data?: { accessToken?: string; refreshToken?: string; expiresIn?: number };
    accessToken?: string;
    refreshToken?: string;
    expiresIn?: number;
  };
  const pair = payload.data ?? payload;
  if (!pair.accessToken || !pair.refreshToken || !pair.expiresIn) return NextResponse.next();

  const response = NextResponse.next({
    request: { headers: requestHeadersWithTokens(request, pair.accessToken, pair.refreshToken) },
  });
  setAuthCookies(response, pair.accessToken, pair.refreshToken, pair.expiresIn);
  return response;
}

export const config = {
  matcher: ["/((?!_next/static|_next/image|favicon.ico).*)"],
};
