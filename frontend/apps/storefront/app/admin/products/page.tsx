import type { Metadata } from "next";
import { requireAdmin, getServerApi } from "@/lib/api";
import { PageHeader } from "@/components/common";
import { AdminProducts } from "@/features/admin/components/admin-products";
import type { CategoriesResponse, ProductsResponse } from "@nexus/api-client";

export const metadata: Metadata = { title: "Admin products" };

export default async function AdminProductsPage() {
  await requireAdmin();
  let products: ProductsResponse | undefined;
  let categories: CategoriesResponse | undefined;
  try {
    const { api } = await getServerApi();
    const [productsRes, categoriesRes] = await Promise.all([
      api.GET("/products", { params: { query: { page: 1, pageSize: 100, sort: "newest" } } }),
      api.GET("/categories"),
    ]);
    products = productsRes.data;
    categories = categoriesRes.data;
  } catch {
    products = undefined;
    categories = undefined;
  }

  return (
    <div className="space-y-6">
      <PageHeader title="Products" description="Create, edit and remove catalog products." />
      <AdminProducts initialProducts={products} initialCategories={categories} />
    </div>
  );
}
