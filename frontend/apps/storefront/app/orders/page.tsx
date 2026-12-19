import type { Metadata } from "next";
import { requireUser, getServerApi } from "@/lib/api";
import { PageHeader } from "@/components/common";
import { OrdersList } from "@/features/orders/components/orders-list";
import type { OrdersResponse } from "@nexus/api-client";

export const metadata: Metadata = { title: "Orders" };

export default async function OrdersPage() {
  await requireUser("/orders");

  let orders: OrdersResponse | undefined;
  try {
    const { api } = await getServerApi();
    const { data } = await api.GET("/orders", { params: { query: { page: 1, pageSize: 10 } } });
    orders = data;
  } catch {
    orders = undefined;
  }

  return (
    <div className="container-page space-y-6">
      <PageHeader title="Your orders" description="Track shipments and review past purchases." />
      <OrdersList initialData={orders} />
    </div>
  );
}
