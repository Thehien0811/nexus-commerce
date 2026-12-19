import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { requireUser, getServerApi } from "@/lib/api";
import { OrderDetail } from "@/features/orders/components/order-detail";
import type { Order } from "@nexus/api-client";

export const metadata: Metadata = { title: "Order details" };

export default async function OrderDetailPage({ params }: { params: Promise<{ id: string }> }) {
  await requireUser("/orders");
  const { id } = await params;

  let order: Order | null = null;
  try {
    const { api } = await getServerApi();
    const { data } = await api.GET("/orders/{id}", { params: { path: { id } } });
    order = data ?? null;
  } catch {
    order = null;
  }

  if (!order) notFound();

  return (
    <div className="container-page">
      <OrderDetail order={order} />
    </div>
  );
}
