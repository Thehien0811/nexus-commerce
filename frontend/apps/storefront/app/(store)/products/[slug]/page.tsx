import type { Metadata } from "next";
import Link from "next/link";
import Image from "next/image";
import { notFound } from "next/navigation";
import { ChevronRight, PackageCheck, ShieldCheck, Truck } from "lucide-react";
import { Badge, Separator } from "@nexus/ui";
import { getServerApi } from "@/lib/api";
import { formatMoney } from "@/lib/format";
import { SectionHeading } from "@/components/common";
import { AddToCartButton } from "@/features/products/components/add-to-cart-button";
import { ProductGrid } from "@/features/products/components/product-grid";
import type { Product } from "@nexus/api-client";

async function loadProduct(slug: string): Promise<Product | null> {
  try {
    const { api } = await getServerApi();
    const { data } = await api.GET("/products/{slug}", { params: { path: { slug } } });
    return data ?? null;
  } catch {
    return null;
  }
}

export async function generateMetadata({ params }: { params: Promise<{ slug: string }> }): Promise<Metadata> {
  const { slug } = await params;
  const product = await loadProduct(slug);
  return { title: product?.name ?? "Product" };
}

export default async function ProductDetailPage({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = await params;
  const product = await loadProduct(slug);
  if (!product) notFound();

  let related: Product[] = [];
  try {
    const { api } = await getServerApi();
    const res = await api.GET("/products", {
      params: { query: { categoryId: product.categoryId, pageSize: 5 } },
    });
    related = (res.data?.items ?? []).filter((item) => item.id !== product.id).slice(0, 4);
  } catch {
    related = [];
  }

  const inStock = product.stock > 0;
  const lowStock = inStock && product.stock <= 10;

  return (
    <div className="container-page space-y-14">
      <nav className="flex flex-wrap items-center gap-1 text-sm text-zinc-500" aria-label="Breadcrumb">
        <Link href="/" className="hover:text-zinc-900">Home</Link>
        <ChevronRight className="h-3.5 w-3.5" />
        <Link href="/products" className="hover:text-zinc-900">Products</Link>
        <ChevronRight className="h-3.5 w-3.5" />
        <span className="text-zinc-900">{product.name}</span>
      </nav>

      <div className="grid gap-8 lg:grid-cols-2">
        <div className="relative aspect-square overflow-hidden rounded-2xl border border-zinc-200 bg-zinc-100">
          {product.imageUrl ? (
            <Image
              src={product.imageUrl}
              alt={product.name}
              fill
              priority
              sizes="(max-width: 1024px) 100vw, 50vw"
              className="object-cover"
            />
          ) : (
            <div className="flex h-full items-center justify-center text-zinc-400">No image</div>
          )}
        </div>

        <div className="flex flex-col">
          <div className="flex flex-wrap items-center gap-2">
            <Link
              href={`/products?categoryId=${product.categoryId}`}
              className="text-xs font-semibold uppercase tracking-wide text-zinc-500 hover:text-zinc-900"
            >
              {product.categoryName}
            </Link>
            {product.featured ? <Badge variant="secondary">Featured</Badge> : null}
            {!inStock ? <Badge variant="danger">Out of stock</Badge> : null}
            {lowStock ? <Badge variant="warning">Low stock</Badge> : null}
          </div>

          <h1 className="mt-2 text-3xl font-bold tracking-tight sm:text-4xl">{product.name}</h1>
          <p className="mt-3 text-2xl font-semibold">{formatMoney(product.priceCents, product.currency)}</p>

          <Separator className="my-6" />

          <p className="text-base leading-relaxed text-zinc-600">{product.description || "No description provided."}</p>

          <dl className="mt-6 grid grid-cols-2 gap-4 text-sm">
            <div className="rounded-lg border border-zinc-200 p-3">
              <dt className="text-zinc-500">SKU</dt>
              <dd className="mt-1 font-medium">{product.sku}</dd>
            </div>
            <div className="rounded-lg border border-zinc-200 p-3">
              <dt className="text-zinc-500">Availability</dt>
              <dd className="mt-1 font-medium">
                {inStock ? `${product.stock} in stock` : "Currently unavailable"}
              </dd>
            </div>
          </dl>

          <div className="mt-8">
            <AddToCartButton productId={product.id} stock={product.stock} size="lg" showQuantity className="w-full sm:max-w-sm" />
          </div>

          <ul className="mt-8 space-y-3 text-sm text-zinc-600">
            <li className="flex items-center gap-2">
              <Truck className="h-4 w-4 text-zinc-900" /> Free shipping on orders over $100
            </li>
            <li className="flex items-center gap-2">
              <ShieldCheck className="h-4 w-4 text-zinc-900" /> Secure server-side checkout
            </li>
            <li className="flex items-center gap-2">
              <PackageCheck className="h-4 w-4 text-zinc-900" /> Track every order from your account
            </li>
          </ul>
        </div>
      </div>

      {related.length > 0 ? (
        <section>
          <SectionHeading title="You may also like" href={`/products?category=${product.categoryId}`} />
          <ProductGrid products={related} />
        </section>
      ) : null}
    </div>
  );
}
