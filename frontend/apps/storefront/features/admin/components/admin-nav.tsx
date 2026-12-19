"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import {
  FolderTree,
  LayoutDashboard,
  LogOut,
  Package,
  ShoppingCart,
  Store,
  Warehouse,
} from "lucide-react";
import { Button } from "@nexus/ui";
import type { User } from "@nexus/api-client";
import { useLogout } from "@/features/auth/hooks/use-auth";

const LINKS = [
  { href: "/admin", label: "Dashboard", icon: LayoutDashboard, exact: true },
  { href: "/admin/products", label: "Products", icon: Package, exact: false },
  { href: "/admin/categories", label: "Categories", icon: FolderTree, exact: false },
  { href: "/admin/inventory", label: "Inventory", icon: Warehouse, exact: false },
  { href: "/admin/orders", label: "Orders", icon: ShoppingCart, exact: false },
];

export function AdminNav({ user }: { user: User }) {
  const pathname = usePathname();
  const router = useRouter();
  const logout = useLogout();

  async function handleLogout() {
    await logout.mutateAsync();
    router.push("/");
    router.refresh();
  }

  return (
    <div className="flex flex-1 flex-wrap items-center justify-between gap-2">
      <nav className="flex flex-wrap items-center gap-1" aria-label="Admin navigation">
        {LINKS.map((link) => {
          const active = link.exact ? pathname === link.href : pathname.startsWith(link.href);
          const Icon = link.icon;
          return (
            <Link
              key={link.href}
              href={link.href}
              className={`inline-flex items-center gap-1.5 rounded-md px-3 py-2 text-sm font-medium transition-colors ${
                active ? "bg-zinc-900 text-white" : "text-zinc-600 hover:bg-zinc-100 hover:text-zinc-900"
              }`}
            >
              <Icon className="h-4 w-4" />
              <span className="hidden sm:inline">{link.label}</span>
            </Link>
          );
        })}
      </nav>
      <div className="flex items-center gap-2">
        <span className="hidden text-xs text-zinc-500 md:inline">{user.email}</span>
        <Button variant="ghost" size="sm" asChild>
          <Link href="/">
            <Store className="h-4 w-4" /> <span className="hidden sm:inline">Storefront</span>
          </Link>
        </Button>
        <Button variant="outline" size="sm" onClick={handleLogout} disabled={logout.isPending}>
          <LogOut className="h-4 w-4" /> <span className="hidden sm:inline">Sign out</span>
        </Button>
      </div>
    </div>
  );
}
