import type { Metadata } from "next";
import { requireAdmin, getServerApi } from "@/lib/api";
import { PageHeader } from "@/components/common";
import { AdminOrders } from "@/features/admin/components/admin-orders";
import type { OrdersResponse } from "@nexus/api-client";

export const metadata: Metadata = { title: "Admin orders" };

export default async function AdminOrdersPage() {
  await requireAdmin();
  let orders: OrdersResponse | undefined;
  try {
    const { api } = await getServerApi();
    const { data } = await api.GET("/admin/orders", { params: { query: { page: 1, pageSize: 20 } } });
    orders = data;
  } catch {
    orders = undefined;
  }

  return (
    <div className="space-y-6">
      <PageHeader title="Orders" description="Track customer orders and update fulfilment status." />
      <AdminOrders initialOrders={orders} />
    </div>
  );
}
