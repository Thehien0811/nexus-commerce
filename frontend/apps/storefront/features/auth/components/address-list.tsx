"use client";

import * as React from "react";
import { MapPin, Pencil, Plus, Star, Trash2 } from "lucide-react";
import {
  Alert,
  Badge,
  Button,
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  Skeleton,
} from "@nexus/ui";
import { getErrorMessage, type Address, type AddressesResponse } from "@nexus/api-client";
import {
  useAddresses,
  useCreateAddress,
  useDeleteAddress,
  useSetDefaultAddress,
  useUpdateAddress,
} from "../hooks/use-account";
import { AddressForm } from "./address-form";

export function AddressList({ initialAddresses }: { initialAddresses?: AddressesResponse }) {
  const addressesQuery = useAddresses(initialAddresses);
  const createAddress = useCreateAddress();
  const updateAddress = useUpdateAddress();
  const deleteAddress = useDeleteAddress();
  const setDefaultAddress = useSetDefaultAddress();
  const [dialogOpen, setDialogOpen] = React.useState(false);
  const [editing, setEditing] = React.useState<Address | null>(null);
  const [error, setError] = React.useState<string | null>(null);

  const busy = deleteAddress.isPending || setDefaultAddress.isPending;

  function openCreate() {
    setEditing(null);
    setError(null);
    setDialogOpen(true);
  }

  function openEdit(address: Address) {
    setEditing(address);
    setError(null);
    setDialogOpen(true);
  }

  async function handleSubmit(input: Parameters<typeof createAddress.mutateAsync>[0]) {
    if (editing) {
      await updateAddress.mutateAsync({ id: editing.id, body: input });
    } else {
      await createAddress.mutateAsync(input);
    }
    setDialogOpen(false);
  }

  async function handleDelete(id: string) {
    if (!window.confirm("Remove this address?")) return;
    setError(null);
    try {
      await deleteAddress.mutateAsync(id);
    } catch (err) {
      setError(getErrorMessage(err, "Unable to delete the address"));
    }
  }

  async function handleSetDefault(id: string) {
    setError(null);
    try {
      await setDefaultAddress.mutateAsync(id);
    } catch (err) {
      setError(getErrorMessage(err, "Unable to update the default address"));
    }
  }

  const addresses = addressesQuery.data?.items ?? [];

  return (
    <Card>
      <CardHeader className="flex-row items-start justify-between gap-4 space-y-0">
        <div className="space-y-1.5">
          <CardTitle>Saved addresses</CardTitle>
          <CardDescription>Manage shipping addresses used at checkout.</CardDescription>
        </div>
        <Button size="sm" onClick={openCreate}>
          <Plus className="h-4 w-4" /> Add address
        </Button>
      </CardHeader>
      <CardContent className="space-y-4">
        {error ? <Alert variant="destructive">{error}</Alert> : null}
        {addressesQuery.isPending ? (
          <div className="grid gap-4 sm:grid-cols-2">
            {[0, 1].map((key) => (
              <Skeleton key={key} className="h-40 w-full rounded-xl" />
            ))}
          </div>
        ) : addressesQuery.isError ? (
          <Alert variant="destructive">{getErrorMessage(addressesQuery.error, "Unable to load your addresses")}</Alert>
        ) : addresses.length === 0 ? (
          <div className="flex flex-col items-center justify-center rounded-xl border border-dashed border-zinc-300 px-6 py-10 text-center">
            <MapPin className="h-6 w-6 text-zinc-400" />
            <p className="mt-3 font-medium">No addresses saved yet</p>
            <p className="mt-1 text-sm text-zinc-500">Add an address to speed up checkout.</p>
            <Button className="mt-4" size="sm" onClick={openCreate}>
              Add your first address
            </Button>
          </div>
        ) : (
          <div className="grid gap-4 sm:grid-cols-2">
            {addresses.map((address) => (
              <div key={address.id} className="flex flex-col justify-between rounded-xl border border-zinc-200 p-4">
                <div>
                  <div className="flex items-center gap-2">
                    <p className="font-semibold">{address.label || "Address"}</p>
                    {address.isDefault ? <Badge variant="success">Default</Badge> : null}
                  </div>
                  <p className="mt-2 text-sm font-medium">{address.fullName}</p>
                  <p className="text-sm text-zinc-600">
                    {address.line1}
                    {address.line2 ? `, ${address.line2}` : ""}
                  </p>
                  <p className="text-sm text-zinc-600">
                    {[address.city, address.state, address.postalCode].filter(Boolean).join(", ")}
                  </p>
                  <p className="text-sm text-zinc-600">{address.country}</p>
                  {address.phone ? <p className="mt-1 text-sm text-zinc-500">{address.phone}</p> : null}
                </div>
                <div className="mt-4 flex flex-wrap items-center gap-2">
                  <Button variant="outline" size="sm" onClick={() => openEdit(address)}>
                    <Pencil className="h-3.5 w-3.5" /> Edit
                  </Button>
                  {!address.isDefault ? (
                    <Button
                      variant="ghost"
                      size="sm"
                      disabled={busy}
                      onClick={() => handleSetDefault(address.id)}
                    >
                      <Star className="h-3.5 w-3.5" /> Make default
                    </Button>
                  ) : null}
                  <Button
                    variant="ghost"
                    size="sm"
                    disabled={busy}
                    onClick={() => handleDelete(address.id)}
                    className="text-red-600 hover:bg-red-50 hover:text-red-700"
                  >
                    <Trash2 className="h-3.5 w-3.5" /> Remove
                  </Button>
                </div>
              </div>
            ))}
          </div>
        )}
      </CardContent>

      <Dialog open={dialogOpen} onOpenChange={setDialogOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{editing ? "Edit address" : "New address"}</DialogTitle>
            <DialogDescription>Used for shipping during checkout.</DialogDescription>
          </DialogHeader>
          <AddressForm
            address={editing}
            onSubmit={handleSubmit}
            onCancel={() => setDialogOpen(false)}
            submitting={createAddress.isPending || updateAddress.isPending}
          />
        </DialogContent>
      </Dialog>
    </Card>
  );
}
