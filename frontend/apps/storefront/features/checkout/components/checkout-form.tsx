"use client";

import * as React from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { CreditCard, MapPin, Plus, ShoppingBag, Wallet } from "lucide-react";
import {
  Alert,
  Badge,
  Button,
  Card,
  CardContent,
  CardHeader,
  CardTitle,
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  Separator,
  Skeleton,
} from "@nexus/ui";
import {
  PAYMENT_METHODS,
  getErrorMessage,
  type Address,
  type AddressInput,
  type AddressesResponse,
  type Cart,
} from "@nexus/api-client";
import { formatMoney } from "@/lib/format";
import { useCart } from "@/features/cart/hooks/use-cart";
import { useAddresses, useCreateAddress } from "@/features/auth/hooks/use-account";
import { AddressForm } from "@/features/auth/components/address-form";
import { checkoutSchema, type CheckoutValues } from "../schemas";
import { useCreateOrder } from "../hooks/use-checkout";

const FREE_SHIPPING_THRESHOLD = 10000;
const SHIPPING_FLAT = 999;

function pickDefaultAddress(addresses: Address[]): string {
  if (addresses.length === 0) return "";
  return (addresses.find((address) => address.isDefault) ?? addresses[0]).id;
}

export function CheckoutForm({
  initialCart,
  initialAddresses,
}: {
  initialCart?: Cart;
  initialAddresses?: AddressesResponse;
}) {
  const router = useRouter();
  const cartQuery = useCart(initialCart);
  const addressesQuery = useAddresses(initialAddresses);
  const createAddress = useCreateAddress();
  const createOrder = useCreateOrder();
  const [formError, setFormError] = React.useState<string | null>(null);
  const [addressDialogOpen, setAddressDialogOpen] = React.useState(false);

  const {
    register,
    handleSubmit,
    setValue,
    watch,
    formState: { errors },
  } = useForm<CheckoutValues>({
    resolver: zodResolver(checkoutSchema),
    defaultValues: {
      addressId: pickDefaultAddress(initialAddresses?.items ?? []),
      paymentMethod: "card",
    },
  });

  const addresses = React.useMemo(() => addressesQuery.data?.items ?? [], [addressesQuery.data]);
  const selectedAddressId = watch("addressId");
  const paymentMethod = watch("paymentMethod");

  React.useEffect(() => {
    if (addresses.length === 0) return;
    const stillValid = addresses.some((address) => address.id === selectedAddressId);
    if (!stillValid) setValue("addressId", pickDefaultAddress(addresses));
  }, [addresses, selectedAddressId, setValue]);

  const onSubmit = handleSubmit(async (values) => {
    setFormError(null);
    try {
      const order = await createOrder.mutateAsync({
        addressId: values.addressId,
        paymentMethod: values.paymentMethod,
      });
      router.push(`/checkout/success?orderId=${encodeURIComponent(order.id)}`);
      router.refresh();
    } catch (err) {
      setFormError(getErrorMessage(err, "Unable to place your order"));
    }
  });

  async function handleCreateAddress(input: AddressInput) {
    const address = await createAddress.mutateAsync(input);
    setValue("addressId", address.id, { shouldValidate: true });
    setAddressDialogOpen(false);
  }

  if (cartQuery.isPending) {
    return (
      <div className="grid gap-8 lg:grid-cols-[1fr_380px]">
        <Skeleton className="h-80 w-full rounded-xl" />
        <Skeleton className="h-72 w-full rounded-xl" />
      </div>
    );
  }

  if (cartQuery.isError) {
    return (
      <Alert variant="destructive">
        {getErrorMessage(cartQuery.error, "Unable to load your cart")}
      </Alert>
    );
  }

  const cart = cartQuery.data;
  if (!cart || cart.items.length === 0) {
    return (
      <div className="flex flex-col items-center justify-center rounded-xl border border-dashed border-zinc-300 bg-white px-6 py-16 text-center">
        <div className="flex h-12 w-12 items-center justify-center rounded-full bg-zinc-100 text-zinc-500">
          <ShoppingBag className="h-5 w-5" />
        </div>
        <h2 className="mt-4 text-lg font-semibold">Your cart is empty</h2>
        <p className="mt-1 max-w-sm text-sm text-zinc-500">Add items to your cart before checking out.</p>
        <Button asChild className="mt-5">
          <Link href="/products">Browse products</Link>
        </Button>
      </div>
    );
  }

  const shipping = cart.subtotalCents >= FREE_SHIPPING_THRESHOLD ? 0 : SHIPPING_FLAT;
  const total = cart.subtotalCents + shipping;

  return (
    <>
      <form onSubmit={onSubmit} className="grid gap-8 lg:grid-cols-[1fr_380px]" noValidate>
        <div className="space-y-6">
          {formError ? <Alert variant="destructive">{formError}</Alert> : null}

          <Card>
            <CardHeader className="flex-row items-start justify-between gap-4 space-y-0">
              <div className="space-y-1.5">
                <CardTitle className="flex items-center gap-2">
                  <MapPin className="h-4 w-4" /> Shipping address
                </CardTitle>
              </div>
              <Button type="button" variant="outline" size="sm" onClick={() => setAddressDialogOpen(true)}>
                <Plus className="h-3.5 w-3.5" /> New address
              </Button>
            </CardHeader>
            <CardContent className="space-y-3">
              {addressesQuery.isError ? (
                <Alert variant="destructive">
                  {getErrorMessage(addressesQuery.error, "Unable to load your addresses")}
                </Alert>
              ) : addresses.length === 0 ? (
                <div className="rounded-lg border border-dashed border-zinc-300 p-6 text-center text-sm text-zinc-500">
                  You have no saved addresses yet. Add one to continue.
                </div>
              ) : (
                <div className="grid gap-3 sm:grid-cols-2">
                  {addresses.map((address) => {
                    const active = selectedAddressId === address.id;
                    return (
                      <label
                        key={address.id}
                        className={`cursor-pointer rounded-xl border p-4 transition ${
                          active ? "border-zinc-900 ring-1 ring-zinc-900" : "border-zinc-200 hover:border-zinc-300"
                        }`}
                      >
                        <div className="flex items-start gap-3">
                          <input
                            type="radio"
                            value={address.id}
                            className="mt-1 h-4 w-4"
                            {...register("addressId")}
                          />
                          <div className="min-w-0 flex-1">
                            <div className="flex items-center gap-2">
                              <span className="font-semibold">{address.label || "Address"}</span>
                              {address.isDefault ? <Badge variant="success">Default</Badge> : null}
                            </div>
                            <p className="mt-1 text-sm font-medium">{address.fullName}</p>
                            <p className="text-sm text-zinc-600">
                              {address.line1}
                              {address.line2 ? `, ${address.line2}` : ""}
                            </p>
                            <p className="text-sm text-zinc-600">
                              {[address.city, address.state, address.postalCode].filter(Boolean).join(", ")}
                            </p>
                            <p className="text-sm text-zinc-600">{address.country}</p>
                          </div>
                        </div>
                      </label>
                    );
                  })}
                </div>
              )}
              {errors.addressId ? <p className="field-error">{errors.addressId.message}</p> : null}
              <p className="text-xs text-zinc-500">
                Need to edit an address?{" "}
                <Link href="/account" className="font-medium text-zinc-900 underline-offset-4 hover:underline">
                  Manage addresses
                </Link>
              </p>
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2">
                <CreditCard className="h-4 w-4" /> Payment method
              </CardTitle>
            </CardHeader>
            <CardContent className="space-y-3">
              {PAYMENT_METHODS.map((method) => {
                const active = paymentMethod === method.value;
                return (
                  <label
                    key={method.value}
                    className={`flex cursor-pointer items-center gap-3 rounded-xl border p-4 transition ${
                      active ? "border-zinc-900 ring-1 ring-zinc-900" : "border-zinc-200 hover:border-zinc-300"
                    }`}
                  >
                    <input
                      type="radio"
                      value={method.value}
                      className="h-4 w-4"
                      {...register("paymentMethod")}
                    />
                    <Wallet className="h-4 w-4 text-zinc-500" />
                    <span className="text-sm font-medium">{method.label}</span>
                  </label>
                );
              })}
              {errors.paymentMethod ? <p className="field-error">{errors.paymentMethod.message}</p> : null}
              <p className="text-xs text-zinc-500">
                Payments are simulated in this demo environment. Card and wallet orders are marked paid instantly;
                cash on delivery is marked paid when fulfilled.
              </p>
            </CardContent>
          </Card>
        </div>

        <Card className="h-fit">
          <CardHeader>
            <CardTitle>Order summary</CardTitle>
          </CardHeader>
          <CardContent className="space-y-4">
            <ul className="space-y-3">
              {cart.items.map((item) => (
                <li key={item.id} className="flex justify-between gap-3 text-sm">
                  <span className="min-w-0 flex-1 truncate text-zinc-600">
                    {item.name} <span className="text-zinc-400">× {item.quantity}</span>
                  </span>
                  <span className="font-medium">{formatMoney(item.lineTotalCents)}</span>
                </li>
              ))}
            </ul>
            <Separator />
            <div className="flex justify-between text-sm">
              <span className="text-zinc-500">Subtotal</span>
              <span className="font-medium">{formatMoney(cart.subtotalCents)}</span>
            </div>
            <div className="flex justify-between text-sm">
              <span className="text-zinc-500">Shipping</span>
              <span className="font-medium">{shipping === 0 ? "Free" : formatMoney(shipping)}</span>
            </div>
            <Separator />
            <div className="flex justify-between text-base font-semibold">
              <span>Total</span>
              <span>{formatMoney(total)}</span>
            </div>
            <Button
              type="submit"
              size="lg"
              className="w-full"
              disabled={createOrder.isPending || addresses.length === 0}
            >
              {createOrder.isPending ? "Placing order…" : `Place order · ${formatMoney(total)}`}
            </Button>
            <Button type="button" variant="ghost" asChild className="w-full">
              <Link href="/cart">Back to cart</Link>
            </Button>
          </CardContent>
        </Card>
      </form>

      <Dialog open={addressDialogOpen} onOpenChange={setAddressDialogOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>New shipping address</DialogTitle>
            <DialogDescription>This address will be saved to your account.</DialogDescription>
          </DialogHeader>
          <AddressForm
            onSubmit={handleCreateAddress}
            onCancel={() => setAddressDialogOpen(false)}
            submitting={createAddress.isPending}
            submitLabel="Save and use"
          />
        </DialogContent>
      </Dialog>
    </>
  );
}
