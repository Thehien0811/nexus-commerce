import type { Metadata } from "next";
import { requireUser, getServerApi } from "@/lib/api";
import { PageHeader } from "@/components/common";
import { AccountView } from "@/features/auth/components/account-view";
import type { AddressesResponse, Profile } from "@nexus/api-client";

export const metadata: Metadata = { title: "Account" };

export default async function AccountPage() {
  const user = await requireUser("/account");

  let profile: Profile | undefined;
  let addresses: AddressesResponse | undefined;
  try {
    const { api } = await getServerApi();
    const [profileRes, addressesRes] = await Promise.all([
      api.GET("/users/me"),
      api.GET("/users/me/addresses"),
    ]);
    profile = profileRes.data;
    addresses = addressesRes.data;
  } catch {
    profile = undefined;
    addresses = undefined;
  }

  return (
    <div className="container-page space-y-6">
      <PageHeader title="Your account" description={`Signed in as ${user.email}`} />
      <AccountView initialProfile={profile} initialAddresses={addresses} />
    </div>
  );
}
