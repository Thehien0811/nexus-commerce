import { NextResponse, type NextRequest } from "next/server";
import type { AuthResponse } from "@nexus/api-client";
import { setAuthCookies } from "@/lib/auth-cookies";
import { gatewayApiUrl } from "@/lib/api";

export async function POST(request: NextRequest) {
  let body: unknown;
  try {
    body = await request.json();
  } catch {
    return NextResponse.json({ error: "invalid_request", message: "Invalid request body" }, { status: 400 });
  }
  const upstream = await fetch(`${gatewayApiUrl()}/auth/register`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
    cache: "no-store",
  });
  const data = await upstream.json().catch(() => null);
  if (!upstream.ok || !data) {
    return NextResponse.json(data ?? { error: "internal_error", message: "Registration failed" }, { status: upstream.status });
  }
  const auth = data as AuthResponse;
  const res = NextResponse.json({ user: auth.user }, { status: 201 });
  setAuthCookies(res, auth.accessToken, auth.refreshToken, auth.expiresIn);
  return res;
}
