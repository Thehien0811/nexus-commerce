import type { ProductSort } from "@nexus/api-client";

export interface ProductListParams {
  query?: string;
  category?: string;
  categoryId?: string;
  minPriceCents?: number;
  maxPriceCents?: number;
  sort?: ProductSort;
  page: number;
  pageSize: number;
}

export type RawSearchParams = Record<string, string | string[] | undefined>;

function first(value: string | string[] | undefined): string | undefined {
  if (Array.isArray(value)) return value[0];
  return value;
}

function toInt(value: string | undefined): number | undefined {
  if (!value) return undefined;
  const n = Number.parseInt(value, 10);
  return Number.isFinite(n) && n >= 0 ? n : undefined;
}

const VALID_SORTS: ProductSort[] = ["featured", "newest", "price_asc", "price_desc", "name_asc", "name_desc"];

export function parseProductSearchParams(raw: RawSearchParams): ProductListParams {
  const sortRaw = first(raw.sort) as ProductSort | undefined;
  const page = toInt(first(raw.page)) ?? 1;
  const pageSize = toInt(first(raw.pageSize)) ?? 12;
  return {
    query: first(raw.query) || first(raw.q) || undefined,
    category: first(raw.category) || undefined,
    categoryId: first(raw.categoryId) || undefined,
    minPriceCents: toInt(first(raw.minPriceCents)),
    maxPriceCents: toInt(first(raw.maxPriceCents)),
    sort: sortRaw && VALID_SORTS.includes(sortRaw) ? sortRaw : undefined,
    page: page < 1 ? 1 : page,
    pageSize: pageSize < 1 || pageSize > 48 ? 12 : pageSize,
  };
}

export function toApiProductQuery(params: ProductListParams) {
  return {
    query: params.query || undefined,
    category: params.category || undefined,
    categoryId: params.categoryId || undefined,
    minPriceCents: params.minPriceCents,
    maxPriceCents: params.maxPriceCents,
    sort: params.sort,
    page: params.page,
    pageSize: params.pageSize,
  };
}

export function paramsKey(params: ProductListParams): string {
  return JSON.stringify(toApiProductQuery(params));
}
