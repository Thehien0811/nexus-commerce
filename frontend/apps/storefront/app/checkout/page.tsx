import type { Metadata } from "next";
import { requireUser, getServerApi } from "@/lib/api";
import { PageHeader } from "@/components/common";
import { CheckoutForm } from "@/features/checkout/components/checkout-form";
import type { AddressesResponse, Cart } from "@nexus/api-client";

export const metadata: Metadata = { title: "Checkout" };

export default async function CheckoutPage() {
  await requireUser("/checkout");

  let cart: Cart | undefined;
  let addresses: AddressesResponse | undefined;
  try {
    const { api } = await getServerApi();
    const [cartRes, addressesRes] = await Promise.all([
      api.GET("/cart"),
      api.GET("/users/me/addresses"),
    ]);
    cart = cartRes.data;
    addresses = addressesRes.data;
  } catch {
    cart = undefined;
    addresses = undefined;
  }

  return (
    <div className="container-page space-y-6">
      <PageHeader title="Checkout" description="Confirm your shipping address and payment method." />
      <CheckoutForm initialCart={cart} initialAddresses={addresses} />
    </div>
  );
}
