import type { Metadata } from "next";
import Link from "next/link";
import Image from "next/image";
import { getServerApi } from "@/lib/api";
import { EmptyState, ErrorState, PageHeader } from "@/components/common";
import type { CategoriesResponse } from "@nexus/api-client";

export const metadata: Metadata = { title: "Categories" };

export default async function CategoriesPage() {
  let data: CategoriesResponse | undefined;
  let failed = false;
  try {
    const { api } = await getServerApi();
    const res = await api.GET("/categories");
    data = res.data;
    failed = !data;
  } catch {
    failed = true;
  }

  if (failed || !data) {
    return (
      <div className="container-page">
        <PageHeader title="Categories" />
        <div className="mt-8">
          <ErrorState title="Could not load categories" message="Please try again in a moment." />
        </div>
      </div>
    );
  }

  return (
    <div className="container-page space-y-8">
      <PageHeader title="Browse categories" description="Find exactly what you need across our curated collections." />
      {data.items.length === 0 ? (
        <EmptyState title="No categories yet" description="Categories will appear here once the catalog is populated." />
      ) : (
        <div className="grid gap-6 sm:grid-cols-2 lg:grid-cols-3">
          {data.items.map((category) => (
            <Link
              key={category.id}
              href={`/categories/${category.slug}`}
              className="group overflow-hidden rounded-xl border border-zinc-200 bg-white transition-shadow hover:shadow-md"
            >
              <div className="relative aspect-[16/10] overflow-hidden bg-zinc-100">
                {category.imageUrl ? (
                  <Image
                    src={category.imageUrl}
                    alt={category.name}
                    fill
                    sizes="(max-width: 640px) 100vw, 33vw"
                    className="object-cover transition-transform duration-300 group-hover:scale-105"
                  />
                ) : null}
              </div>
              <div className="p-5">
                <div className="flex items-center justify-between gap-2">
                  <h2 className="text-lg font-semibold">{category.name}</h2>
                  <span className="text-xs font-medium text-zinc-400">{category.productCount} products</span>
                </div>
                <p className="mt-2 line-clamp-2 text-sm text-zinc-500">{category.description || "Explore the collection."}</p>
              </div>
            </Link>
          ))}
        </div>
      )}
    </div>
  );
}
