import type { Metadata } from "next";
import { requireAdmin, getServerApi } from "@/lib/api";
import { PageHeader } from "@/components/common";
import { AdminInventory } from "@/features/admin/components/admin-inventory";
import type { InventoryResponse, ProductsResponse } from "@nexus/api-client";

export const metadata: Metadata = { title: "Admin inventory" };

export default async function AdminInventoryPage() {
  await requireAdmin();
  let inventory: InventoryResponse | undefined;
  let products: ProductsResponse | undefined;
  try {
    const { api } = await getServerApi();
    const [inventoryRes, productsRes] = await Promise.all([
      api.GET("/admin/inventory", { params: { query: { page: 1, pageSize: 20 } } }),
      api.GET("/products", { params: { query: { page: 1, pageSize: 100 } } }),
    ]);
    inventory = inventoryRes.data;
    products = productsRes.data;
  } catch {
    inventory = undefined;
    products = undefined;
  }

  const productNames: Record<string, string> = {};
  for (const product of products?.items ?? []) {
    productNames[product.id] = product.name;
  }

  return (
    <div className="space-y-6">
      <PageHeader title="Inventory" description="Monitor stock levels and adjust quantities." />
      <AdminInventory initialInventory={inventory} productNames={productNames} />
    </div>
  );
}
