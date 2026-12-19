import * as React from "react";
import Link from "next/link";
import { ShieldCheck } from "lucide-react";
import { requireAdmin } from "@/lib/api";
import { AdminNav } from "@/features/admin/components/admin-nav";

export default async function AdminLayout({ children }: { children: React.ReactNode }) {
  const user = await requireAdmin();
  return (
    <div className="min-h-screen bg-zinc-50">
      <header className="sticky top-0 z-40 border-b border-zinc-200 bg-white/95 backdrop-blur">
        <div className="container-page flex min-h-16 flex-wrap items-center gap-3 py-2">
          <Link href="/admin" className="flex shrink-0 items-center gap-2 font-bold tracking-tight">
            <span className="flex h-8 w-8 items-center justify-center rounded-lg bg-zinc-900 text-white">
              <ShieldCheck className="h-4 w-4" />
            </span>
            <span className="hidden sm:inline">Nexus Admin</span>
          </Link>
          <AdminNav user={user} />
        </div>
      </header>
      <main className="container-page py-8">{children}</main>
    </div>
  );
}
