"use client";

import * as React from "react";
import Link from "next/link";
import Image from "next/image";
import { Minus, Plus, ShoppingBag, Trash2 } from "lucide-react";
import { Alert, Button, Card, CardContent, CardHeader, CardTitle, Separator, Skeleton } from "@nexus/ui";
import { getErrorMessage, type Cart } from "@nexus/api-client";
import { formatMoney } from "@/lib/format";
import { useSession } from "@/features/auth/hooks/use-auth";
import {
  useCart,
  useClearCart,
  useRemoveCartItem,
  useUpdateCartItem,
} from "../hooks/use-cart";

const FREE_SHIPPING_THRESHOLD = 10000;
const SHIPPING_FLAT = 999;

export function CartView({ initialCart }: { initialCart?: Cart }) {
  const { user } = useSession();
  const cartQuery = useCart(initialCart);
  const updateItem = useUpdateCartItem();
  const removeItem = useRemoveCartItem();
  const clearCart = useClearCart();
  const [error, setError] = React.useState<string | null>(null);

  const busy = updateItem.isPending || removeItem.isPending || clearCart.isPending;

  async function runAction(action: () => Promise<unknown>) {
    setError(null);
    try {
      await action();
    } catch (err) {
      setError(getErrorMessage(err, "Unable to update your cart"));
    }
  }

  if (cartQuery.isPending) {
    return (
      <div className="grid gap-8 lg:grid-cols-[1fr_360px]">
        <div className="space-y-4">
          {[0, 1].map((key) => (
            <div key={key} className="flex gap-4 rounded-xl border border-zinc-200 p-4">
              <Skeleton className="h-24 w-24 rounded-lg" />
              <div className="flex-1 space-y-2">
                <Skeleton className="h-4 w-1/2" />
                <Skeleton className="h-3 w-1/4" />
              </div>
            </div>
          ))}
        </div>
        <Skeleton className="h-64 w-full rounded-xl" />
      </div>
    );
  }

  if (cartQuery.isError) {
    return (
      <Alert variant="destructive">
        {cartQuery.error instanceof Error ? cartQuery.error.message : "Unable to load your cart"}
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
        <p className="mt-1 max-w-sm text-sm text-zinc-500">Add a few considered objects to get started.</p>
        <Button asChild className="mt-5">
          <Link href="/products">Browse products</Link>
        </Button>
      </div>
    );
  }

  const shipping = cart.subtotalCents >= FREE_SHIPPING_THRESHOLD ? 0 : SHIPPING_FLAT;
  const total = cart.subtotalCents + shipping;

  return (
    <div className="grid gap-8 lg:grid-cols-[1fr_360px]">
      <div className="space-y-4">
        {error ? <Alert variant="destructive">{error}</Alert> : null}
        {cart.items.map((item) => (
          <div key={item.id} className="flex flex-col gap-4 rounded-xl border border-zinc-200 bg-white p-4 sm:flex-row">
            <Link
              href={`/products/${item.slug}`}
              className="relative h-28 w-full shrink-0 overflow-hidden rounded-lg bg-zinc-100 sm:h-24 sm:w-24"
            >
              {item.imageUrl ? (
                <Image src={item.imageUrl} alt={item.name} fill sizes="96px" className="object-cover" />
              ) : null}
            </Link>
            <div className="flex flex-1 flex-col justify-between gap-3">
              <div className="flex items-start justify-between gap-3">
                <div>
                  <Link href={`/products/${item.slug}`} className="font-semibold hover:underline">
                    {item.name}
                  </Link>
                  <p className="mt-0.5 text-sm text-zinc-500">{formatMoney(item.priceCents)} each</p>
                  {item.stock <= 0 ? <p className="mt-1 text-xs font-medium text-red-600">Out of stock</p> : null}
                  {item.stock > 0 && item.quantity > item.stock ? (
                    <p className="mt-1 text-xs font-medium text-amber-600">Only {item.stock} available</p>
                  ) : null}
                </div>
                <Button
                  variant="ghost"
                  size="icon"
                  aria-label={`Remove ${item.name}`}
                  disabled={busy}
                  onClick={() => runAction(() => removeItem.mutateAsync(item.id))}
                  className="text-zinc-500 hover:text-red-600"
                >
                  <Trash2 className="h-4 w-4" />
                </Button>
              </div>
              <div className="flex flex-wrap items-center justify-between gap-3">
                <div className="inline-flex items-center rounded-lg border border-zinc-200">
                  <Button
                    variant="ghost"
                    size="icon"
                    className="h-8 w-8 rounded-r-none"
                    aria-label="Decrease quantity"
                    disabled={busy || item.quantity <= 1}
                    onClick={() => runAction(() => updateItem.mutateAsync({ itemId: item.id, quantity: item.quantity - 1 }))}
                  >
                    <Minus className="h-3.5 w-3.5" />
                  </Button>
                  <span className="w-10 text-center text-sm font-medium">{item.quantity}</span>
                  <Button
                    variant="ghost"
                    size="icon"
                    className="h-8 w-8 rounded-l-none"
                    aria-label="Increase quantity"
                    disabled={busy || item.quantity >= item.stock}
                    onClick={() => runAction(() => updateItem.mutateAsync({ itemId: item.id, quantity: item.quantity + 1 }))}
                  >
                    <Plus className="h-3.5 w-3.5" />
                  </Button>
                </div>
                <span className="font-semibold">{formatMoney(item.lineTotalCents)}</span>
              </div>
            </div>
          </div>
        ))}
        <div className="flex justify-between">
          <Button variant="outline" asChild>
            <Link href="/products">Continue shopping</Link>
          </Button>
          <Button
            variant="ghost"
            disabled={busy}
            onClick={() => runAction(() => clearCart.mutateAsync())}
            className="text-zinc-500"
          >
            Clear cart
          </Button>
        </div>
      </div>

      <Card className="h-fit">
        <CardHeader>
          <CardTitle>Order summary</CardTitle>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="flex justify-between text-sm">
            <span className="text-zinc-500">Subtotal ({cart.itemCount} items)</span>
            <span className="font-medium">{formatMoney(cart.subtotalCents)}</span>
          </div>
          <div className="flex justify-between text-sm">
            <span className="text-zinc-500">Shipping</span>
            <span className="font-medium">{shipping === 0 ? "Free" : formatMoney(shipping)}</span>
          </div>
          {shipping > 0 ? (
            <p className="rounded-lg bg-zinc-50 px-3 py-2 text-xs text-zinc-500">
              Add {formatMoney(FREE_SHIPPING_THRESHOLD - cart.subtotalCents)} more for free shipping.
            </p>
          ) : null}
          <Separator />
          <div className="flex justify-between text-base font-semibold">
            <span>Estimated total</span>
            <span>{formatMoney(total)}</span>
          </div>
          <Button asChild size="lg" className="w-full">
            <Link href={user ? "/checkout" : "/login?next=/checkout"}>
              {user ? "Proceed to checkout" : "Sign in to checkout"}
            </Link>
          </Button>
        </CardContent>
      </Card>
    </div>
  );
}
