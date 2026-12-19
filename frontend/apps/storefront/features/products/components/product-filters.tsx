"use client";

import { RotateCcw, SlidersHorizontal } from "lucide-react";
import { Button, Input, Label, Select } from "@nexus/ui";
import { PRODUCT_SORTS, type Category, type ProductSort } from "@nexus/api-client";
import type { ProductListParams } from "../lib/query";

export interface ProductFilterDraft {
  query: string;
  category: string;
  sort: ProductSort;
  minPrice: string;
  maxPrice: string;
}

export function draftFromParams(params: ProductListParams): ProductFilterDraft {
  return {
    query: params.query ?? "",
    category: params.category ?? "",
    sort: params.sort ?? "featured",
    minPrice: params.minPriceCents ? String(params.minPriceCents / 100) : "",
    maxPrice: params.maxPriceCents ? String(params.maxPriceCents / 100) : "",
  };
}

export function ProductFilters({
  draft,
  categories,
  fixedCategorySlug,
  onChange,
  onApply,
  onReset,
}: {
  draft: ProductFilterDraft;
  categories: Category[];
  fixedCategorySlug?: string;
  onChange: (next: ProductFilterDraft) => void;
  onApply: () => void;
  onReset: () => void;
}) {
  return (
    <form
      onSubmit={(event) => {
        event.preventDefault();
        onApply();
      }}
      className="rounded-xl border border-zinc-200 bg-white p-4"
    >
      <div className="mb-3 flex items-center gap-2 text-sm font-semibold">
        <SlidersHorizontal className="h-4 w-4" /> Filters
      </div>
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-5">
        <div className="space-y-1.5 lg:col-span-2">
          <Label htmlFor="filter-query">Search</Label>
          <Input
            id="filter-query"
            value={draft.query}
            onChange={(event) => onChange({ ...draft, query: event.target.value })}
            placeholder="Name, SKU, description…"
          />
        </div>
        {!fixedCategorySlug ? (
          <div className="space-y-1.5">
            <Label htmlFor="filter-category">Category</Label>
            <Select
              id="filter-category"
              value={draft.category}
              onChange={(event) => onChange({ ...draft, category: event.target.value })}
            >
              <option value="">All categories</option>
              {categories.map((category) => (
                <option key={category.id} value={category.slug}>
                  {category.name}
                </option>
              ))}
            </Select>
          </div>
        ) : null}
        <div className="space-y-1.5">
          <Label htmlFor="filter-min">Min price ($)</Label>
          <Input
            id="filter-min"
            type="number"
            min={0}
            step="0.01"
            inputMode="decimal"
            value={draft.minPrice}
            onChange={(event) => onChange({ ...draft, minPrice: event.target.value })}
            placeholder="0"
          />
        </div>
        <div className="space-y-1.5">
          <Label htmlFor="filter-max">Max price ($)</Label>
          <Input
            id="filter-max"
            type="number"
            min={0}
            step="0.01"
            inputMode="decimal"
            value={draft.maxPrice}
            onChange={(event) => onChange({ ...draft, maxPrice: event.target.value })}
            placeholder="Any"
          />
        </div>
        <div className="space-y-1.5">
          <Label htmlFor="filter-sort">Sort by</Label>
          <Select
            id="filter-sort"
            value={draft.sort}
            onChange={(event) => {
              const sort = event.target.value as ProductSort;
              onChange({ ...draft, sort });
            }}
          >
            {PRODUCT_SORTS.map((option) => (
              <option key={option.value} value={option.value}>
                {option.label}
              </option>
            ))}
          </Select>
        </div>
      </div>
      <div className="mt-4 flex flex-wrap gap-2">
        <Button type="submit" size="sm">
          Apply filters
        </Button>
        <Button type="button" size="sm" variant="outline" onClick={onReset}>
          <RotateCcw className="h-3.5 w-3.5" /> Reset
        </Button>
      </div>
    </form>
  );
}
