import type { Metadata } from "next";
import Link from "next/link";
import { redirect } from "next/navigation";
import { Button } from "@nexus/ui";
import { requireUser, getServerApi } from "@/lib/api";
import { ErrorState } from "@/components/common";
import { OrderConfirmation } from "@/features/checkout/components/order-confirmation";
import type { Order } from "@nexus/api-client";

export const metadata: Metadata = { title: "Order confirmed" };

export default async function CheckoutSuccessPage({
  searchParams,
}: {
  searchParams: Promise<{ orderId?: string | string[] }>;
}) {
  await requireUser("/orders");
  const params = await searchParams;
  const orderId = Array.isArray(params.orderId) ? params.orderId[0] : params.orderId;
  if (!orderId) redirect("/orders");

  let order: Order | null = null;
  try {
    const { api } = await getServerApi();
    const { data } = await api.GET("/orders/{id}", { params: { path: { id: orderId } } });
    order = data ?? null;
  } catch {
    order = null;
  }

  if (!order) {
    return (
      <div className="container-page max-w-3xl space-y-4">
        <ErrorState title="Order not found" message="We could not find that order, or it may belong to another account." />
        <div className="flex justify-center">
          <Button asChild variant="outline">
            <Link href="/orders">Back to orders</Link>
          </Button>
        </div>
      </div>
    );
  }

  return (
    <div className="container-page">
      <OrderConfirmation order={order} />
    </div>
  );
}
