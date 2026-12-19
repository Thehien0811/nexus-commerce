import type { Metadata } from "next";
import * as React from "react";
import "./globals.css";
import { getSession } from "@/lib/api";
import { Providers } from "./providers";

export const metadata: Metadata = {
  title: {
    default: "Nexus Commerce",
    template: "%s | Nexus Commerce",
  },
  description: "Modern commerce for considered everyday objects.",
};

export default async function RootLayout({ children }: { children: React.ReactNode }) {
  const user = await getSession();
  return (
    <html lang="en">
      <body>
        <Providers initialUser={user}>{children}</Providers>
      </body>
    </html>
  );
}
