"use client";

import * as React from "react";
import { ChevronLeft, ChevronRight, PackageSearch } from "lucide-react";
import { Button } from "@nexus/ui";
import type { Category, ProductsResponse } from "@nexus/api-client";
import { EmptyState, ErrorState, ProductGridSkeleton } from "@/components/common";
import { useProducts } from "../hooks/use-products";
import { paramsKey, type ProductListParams } from "../lib/query";
import { ProductFilters, draftFromParams, type ProductFilterDraft } from "./product-filters";
import { ProductGrid } from "./product-grid";

function draftToParams(draft: ProductFilterDraft, base: ProductListParams, fixedCategorySlug?: string): ProductListParams {
  const parsePrice = (value: string): number | undefined => {
    if (!value.trim()) return undefined;
    const n = Number(value);
    if (!Number.isFinite(n) || n < 0) return undefined;
    return Math.round(n * 100);
  };
  return {
    query: draft.query.trim() || undefined,
    category: fixedCategorySlug ?? (draft.category || undefined),
    categoryId: base.categoryId,
    minPriceCents: parsePrice(draft.minPrice),
    maxPriceCents: parsePrice(draft.maxPrice),
    sort: draft.sort,
    page: 1,
    pageSize: base.pageSize,
  };
}

export function ProductsBrowser({
  initialParams,
  initialData,
  categories,
  fixedCategorySlug,
}: {
  initialParams: ProductListParams;
  initialData: ProductsResponse;
  categories: Category[];
  fixedCategorySlug?: string;
}) {
  const [params, setParams] = React.useState<ProductListParams>(initialParams);
  const [draft, setDraft] = React.useState<ProductFilterDraft>(() => draftFromParams(initialParams));
  const initialKey = React.useMemo(() => paramsKey(initialParams), [initialParams]);

  const isInitial = paramsKey(params) === initialKey;
  const query = useProducts(params, isInitial ? initialData : undefined);

  const applyFilters = () => {
    setParams(draftToParams(draft, initialParams, fixedCategorySlug));
  };

  const resetFilters = () => {
    const next = draftFromParams({ ...initialParams, query: undefined, category: fixedCategorySlug, minPriceCents: undefined, maxPriceCents: undefined, sort: undefined, page: 1 });
    setDraft(next);
    setParams({
      category: fixedCategorySlug ?? undefined,
      categoryId: undefined,
      page: 1,
      pageSize: initialParams.pageSize,
    });
  };

  const data = query.data;
  const totalPages = data ? Math.max(1, Math.ceil(data.total / data.pageSize)) : 1;

  function goToPage(page: number) {
    setParams((prev) => ({ ...prev, page }));
  }

  return (
    <div className="space-y-6">
      <ProductFilters
        draft={draft}
        categories={categories}
        fixedCategorySlug={fixedCategorySlug}
        onChange={setDraft}
        onApply={applyFilters}
        onReset={resetFilters}
      />

      <div className="flex flex-wrap items-center justify-between gap-2 text-sm text-zinc-500">
        <span>
          {query.isFetching && !query.isPending ? "Updating results…" : data ? `${data.total} product${data.total === 1 ? "" : "s"}` : ""}
        </span>
        {data && data.total > 0 ? (
          <span>
            Page {data.page} of {totalPages}
          </span>
        ) : null}
      </div>

      {query.isPending ? (
        <ProductGridSkeleton count={8} />
      ) : query.isError ? (
        <ErrorState title="Could not load products" message={query.error instanceof Error ? query.error.message : undefined} />
      ) : !data || data.items.length === 0 ? (
        <EmptyState
          icon={PackageSearch}
          title="No products found"
          description="Try adjusting your search, category or price filters."
        />
      ) : (
        <>
          <ProductGrid products={data.items} />
          {totalPages > 1 ? (
            <div className="flex items-center justify-center gap-2 pt-2">
              <Button
                variant="outline"
                size="sm"
                disabled={data.page <= 1}
                onClick={() => goToPage(data.page - 1)}
              >
                <ChevronLeft className="h-4 w-4" /> Previous
              </Button>
              <span className="px-2 text-sm text-zinc-600">
                {data.page} / {totalPages}
              </span>
              <Button
                variant="outline"
                size="sm"
                disabled={data.page >= totalPages}
                onClick={() => goToPage(data.page + 1)}
              >
                Next <ChevronRight className="h-4 w-4" />
              </Button>
            </div>
          ) : null}
        </>
      )}
    </div>
  );
}
