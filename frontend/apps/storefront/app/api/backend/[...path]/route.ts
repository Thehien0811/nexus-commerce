import { NextResponse, type NextRequest } from "next/server";
import type { AuthResponse, User } from "@nexus/api-client";
import {
  ACCESS_COOKIE,
  CART_COOKIE,
  REFRESH_COOKIE,
  clearAuthCookies,
  setAuthCookies,
  setCartCookie,
} from "@/lib/auth-cookies";
import { gatewayApiUrl, refreshGatewayTokens } from "@/lib/api";
import { successEnvelope } from "@/lib/api-response";

const AUTH_TOKEN_PATHS = new Set(["auth/login", "auth/register", "auth/refresh"]);

async function forward(request: NextRequest, path: string, accessToken?: string, cartId?: string): Promise<Response> {
  const target = `${gatewayApiUrl()}/${path}${request.nextUrl.search}`;
  const headers = new Headers();
  const contentType = request.headers.get("content-type");
  if (contentType) headers.set("content-type", contentType);
  if (accessToken) headers.set("authorization", `Bearer ${accessToken}`);
  if (cartId) headers.set("x-cart-id", cartId);
  const requestId = request.headers.get("x-request-id");
  if (requestId) headers.set("x-request-id", requestId);

  const method = request.method.toUpperCase();
  const body = method === "GET" || method === "HEAD" ? undefined : await request.text();

  return fetch(target, { method, headers, body, cache: "no-store" });
}

async function handle(request: NextRequest, context: { params: Promise<{ path: string[] }> }) {
  const { path: segments } = await context.params;
  const path = segments.map(encodeURIComponent).join("/");
  const method = request.method.toUpperCase();

  let cartId = request.cookies.get(CART_COOKIE)?.value;
  let newCart = false;
  if (!cartId) {
    cartId = crypto.randomUUID();
    newCart = true;
  }

  let accessToken = request.cookies.get(ACCESS_COOKIE)?.value;
  let refreshToken = request.cookies.get(REFRESH_COOKIE)?.value;

  let upstream = await forward(request, path, accessToken, cartId);
  let rotated = false;

  if (upstream.status === 401 && refreshToken) {
    const pair = await refreshGatewayTokens(refreshToken);
    if (pair) {
      accessToken = pair.accessToken;
      refreshToken = pair.refreshToken;
      rotated = true;
      upstream = await forward(request, path, accessToken, cartId);
    }
  }

  const responseHeaders = new Headers();
  const upstreamType = upstream.headers.get("content-type");
  if (upstreamType) responseHeaders.set("content-type", upstreamType);
  const requestIdHeader = upstream.headers.get("x-request-id");
  if (requestIdHeader) responseHeaders.set("x-request-id", requestIdHeader);

  // Never let raw tokens reach browser JavaScript: login/register/refresh
  // responses are converted into httpOnly cookies and reduced to the user.
  if (upstream.ok && AUTH_TOKEN_PATHS.has(path) && method === "POST") {
    const payload = (await upstream.json()) as { data?: AuthResponse } & Partial<AuthResponse>;
    const auth = (payload.data ?? payload) as AuthResponse;
    const res = NextResponse.json(
      successEnvelope({ user: auth.user satisfies User }, requestIdHeader ?? undefined),
      { status: upstream.status },
    );
    setAuthCookies(res, auth.accessToken, auth.refreshToken, auth.expiresIn);
    if (newCart) setCartCookie(res, cartId);
    return res;
  }

  const raw = await upstream.arrayBuffer();
  const res = new NextResponse(raw, { status: upstream.status, headers: responseHeaders });

  if (rotated && accessToken && refreshToken) {
    setAuthCookies(res, accessToken, refreshToken);
  } else if (upstream.status === 401 && path !== "auth/login" && path !== "auth/register") {
    clearAuthCookies(res);
  }
  if (newCart && !upstream.ok) {
    // Still establish a stable guest cart identity for follow-up requests.
    setCartCookie(res, cartId);
  }
  if (newCart && upstream.ok) {
    setCartCookie(res, cartId);
  }
  return res;
}

export const GET = handle;
export const POST = handle;
export const PUT = handle;
export const PATCH = handle;
export const DELETE = handle;
export const dynamic = "force-dynamic";
