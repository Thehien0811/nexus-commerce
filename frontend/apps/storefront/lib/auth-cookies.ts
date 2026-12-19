import "server-only";

import type { NextResponse } from "next/server";

export const ACCESS_COOKIE = "nexus_access";
export const REFRESH_COOKIE = "nexus_refresh";
export const CART_COOKIE = "nexus_cart";

function isSecure(): boolean {
  return process.env.NODE_ENV === "production";
}

export function setAuthCookies(res: NextResponse, accessToken: string, refreshToken: string, expiresIn = 900): void {
  res.cookies.set(ACCESS_COOKIE, accessToken, {
    httpOnly: true,
    sameSite: "lax",
    secure: isSecure(),
    path: "/",
    maxAge: Math.max(60, expiresIn),
  });
  res.cookies.set(REFRESH_COOKIE, refreshToken, {
    httpOnly: true,
    sameSite: "lax",
    secure: isSecure(),
    path: "/",
    maxAge: 7 * 24 * 60 * 60,
  });
}

export function clearAuthCookies(res: NextResponse): void {
  for (const name of [ACCESS_COOKIE, REFRESH_COOKIE]) {
    res.cookies.set(name, "", {
      httpOnly: true,
      sameSite: "lax",
      secure: isSecure(),
      path: "/",
      maxAge: 0,
    });
  }
}

export function setCartCookie(res: NextResponse, cartId: string): void {
  res.cookies.set(CART_COOKIE, cartId, {
    httpOnly: true,
    sameSite: "lax",
    secure: isSecure(),
    path: "/",
    maxAge: 365 * 24 * 60 * 60,
  });
}
