import * as React from "react";
import { cn } from "../lib/utils";

function Skeleton({ className, ...props }: React.HTMLAttributes<HTMLDivElement>) {
  return <div className={cn("animate-pulse rounded-md bg-zinc-200", className)} {...props} />;
}

function Separator({ className, ...props }: React.HTMLAttributes<HTMLDivElement>) {
  return <div role="separator" className={cn("h-px w-full bg-zinc-200", className)} {...props} />;
}

function Alert({
  className,
  variant = "default",
  ...props
}: React.HTMLAttributes<HTMLDivElement> & { variant?: "default" | "destructive" | "success" | "warning" }) {
  const styles = {
    default: "border-zinc-200 bg-zinc-50 text-zinc-900",
    destructive: "border-red-200 bg-red-50 text-red-800",
    success: "border-emerald-200 bg-emerald-50 text-emerald-800",
    warning: "border-amber-200 bg-amber-50 text-amber-800",
  }[variant];
  return <div role="alert" className={cn("rounded-lg border px-4 py-3 text-sm", styles, className)} {...props} />;
}

export { Skeleton, Separator, Alert };
