import type { Metadata } from "next";
import { requireAdmin, getServerApi } from "@/lib/api";
import { PageHeader } from "@/components/common";
import { AdminCategories } from "@/features/admin/components/admin-categories";
import type { CategoriesResponse } from "@nexus/api-client";

export const metadata: Metadata = { title: "Admin categories" };

export default async function AdminCategoriesPage() {
  await requireAdmin();
  let categories: CategoriesResponse | undefined;
  try {
    const { api } = await getServerApi();
    const { data } = await api.GET("/categories");
    categories = data;
  } catch {
    categories = undefined;
  }

  return (
    <div className="space-y-6">
      <PageHeader title="Categories" description="Organize products into storefront categories." />
      <AdminCategories initialCategories={categories} />
    </div>
  );
}
