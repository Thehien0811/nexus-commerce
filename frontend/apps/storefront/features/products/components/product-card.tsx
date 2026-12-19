import Link from "next/link";
import Image from "next/image";
import { Badge } from "@nexus/ui";
import type { Product } from "@nexus/api-client";
import { formatMoney } from "@/lib/format";
import { AddToCartButton } from "./add-to-cart-button";

export function ProductCard({ product }: { product: Product }) {
  const outOfStock = product.stock <= 0;
  return (
    <article className="group flex flex-col overflow-hidden rounded-xl border border-zinc-200 bg-white transition-shadow hover:shadow-md">
      <Link href={`/products/${product.slug}`} className="relative block aspect-square overflow-hidden bg-zinc-100">
        {product.imageUrl ? (
          <Image
            src={product.imageUrl}
            alt={product.name}
            fill
            sizes="(max-width: 640px) 100vw, (max-width: 1024px) 50vw, 25vw"
            className="object-cover transition-transform duration-300 group-hover:scale-105"
          />
        ) : (
          <div className="flex h-full items-center justify-center text-sm text-zinc-400">No image</div>
        )}
        {product.featured && !outOfStock ? (
          <Badge className="absolute left-3 top-3" variant="secondary">
            Featured
          </Badge>
        ) : null}
        {outOfStock ? (
          <Badge className="absolute left-3 top-3" variant="danger">
            Out of stock
          </Badge>
        ) : null}
      </Link>
      <div className="flex flex-1 flex-col p-4">
        <p className="text-xs font-medium uppercase tracking-wide text-zinc-400">{product.categoryName}</p>
        <Link href={`/products/${product.slug}`} className="mt-1 line-clamp-2 font-semibold leading-snug hover:underline">
          {product.name}
        </Link>
        <div className="mt-2 flex items-center justify-between gap-2">
          <span className="text-base font-semibold">{formatMoney(product.priceCents, product.currency)}</span>
          {!outOfStock && product.stock <= 10 ? (
            <span className="text-xs text-amber-600">Only {product.stock} left</span>
          ) : null}
        </div>
        <div className="mt-4">
          <AddToCartButton productId={product.id} stock={product.stock} size="sm" className="w-full" />
        </div>
      </div>
    </article>
  );
}
