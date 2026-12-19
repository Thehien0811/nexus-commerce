"use client";

import * as React from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { Alert, Button, Input, Label } from "@nexus/ui";
import { getErrorMessage, type Profile } from "@nexus/api-client";
import { profileSchema, type ProfileValues } from "../schemas";
import { useProfile, useUpdateProfile } from "../hooks/use-account";

export function ProfileForm({ initialProfile }: { initialProfile?: Profile }) {
  const profileQuery = useProfile(initialProfile);
  const updateProfile = useUpdateProfile();
  const [formError, setFormError] = React.useState<string | null>(null);
  const [saved, setSaved] = React.useState(false);
  const profile = profileQuery.data;

  const {
    register,
    handleSubmit,
    reset,
    formState: { errors },
  } = useForm<ProfileValues>({
    resolver: zodResolver(profileSchema),
    defaultValues: {
      name: profile?.name ?? "",
      phone: profile?.phone ?? "",
    },
  });

  React.useEffect(() => {
    if (profile) reset({ name: profile.name, phone: profile.phone ?? "" });
  }, [profile, reset]);

  const onSubmit = handleSubmit(async (values) => {
    setFormError(null);
    setSaved(false);
    try {
      await updateProfile.mutateAsync({ name: values.name, phone: values.phone });
      setSaved(true);
    } catch (err) {
      setFormError(getErrorMessage(err, "Unable to update your profile"));
    }
  });

  return (
    <form onSubmit={onSubmit} className="space-y-4" noValidate>
      {formError ? <Alert variant="destructive">{formError}</Alert> : null}
      {saved ? <Alert variant="success">Profile updated.</Alert> : null}
      <div className="grid gap-4 sm:grid-cols-2">
        <div className="space-y-1.5">
          <Label htmlFor="profile-name">Full name</Label>
          <Input id="profile-name" autoComplete="name" {...register("name")} />
          {errors.name ? <p className="field-error">{errors.name.message}</p> : null}
        </div>
        <div className="space-y-1.5">
          <Label htmlFor="profile-phone">Phone</Label>
          <Input id="profile-phone" autoComplete="tel" placeholder="+1 555 0100" {...register("phone")} />
          {errors.phone ? <p className="field-error">{errors.phone.message}</p> : null}
        </div>
      </div>
      <div className="space-y-1.5">
        <Label htmlFor="profile-email">Email</Label>
        <Input id="profile-email" value={profile?.email ?? ""} disabled readOnly />
        <p className="text-xs text-zinc-500">Your email address is used for sign in and order updates.</p>
      </div>
      <Button type="submit" disabled={updateProfile.isPending}>
        {updateProfile.isPending ? "Saving…" : "Save profile"}
      </Button>
    </form>
  );
}
