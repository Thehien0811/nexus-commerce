import * as React from "react";
import Link from "next/link";
import { ShoppingBag } from "lucide-react";

export default function AuthLayout({ children }: { children: React.ReactNode }) {
  return (
    <div className="flex min-h-screen flex-col items-center justify-center bg-zinc-50 px-4 py-12">
      <Link href="/" className="mb-8 flex items-center gap-2 text-xl font-bold tracking-tight">
        <span className="flex h-9 w-9 items-center justify-center rounded-lg bg-zinc-900 text-white">
          <ShoppingBag className="h-4 w-4" />
        </span>
        Nexus Commerce
      </Link>
      <div className="w-full max-w-md">{children}</div>
      <Link href="/" className="mt-6 text-sm text-zinc-500 underline-offset-4 hover:text-zinc-900 hover:underline">
        ← Back to store
      </Link>
    </div>
  );
}
