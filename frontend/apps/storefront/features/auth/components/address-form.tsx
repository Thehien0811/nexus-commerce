"use client";

import * as React from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { Alert, Button, Input, Label } from "@nexus/ui";
import type { Address, AddressInput } from "@nexus/api-client";
import { addressSchema, type AddressValues } from "../schemas";
import { addressToValues, toAddressInput } from "../hooks/use-account";

export function AddressForm({
  address,
  onSubmit,
  onCancel,
  submitting = false,
  submitLabel = "Save address",
}: {
  address?: Address | null;
  onSubmit: (input: AddressInput) => Promise<void>;
  onCancel?: () => void;
  submitting?: boolean;
  submitLabel?: string;
}) {
  const [formError, setFormError] = React.useState<string | null>(null);
  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<AddressValues>({
    resolver: zodResolver(addressSchema),
    defaultValues: addressToValues(address ?? null),
  });

  const submit = handleSubmit(async (values) => {
    setFormError(null);
    try {
      await onSubmit(toAddressInput(values));
    } catch (err) {
      setFormError(err instanceof Error ? err.message : "Unable to save the address");
    }
  });

  return (
    <form onSubmit={submit} className="space-y-4" noValidate>
      {formError ? <Alert variant="destructive">{formError}</Alert> : null}
      <div className="grid gap-4 sm:grid-cols-2">
        <div className="space-y-1.5">
          <Label htmlFor="address-label">Label</Label>
          <Input id="address-label" placeholder="Home, Work…" {...register("label")} />
          {errors.label ? <p className="field-error">{errors.label.message}</p> : null}
        </div>
        <div className="space-y-1.5">
          <Label htmlFor="address-fullName">Full name</Label>
          <Input id="address-fullName" autoComplete="name" {...register("fullName")} />
          {errors.fullName ? <p className="field-error">{errors.fullName.message}</p> : null}
        </div>
      </div>
      <div className="grid gap-4 sm:grid-cols-2">
        <div className="space-y-1.5">
          <Label htmlFor="address-phone">Phone</Label>
          <Input id="address-phone" autoComplete="tel" {...register("phone")} />
          {errors.phone ? <p className="field-error">{errors.phone.message}</p> : null}
        </div>
        <div className="space-y-1.5">
          <Label htmlFor="address-line1">Address line 1</Label>
          <Input id="address-line1" autoComplete="address-line1" {...register("line1")} />
          {errors.line1 ? <p className="field-error">{errors.line1.message}</p> : null}
        </div>
      </div>
      <div className="space-y-1.5">
        <Label htmlFor="address-line2">Address line 2</Label>
        <Input id="address-line2" autoComplete="address-line2" placeholder="Apartment, suite…" {...register("line2")} />
        {errors.line2 ? <p className="field-error">{errors.line2.message}</p> : null}
      </div>
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <div className="space-y-1.5">
          <Label htmlFor="address-city">City</Label>
          <Input id="address-city" autoComplete="address-level2" {...register("city")} />
          {errors.city ? <p className="field-error">{errors.city.message}</p> : null}
        </div>
        <div className="space-y-1.5">
          <Label htmlFor="address-state">State</Label>
          <Input id="address-state" autoComplete="address-level1" {...register("state")} />
          {errors.state ? <p className="field-error">{errors.state.message}</p> : null}
        </div>
        <div className="space-y-1.5">
          <Label htmlFor="address-postalCode">Postal code</Label>
          <Input id="address-postalCode" autoComplete="postal-code" {...register("postalCode")} />
          {errors.postalCode ? <p className="field-error">{errors.postalCode.message}</p> : null}
        </div>
        <div className="space-y-1.5">
          <Label htmlFor="address-country">Country</Label>
          <Input id="address-country" autoComplete="country-name" {...register("country")} />
          {errors.country ? <p className="field-error">{errors.country.message}</p> : null}
        </div>
      </div>
      <label className="flex items-center gap-2 text-sm text-zinc-700">
        <input type="checkbox" className="h-4 w-4 rounded border-zinc-300" {...register("isDefault")} />
        Set as my default shipping address
      </label>
      <div className="flex justify-end gap-2">
        {onCancel ? (
          <Button type="button" variant="ghost" onClick={onCancel}>
            Cancel
          </Button>
        ) : null}
        <Button type="submit" disabled={submitting}>
          {submitting ? "Saving…" : submitLabel}
        </Button>
      </div>
    </form>
  );
}
