"use client";

import { Button, Card, CardContent, CardDescription, CardHeader, CardTitle } from "@nexus/ui";
import type { AddressesResponse, Profile } from "@nexus/api-client";
import Link from "next/link";
import { ProfileForm } from "./profile-form";
import { AddressList } from "./address-list";

export function AccountView({
  initialProfile,
  initialAddresses,
}: {
  initialProfile?: Profile;
  initialAddresses?: AddressesResponse;
}) {
  return (
    <div className="space-y-6">
      <div className="grid gap-6 lg:grid-cols-3">
        <Card className="lg:col-span-2">
          <CardHeader>
            <CardTitle>Profile</CardTitle>
            <CardDescription>Update your personal details.</CardDescription>
          </CardHeader>
          <CardContent>
            <ProfileForm initialProfile={initialProfile} />
          </CardContent>
        </Card>
        <Card className="h-fit">
          <CardHeader>
            <CardTitle>Quick links</CardTitle>
            <CardDescription>Jump to your orders and cart.</CardDescription>
          </CardHeader>
          <CardContent className="flex flex-col gap-2">
            <Button variant="outline" asChild className="justify-start">
              <Link href="/orders">View order history</Link>
            </Button>
            <Button variant="outline" asChild className="justify-start">
              <Link href="/cart">Open cart</Link>
            </Button>
            <Button variant="ghost" asChild className="justify-start">
              <Link href="/products">Continue shopping</Link>
            </Button>
          </CardContent>
        </Card>
      </div>
      <AddressList initialAddresses={initialAddresses} />
    </div>
  );
}
