"use client";

import { createNexusClient } from "@nexus/api-client";

/**
 * Browser-side client. All requests hit the Next.js BFF proxy which attaches
 * the httpOnly access token, rotates refresh tokens and manages guest carts.
 */
export const browserApi = createNexusClient({ baseUrl: "/api/backend" });
