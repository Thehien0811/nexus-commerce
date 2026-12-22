import createClient from "openapi-fetch";
import type { Middleware } from "openapi-fetch";
import type { paths } from "@nexus/types";

export type { paths } from "@nexus/types";
export * from "@nexus/types";

type UnwrapListResponse<Data, Meta> = NonNullable<Data> extends readonly unknown[]
  ? Meta extends { pagination?: infer Pagination }
    ? NonNullable<Pagination> extends {
        page: infer Page extends number;
        pageSize: infer PageSize extends number;
        totalItems: infer Total extends number;
      }
      ? { items: NonNullable<Data>; total: Total; page: Page; pageSize: PageSize }
      : { items: NonNullable<Data> }
    : { items: NonNullable<Data> }
  : NonNullable<Data>;

type UnwrapApiEnvelope<T> = T extends { success: true; data?: infer Data; meta?: infer Meta }
  ? UnwrapListResponse<Data, Meta>
  : T extends { success: false; error?: infer Error; meta?: unknown }
    ? NonNullable<Error>
    : T extends object
      ? { [Key in keyof T]: UnwrapApiEnvelope<T[Key]> }
      : T;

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

async function unwrapApiResponse(response: Response): Promise<Response> {
  if (!response.headers.get("content-type")?.includes("application/json")) return response;

  const payload: unknown = await response.clone().json().catch(() => undefined);
  if (!payload || typeof payload !== "object") return response;
  const envelope = payload as Record<string, unknown>;
  const meta = envelope.meta as { pagination?: Record<string, number> } | undefined;
  let body: unknown;

  if (response.ok && envelope.success === true && "data" in envelope) {
    body = envelope.data;
    if (Array.isArray(body)) {
      const pagination = meta?.pagination;
      body = pagination
        ? {
            items: body,
            total: pagination.totalItems,
            page: pagination.page,
            pageSize: pagination.pageSize,
          }
        : { items: body };
    }
  } else if (!response.ok && envelope.success === false && envelope.error) {
    body = envelope.error;
  } else {
    return response;
  }

  const headers = new Headers(response.headers);
  headers.delete("content-length");
  return new Response(JSON.stringify(body), {
    status: response.status,
    statusText: response.statusText,
    headers,
  });
}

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
    onResponse({ response }) {
      return unwrapApiResponse(response);
    },
  };

  const client = createClient<UnwrapApiEnvelope<paths>>({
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
    if (typeof e.code === "string" && e.code.length > 0) return e.code;
    if (typeof e.error === "string" && e.error.length > 0) return e.error;
    if (e.error && typeof e.error === "object") return getErrorMessage(e.error, fallback);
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
