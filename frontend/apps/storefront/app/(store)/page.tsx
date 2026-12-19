import Link from "next/link";
import Image from "next/image";
import type { Metadata } from "next";
import { ArrowRight, ShieldCheck, Sparkles, Truck } from "lucide-react";
import { Badge, Button } from "@nexus/ui";
import { getServerApi } from "@/lib/api";
import { SectionHeading, ErrorState, EmptyState } from "@/components/common";
import { ProductGrid } from "@/features/products/components/product-grid";
import type { CategoriesResponse, ProductsResponse } from "@nexus/api-client";

export const metadata: Metadata = {
  title: "Nexus Commerce — Considered everyday objects",
};

export default async function HomePage() {
  let featured: ProductsResponse | undefined;
  let categories: CategoriesResponse | undefined;
  let failed = false;
  try {
    const { api } = await getServerApi();
    const [productsRes, categoriesRes] = await Promise.all([
      api.GET("/products", { params: { query: { featured: true, pageSize: 8, sort: "featured" } } }),
      api.GET("/categories"),
    ]);
    featured = productsRes.data;
    categories = categoriesRes.data;
    failed = !featured || !categories;
  } catch {
    failed = true;
  }

  if (failed || !featured || !categories) {
    return (
      <div className="container-page">
        <ErrorState
          title="Storefront is taking a moment"
          message="We could not reach the catalog service. Make sure the API gateway and backend services are running."
        />
      </div>
    );
  }

  return (
    <div className="container-page space-y-16">
      <section className="relative overflow-hidden rounded-2xl bg-zinc-950 px-6 py-14 text-white sm:px-10 sm:py-20">
        <div className="absolute -right-20 -top-20 h-72 w-72 rounded-full bg-white/10 blur-3xl" />
        <div className="absolute -bottom-24 left-1/3 h-64 w-64 rounded-full bg-amber-400/20 blur-3xl" />
        <div className="relative max-w-2xl">
          <Badge variant="secondary" className="mb-4">
            <Sparkles className="mr-1 h-3 w-3" /> New season essentials
          </Badge>
          <h1 className="text-4xl font-bold tracking-tight sm:text-5xl">
            Considered objects for everyday life.
          </h1>
          <p className="mt-4 max-w-lg text-base text-zinc-300">
            Audio, apparel and home goods designed to last — curated by Nexus and delivered to your door.
          </p>
          <div className="mt-8 flex flex-wrap gap-3">
            <Button asChild size="lg" className="bg-white text-zinc-900 hover:bg-zinc-200">
              <Link href="/products">
                Shop all products <ArrowRight className="h-4 w-4" />
              </Link>
            </Button>
            <Button asChild size="lg" variant="outline" className="border-white/30 bg-transparent text-white hover:bg-white/10 hover:text-white">
              <Link href="/categories">Browse categories</Link>
            </Button>
          </div>
        </div>
      </section>

      <section className="grid gap-4 sm:grid-cols-3">
        {[
          { icon: Truck, title: "Free shipping over $100", text: "Fast, tracked delivery on qualifying orders." },
          { icon: ShieldCheck, title: "Secure checkout", text: "Payments are processed server-side with rotating sessions." },
          { icon: Sparkles, title: "Curated selection", text: "A tight catalog of products we actually use." },
        ].map((item) => (
          <div key={item.title} className="flex gap-3 rounded-xl border border-zinc-200 bg-white p-4">
            <div className="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-zinc-100">
              <item.icon className="h-5 w-5" />
            </div>
            <div>
              <p className="text-sm font-semibold">{item.title}</p>
              <p className="mt-0.5 text-sm text-zinc-500">{item.text}</p>
            </div>
          </div>
        ))}
      </section>

      <section>
        <SectionHeading title="Shop by category" href="/categories" />
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          {categories.items.map((category) => (
            <Link
              key={category.id}
              href={`/categories/${category.slug}`}
              className="group relative aspect-[4/3] overflow-hidden rounded-xl bg-zinc-200"
            >
              {category.imageUrl ? (
                <Image
                  src={category.imageUrl}
                  alt={category.name}
                  fill
                  sizes="(max-width: 640px) 100vw, 25vw"
                  className="object-cover transition-transform duration-300 group-hover:scale-105"
                />
              ) : null}
              <div className="absolute inset-0 bg-gradient-to-t from-black/70 via-black/10 to-transparent" />
              <div className="absolute inset-x-0 bottom-0 p-4 text-white">
                <p className="font-semibold">{category.name}</p>
                <p className="text-xs text-white/80">{category.productCount} products</p>
              </div>
            </Link>
          ))}
        </div>
      </section>

      <section>
        <SectionHeading title="Featured products" href="/products" />
        {featured.items.length === 0 ? (
          <EmptyState
            title="No featured products yet"
            description="Check back soon or browse the full catalog."
            actionLabel="Browse products"
            actionHref="/products"
          />
        ) : (
          <ProductGrid products={featured.items} />
        )}
      </section>
    </div>
  );
}
