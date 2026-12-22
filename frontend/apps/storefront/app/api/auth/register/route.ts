import { NextResponse, type NextRequest } from "next/server";
import type { AuthResponse } from "@nexus/api-client";
import { setAuthCookies } from "@/lib/auth-cookies";
import { gatewayApiUrl } from "@/lib/api";
import { errorEnvelope, successEnvelope } from "@/lib/api-response";

export async function POST(request: NextRequest) {
  let body: unknown;
  try {
    body = await request.json();
  } catch {
    return NextResponse.json(errorEnvelope("invalid_request", "Invalid request body"), { status: 400 });
  }
  const upstream = await fetch(`${gatewayApiUrl()}/auth/register`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
    cache: "no-store",
  });
  const data = await upstream.json().catch(() => null);
  if (!upstream.ok || !data) {
    return NextResponse.json(data ?? errorEnvelope("internal_error", "Registration failed"), { status: upstream.status });
  }
  const auth = ((data as { data?: AuthResponse }).data ?? data) as AuthResponse;
  const res = NextResponse.json(successEnvelope({ user: auth.user }, upstream.headers.get("x-request-id") ?? undefined), { status: 201 });
  setAuthCookies(res, auth.accessToken, auth.refreshToken, auth.expiresIn);
  return res;
}
