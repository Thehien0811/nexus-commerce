import type { Metadata } from "next";
import { getServerApi } from "@/lib/api";
import { PageHeader, ErrorState } from "@/components/common";
import { ProductsBrowser } from "@/features/products/components/products-browser";
import { parseProductSearchParams, toApiProductQuery, type RawSearchParams } from "@/features/products/lib/query";
import type { CategoriesResponse, ProductsResponse } from "@nexus/api-client";

export const metadata: Metadata = { title: "Products" };

export default async function ProductsPage({
  searchParams,
}: {
  searchParams: Promise<RawSearchParams>;
}) {
  const raw = await searchParams;
  const params = parseProductSearchParams(raw);

  let products: ProductsResponse | undefined;
  let categories: CategoriesResponse | undefined;
  let failed = false;
  try {
    const { api } = await getServerApi();
    const [productsRes, categoriesRes] = await Promise.all([
      api.GET("/products", { params: { query: toApiProductQuery(params) } }),
      api.GET("/categories"),
    ]);
    products = productsRes.data;
    categories = categoriesRes.data;
    failed = !products || !categories;
  } catch {
    failed = true;
  }

  if (failed || !products || !categories) {
    return (
      <div className="container-page">
        <PageHeader title="All products" />
        <div className="mt-8">
          <ErrorState title="Could not load products" message="The catalog service is unavailable. Please try again shortly." />
        </div>
      </div>
    );
  }

  return (
    <div className="container-page space-y-6">
      <PageHeader
        title="All products"
        description="Search, filter and sort the full Nexus catalog."
      />
      <ProductsBrowser initialParams={params} initialData={products} categories={categories.items} />
    </div>
  );
}
