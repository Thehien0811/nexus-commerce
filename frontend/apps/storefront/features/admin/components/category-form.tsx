"use client";

import * as React from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { Alert, Button, Input, Label, Textarea } from "@nexus/ui";
import type { Category } from "@nexus/api-client";
import { slugify } from "@/lib/format";
import { categoryFormSchema, type CategoryFormValues } from "../schemas";

export function CategoryForm({
  category,
  onSubmit,
  onCancel,
  submitting = false,
}: {
  category?: Category | null;
  onSubmit: (values: CategoryFormValues) => Promise<void>;
  onCancel: () => void;
  submitting?: boolean;
}) {
  const [formError, setFormError] = React.useState<string | null>(null);
  const {
    register,
    handleSubmit,
    setValue,
    formState: { errors },
  } = useForm<CategoryFormValues>({
    resolver: zodResolver(categoryFormSchema),
    defaultValues: {
      name: category?.name ?? "",
      slug: category?.slug ?? "",
      description: category?.description ?? "",
      imageUrl: category?.imageUrl ?? "",
    },
  });

  const submit = handleSubmit(async (values) => {
    setFormError(null);
    try {
      await onSubmit(values);
    } catch (err) {
      setFormError(err instanceof Error ? err.message : "Unable to save the category");
    }
  });

  return (
    <form onSubmit={submit} className="space-y-4" noValidate>
      {formError ? <Alert variant="destructive">{formError}</Alert> : null}
      <div className="grid gap-4 sm:grid-cols-2">
        <div className="space-y-1.5">
          <Label htmlFor="category-name">Name</Label>
          <Input
            id="category-name"
            {...register("name", {
              onBlur: (event) => {
                if (!category) setValue("slug", slugify(event.target.value), { shouldValidate: true });
              },
            })}
          />
          {errors.name ? <p className="field-error">{errors.name.message}</p> : null}
        </div>
        <div className="space-y-1.5">
          <Label htmlFor="category-slug">Slug</Label>
          <Input id="category-slug" placeholder="home-living" {...register("slug")} />
          {errors.slug ? <p className="field-error">{errors.slug.message}</p> : null}
        </div>
      </div>
      <div className="space-y-1.5">
        <Label htmlFor="category-image">Image URL</Label>
        <Input id="category-image" placeholder="https://…" {...register("imageUrl")} />
        {errors.imageUrl ? <p className="field-error">{errors.imageUrl.message}</p> : null}
      </div>
      <div className="space-y-1.5">
        <Label htmlFor="category-description">Description</Label>
        <Textarea id="category-description" rows={3} {...register("description")} />
        {errors.description ? <p className="field-error">{errors.description.message}</p> : null}
      </div>
      <div className="flex justify-end gap-2 pt-1">
        <Button type="button" variant="ghost" onClick={onCancel}>
          Cancel
        </Button>
        <Button type="submit" disabled={submitting}>
          {submitting ? "Saving…" : category ? "Save changes" : "Create category"}
        </Button>
      </div>
    </form>
  );
}
