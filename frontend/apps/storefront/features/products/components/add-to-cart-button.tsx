"use client";

import * as React from "react";
import Link from "next/link";
import { Check, ShoppingBag } from "lucide-react";
import { Button } from "@nexus/ui";
import { getErrorMessage } from "@nexus/api-client";
import { useAddToCart } from "@/features/cart/hooks/use-cart";

export function AddToCartButton({
  productId,
  stock,
  size = "default",
  showQuantity = false,
  className,
}: {
  productId: string;
  stock: number;
  size?: "default" | "sm" | "lg";
  showQuantity?: boolean;
  className?: string;
}) {
  const addToCart = useAddToCart();
  const [quantity, setQuantity] = React.useState(1);
  const [added, setAdded] = React.useState(false);
  const [error, setError] = React.useState<string | null>(null);
  const timeoutRef = React.useRef<ReturnType<typeof setTimeout> | null>(null);

  React.useEffect(() => {
    return () => {
      if (timeoutRef.current) clearTimeout(timeoutRef.current);
    };
  }, []);

  const outOfStock = stock <= 0;
  const maxQty = Math.max(1, Math.min(stock, 20));

  async function handleAdd() {
    setError(null);
    try {
      await addToCart.mutateAsync({ productId, quantity });
      setAdded(true);
      if (timeoutRef.current) clearTimeout(timeoutRef.current);
      timeoutRef.current = setTimeout(() => setAdded(false), 2500);
    } catch (err) {
      setError(getErrorMessage(err, "Could not add this item to your cart"));
    }
  }

  return (
    <div className={className}>
      <div className="flex items-center gap-2">
        {showQuantity ? (
          <label className="flex items-center gap-2 text-sm">
            <span className="sr-only">Quantity</span>
            <select
              value={quantity}
              onChange={(event) => setQuantity(Number(event.target.value))}
              disabled={outOfStock}
              className="h-10 rounded-lg border border-zinc-200 bg-white px-3 text-sm"
              aria-label="Quantity"
            >
              {Array.from({ length: maxQty }).map((_, index) => (
                <option key={index + 1} value={index + 1}>
                  {index + 1}
                </option>
              ))}
            </select>
          </label>
        ) : null}
        <Button
          type="button"
          size={size}
          className="flex-1"
          disabled={outOfStock || addToCart.isPending}
          onClick={handleAdd}
        >
          {outOfStock ? (
            "Out of stock"
          ) : added ? (
            <>
              <Check className="h-4 w-4" /> Added to cart
            </>
          ) : (
            <>
              <ShoppingBag className="h-4 w-4" /> {addToCart.isPending ? "Adding…" : "Add to cart"}
            </>
          )}
        </Button>
      </div>
      {error ? (
        <p className="mt-2 text-xs font-medium text-red-600">
          {error}{" "}
          <Link href="/cart" className="underline">
            View cart
          </Link>
        </p>
      ) : null}
    </div>
  );
}
