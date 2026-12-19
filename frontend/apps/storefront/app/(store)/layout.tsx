import * as React from "react";
import { StoreShell } from "@/components/store-shell";

export default function StoreLayout({ children }: { children: React.ReactNode }) {
  return <StoreShell>{children}</StoreShell>;
}
