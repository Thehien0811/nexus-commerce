import createClient from "openapi-fetch";
import type { Middleware } from "openapi-fetch";
import type { paths } from "@nexus/types";

export type { paths } from "@nexus/types";
export * from "@nexus/types";

export interface NexusClientOptions {
  /** Gateway root including /api/v1, e.g. http://localhost:8080/api/v1 */
  baseUrl: string;
  /** Optional bearer token for server-side calls. */
  accessToken?: string;
  /** Optional cart id for guest carts. */
  cartId?: string;
  /** Custom fetch (useful for Next.js patched fetch or tests). */
  fetch?: typeof fetch;
}

const errorMiddleware: Middleware = {
  onResponse({ response }) {
    // Callers inspect response.ok/data/error themselves; middleware exists as
    // the single extension point for logging and tracing headers.
    return response;
  },
};

export function createNexusClient(options: NexusClientOptions) {
  const headers: Record<string, string> = {};
  const middleware: Middleware = {
    onRequest({ request }) {
      if (options.accessToken) {
        request.headers.set("Authorization", `Bearer ${options.accessToken}`);
      }
      if (options.cartId) {
        request.headers.set("X-Cart-Id", options.cartId);
      }
      return request;
    },
    onResponse: errorMiddleware.onResponse,
  };

  const client = createClient<paths>({
    baseUrl: options.baseUrl,
    headers,
    fetch: options.fetch,
    cache: "no-store",
  });
  client.use(middleware);
  return client;
}

export type NexusClient = ReturnType<typeof createNexusClient>;

/** Extracts the gateway error envelope message from a typed/openapi-fetch error. */
export function getErrorMessage(error: unknown, fallback = "Something went wrong. Please try again."): string {
  if (!error) return fallback;
  if (typeof error === "string") return error || fallback;
  if (typeof error === "object") {
    const e = error as Record<string, unknown>;
    if (typeof e.message === "string" && e.message.length > 0) return e.message;
    if (typeof e.error === "string" && e.error.length > 0) return e.error;
  }
  return fallback;
}

/** Builds a query string, omitting undefined/empty values. */
export function buildQuery(params: Record<string, string | number | boolean | undefined | null>): string {
  const search = new URLSearchParams();
  for (const [key, value] of Object.entries(params)) {
    if (value === undefined || value === null || value === "") continue;
    search.set(key, String(value));
  }
  const qs = search.toString();
  return qs ? `?${qs}` : "";
}
