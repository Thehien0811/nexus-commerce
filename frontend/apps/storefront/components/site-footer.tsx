import Link from "next/link";
import { ShoppingBag } from "lucide-react";

export function SiteFooter() {
  return (
    <footer className="mt-16 border-t border-zinc-200 bg-zinc-50">
      <div className="container-page grid gap-8 py-10 sm:grid-cols-2 lg:grid-cols-4">
        <div>
          <div className="flex items-center gap-2 font-bold">
            <span className="flex h-8 w-8 items-center justify-center rounded-lg bg-zinc-900 text-white">
              <ShoppingBag className="h-4 w-4" />
            </span>
            Nexus Commerce
          </div>
          <p className="mt-3 max-w-xs text-sm text-zinc-500">
            A full-stack microservices storefront built with Next.js, Go, gRPC and Kubernetes.
          </p>
        </div>
        <div>
          <p className="text-sm font-semibold">Shop</p>
          <ul className="mt-3 space-y-2 text-sm text-zinc-500">
            <li><Link href="/products" className="hover:text-zinc-900">All products</Link></li>
            <li><Link href="/categories" className="hover:text-zinc-900">Categories</Link></li>
            <li><Link href="/cart" className="hover:text-zinc-900">Cart</Link></li>
          </ul>
        </div>
        <div>
          <p className="text-sm font-semibold">Account</p>
          <ul className="mt-3 space-y-2 text-sm text-zinc-500">
            <li><Link href="/account" className="hover:text-zinc-900">Profile & addresses</Link></li>
            <li><Link href="/orders" className="hover:text-zinc-900">Order history</Link></li>
            <li><Link href="/admin" className="hover:text-zinc-900">Admin</Link></li>
          </ul>
        </div>
        <div>
          <p className="text-sm font-semibold">Platform</p>
          <ul className="mt-3 space-y-2 text-sm text-zinc-500">
            <li>API Gateway + REST</li>
            <li>gRPC microservices</li>
            <li>PostgreSQL · Redis · NATS</li>
          </ul>
        </div>
      </div>
      <div className="border-t border-zinc-200 py-4 text-center text-xs text-zinc-400">
        © {new Date().getFullYear()} Nexus Commerce. Demo storefront.
      </div>
    </footer>
  );
}
