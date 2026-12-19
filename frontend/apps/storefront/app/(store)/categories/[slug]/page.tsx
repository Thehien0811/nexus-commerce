import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import { ChevronRight } from "lucide-react";
import { getServerApi } from "@/lib/api";
import { ErrorState, PageHeader } from "@/components/common";
import { ProductsBrowser } from "@/features/products/components/products-browser";
import type { CategoriesResponse, Category, ProductsResponse } from "@nexus/api-client";

export async function generateMetadata({ params }: { params: Promise<{ slug: string }> }): Promise<Metadata> {
  const { slug } = await params;
  return { title: slug.replace(/-/g, " ").replace(/\b\w/g, (c) => c.toUpperCase()) };
}

export default async function CategoryDetailPage({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = await params;
  let category: Category | undefined;
  let products: ProductsResponse | undefined;
  let categories: CategoriesResponse | undefined;
  let failed = false;

  try {
    const { api } = await getServerApi();
    const [categoryRes, productsRes, categoriesRes] = await Promise.all([
      api.GET("/categories/{slug}", { params: { path: { slug } } }),
      api.GET("/products", { params: { query: { category: slug, page: 1, pageSize: 12 } } }),
      api.GET("/categories"),
    ]);
    category = categoryRes.data;
    products = productsRes.data;
    categories = categoriesRes.data;
    failed = !products || !categories;
  } catch {
    failed = true;
  }

  if (!category && !failed) notFound();

  if (failed || !category || !products || !categories) {
    return (
      <div className="container-page">
        <PageHeader title="Category" />
        <div className="mt-8">
          <ErrorState title="Could not load category" message="The catalog service is unavailable. Please try again shortly." />
        </div>
      </div>
    );
  }

  return (
    <div className="container-page space-y-6">
      <nav className="flex items-center gap-1 text-sm text-zinc-500" aria-label="Breadcrumb">
        <Link href="/" className="hover:text-zinc-900">Home</Link>
        <ChevronRight className="h-3.5 w-3.5" />
        <Link href="/categories" className="hover:text-zinc-900">Categories</Link>
        <ChevronRight className="h-3.5 w-3.5" />
        <span className="text-zinc-900">{category.name}</span>
      </nav>
      <PageHeader title={category.name} description={category.description} />
      <ProductsBrowser
        initialParams={{ category: slug, page: 1, pageSize: 12 }}
        initialData={products}
        categories={categories.items}
        fixedCategorySlug={slug}
      />
    </div>
  );
}
