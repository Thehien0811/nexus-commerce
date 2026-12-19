import type { Metadata } from "next";
import type { Cart } from "@nexus/api-client";
import { getServerApi } from "@/lib/api";
import { PageHeader } from "@/components/common";
import { CartView } from "@/features/cart/components/cart-view";

export const metadata: Metadata = { title: "Your cart" };

export default async function CartPage() {
  let cart: Cart | undefined;
  try {
    const { api } = await getServerApi();
    const res = await api.GET("/cart");
    cart = res.data;
  } catch {
    cart = undefined;
  }

  return (
    <div className="container-page space-y-6">
      <PageHeader title="Your cart" description="Review your items before checking out." />
      <CartView initialCart={cart} />
    </div>
  );
}
