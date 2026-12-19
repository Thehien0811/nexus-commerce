"use client";

import * as React from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import {
  ChevronDown,
  LayoutDashboard,
  LogOut,
  Package,
  Search,
  ShoppingBag,
  User as UserIcon,
} from "lucide-react";
import { Badge, Button } from "@nexus/ui";
import { useLogout, useSession } from "@/features/auth/hooks/use-auth";
import { useCart } from "@/features/cart/hooks/use-cart";

const NAV_LINKS = [
  { href: "/", label: "Home" },
  { href: "/products", label: "Products" },
  { href: "/categories", label: "Categories" },
];

export function SiteHeader() {
  const router = useRouter();
  const { user } = useSession();
  const logout = useLogout();
  const { data: cart } = useCart();
  const [menuOpen, setMenuOpen] = React.useState(false);
  const menuRef = React.useRef<HTMLDivElement>(null);

  React.useEffect(() => {
    function onClick(event: MouseEvent) {
      if (menuRef.current && !menuRef.current.contains(event.target as Node)) setMenuOpen(false);
    }
    document.addEventListener("mousedown", onClick);
    return () => document.removeEventListener("mousedown", onClick);
  }, []);

  async function handleLogout() {
    await logout.mutateAsync();
    setMenuOpen(false);
    router.push("/");
    router.refresh();
  }

  const itemCount = cart?.itemCount ?? 0;

  return (
    <header className="sticky top-0 z-40 border-b border-zinc-200 bg-white/95 backdrop-blur">
      <div className="container-page">
        <div className="flex h-16 items-center gap-4">
          <Link href="/" className="flex items-center gap-2 text-lg font-bold tracking-tight">
            <span className="flex h-8 w-8 items-center justify-center rounded-lg bg-zinc-900 text-white">
              <ShoppingBag className="h-4 w-4" />
            </span>
            <span>Nexus</span>
          </Link>

          <nav className="hidden items-center gap-1 md:flex" aria-label="Main navigation">
            {NAV_LINKS.map((link) => (
              <Link
                key={link.href}
                href={link.href}
                className="rounded-md px-3 py-2 text-sm font-medium text-zinc-600 transition-colors hover:bg-zinc-100 hover:text-zinc-900"
              >
                {link.label}
              </Link>
            ))}
          </nav>

          <form action="/products" className="relative ml-auto hidden max-w-sm flex-1 sm:block">
            <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-zinc-400" />
            <input
              type="search"
              name="query"
              placeholder="Search products…"
              aria-label="Search products"
              className="h-10 w-full rounded-lg border border-zinc-200 bg-zinc-50 pl-9 pr-3 text-sm outline-none transition focus:border-zinc-400 focus:bg-white focus:ring-2 focus:ring-zinc-200"
            />
          </form>

          <div className="ml-auto flex items-center gap-2 sm:ml-0">
            <Link
              href="/cart"
              aria-label={`Cart with ${itemCount} items`}
              className="relative inline-flex h-10 w-10 items-center justify-center rounded-lg border border-zinc-200 text-zinc-700 transition hover:bg-zinc-100"
            >
              <ShoppingBag className="h-4 w-4" />
              {itemCount > 0 ? (
                <Badge className="absolute -right-1.5 -top-1.5 h-5 min-w-5 justify-center px-1 text-[10px]">{itemCount}</Badge>
              ) : null}
            </Link>

            {user ? (
              <div className="relative" ref={menuRef}>
                <Button variant="outline" size="sm" onClick={() => setMenuOpen((open) => !open)} aria-expanded={menuOpen}>
                  <UserIcon className="h-4 w-4" />
                  <span className="hidden max-w-24 truncate sm:inline">{user.name}</span>
                  <ChevronDown className="h-3 w-3" />
                </Button>
                {menuOpen ? (
                  <div className="absolute right-0 mt-2 w-52 overflow-hidden rounded-xl border border-zinc-200 bg-white py-1 shadow-lg">
                    <Link
                      href="/account"
                      onClick={() => setMenuOpen(false)}
                      className="flex items-center gap-2 px-3 py-2 text-sm hover:bg-zinc-50"
                    >
                      <UserIcon className="h-4 w-4" /> Account
                    </Link>
                    <Link
                      href="/orders"
                      onClick={() => setMenuOpen(false)}
                      className="flex items-center gap-2 px-3 py-2 text-sm hover:bg-zinc-50"
                    >
                      <Package className="h-4 w-4" /> Orders
                    </Link>
                    {user.role === "admin" ? (
                      <Link
                        href="/admin"
                        onClick={() => setMenuOpen(false)}
                        className="flex items-center gap-2 px-3 py-2 text-sm hover:bg-zinc-50"
                      >
                        <LayoutDashboard className="h-4 w-4" /> Admin
                      </Link>
                    ) : null}
                    <button
                      type="button"
                      onClick={handleLogout}
                      disabled={logout.isPending}
                      className="flex w-full items-center gap-2 px-3 py-2 text-left text-sm text-red-600 hover:bg-red-50"
                    >
                      <LogOut className="h-4 w-4" /> {logout.isPending ? "Signing out…" : "Sign out"}
                    </button>
                  </div>
                ) : null}
              </div>
            ) : (
              <div className="flex items-center gap-2">
                <Button variant="ghost" size="sm" asChild className="hidden sm:inline-flex">
                  <Link href="/login">Sign in</Link>
                </Button>
                <Button size="sm" asChild>
                  <Link href="/register">Get started</Link>
                </Button>
              </div>
            )}
          </div>
        </div>

        <div className="flex items-center gap-1 overflow-x-auto pb-2 md:hidden">
          {NAV_LINKS.map((link) => (
            <Link
              key={link.href}
              href={link.href}
              className="whitespace-nowrap rounded-md px-3 py-1.5 text-sm font-medium text-zinc-600 hover:bg-zinc-100 hover:text-zinc-900"
            >
              {link.label}
            </Link>
          ))}
          <Link href="/login" className="whitespace-nowrap rounded-md px-3 py-1.5 text-sm font-medium text-zinc-600">
            Sign in
          </Link>
        </div>
      </div>
    </header>
  );
}
