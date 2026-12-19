"use client";

import * as React from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { Alert, Button, Input, Label, Select, Textarea } from "@nexus/ui";
import type { Category, Product } from "@nexus/api-client";
import { productFormSchema, type ProductFormValues } from "../schemas";

function toDefaults(product: Product | null | undefined): ProductFormValues {
  return {
    name: product?.name ?? "",
    slug: product?.slug ?? "",
    sku: product?.sku ?? "",
    categoryId: product?.categoryId ?? "",
    description: product?.description ?? "",
    imageUrl: product?.imageUrl ?? "",
    price: product ? (product.priceCents / 100).toFixed(2) : "",
    currency: product?.currency ?? "USD",
    featured: product?.featured ?? false,
    initialStock: "0",
    lowStockThreshold: "5",
  };
}

export function ProductForm({
  product,
  categories,
  onSubmit,
  onCancel,
  submitting = false,
}: {
  product?: Product | null;
  categories: Category[];
  onSubmit: (values: ProductFormValues) => Promise<void>;
  onCancel: () => void;
  submitting?: boolean;
}) {
  const [formError, setFormError] = React.useState<string | null>(null);
  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<ProductFormValues>({
    resolver: zodResolver(productFormSchema),
    defaultValues: toDefaults(product),
  });

  const submit = handleSubmit(async (values) => {
    setFormError(null);
    try {
      await onSubmit(values);
    } catch (err) {
      setFormError(err instanceof Error ? err.message : "Unable to save the product");
    }
  });

  return (
    <form onSubmit={submit} className="space-y-4" noValidate>
      {formError ? <Alert variant="destructive">{formError}</Alert> : null}
      <div className="grid gap-4 sm:grid-cols-2">
        <div className="space-y-1.5">
          <Label htmlFor="product-name">Name</Label>
          <Input id="product-name" {...register("name")} />
          {errors.name ? <p className="field-error">{errors.name.message}</p> : null}
        </div>
        <div className="space-y-1.5">
          <Label htmlFor="product-slug">Slug</Label>
          <Input id="product-slug" placeholder="my-product" {...register("slug")} />
          {errors.slug ? <p className="field-error">{errors.slug.message}</p> : null}
        </div>
      </div>
      <div className="grid gap-4 sm:grid-cols-2">
        <div className="space-y-1.5">
          <Label htmlFor="product-sku">SKU</Label>
          <Input id="product-sku" placeholder="NEX-0001" {...register("sku")} />
          {errors.sku ? <p className="field-error">{errors.sku.message}</p> : null}
        </div>
        <div className="space-y-1.5">
          <Label htmlFor="product-category">Category</Label>
          <Select id="product-category" {...register("categoryId")}>
            <option value="">Select a category</option>
            {categories.map((category) => (
              <option key={category.id} value={category.id}>
                {category.name}
              </option>
            ))}
          </Select>
          {errors.categoryId ? <p className="field-error">{errors.categoryId.message}</p> : null}
        </div>
      </div>
      <div className="grid gap-4 sm:grid-cols-3">
        <div className="space-y-1.5">
          <Label htmlFor="product-price">Price</Label>
          <Input id="product-price" inputMode="decimal" placeholder="49.00" {...register("price")} />
          {errors.price ? <p className="field-error">{errors.price.message}</p> : null}
        </div>
        <div className="space-y-1.5">
          <Label htmlFor="product-currency">Currency</Label>
          <Input id="product-currency" maxLength={3} {...register("currency")} />
          {errors.currency ? <p className="field-error">{errors.currency.message}</p> : null}
        </div>
        <div className="space-y-1.5">
          <Label htmlFor="product-image">Image URL</Label>
          <Input id="product-image" placeholder="https://…" {...register("imageUrl")} />
          {errors.imageUrl ? <p className="field-error">{errors.imageUrl.message}</p> : null}
        </div>
      </div>
      <div className="space-y-1.5">
        <Label htmlFor="product-description">Description</Label>
        <Textarea id="product-description" rows={3} {...register("description")} />
        {errors.description ? <p className="field-error">{errors.description.message}</p> : null}
      </div>
      {!product ? (
        <div className="grid gap-4 sm:grid-cols-2">
          <div className="space-y-1.5">
            <Label htmlFor="product-initialStock">Initial stock</Label>
            <Input id="product-initialStock" type="number" min={0} {...register("initialStock")} />
            {errors.initialStock ? <p className="field-error">{errors.initialStock.message}</p> : null}
          </div>
          <div className="space-y-1.5">
            <Label htmlFor="product-threshold">Low stock threshold</Label>
            <Input id="product-threshold" type="number" min={1} {...register("lowStockThreshold")} />
            {errors.lowStockThreshold ? <p className="field-error">{errors.lowStockThreshold.message}</p> : null}
          </div>
        </div>
      ) : null}
      <label className="flex items-center gap-2 text-sm text-zinc-700">
        <input type="checkbox" className="h-4 w-4 rounded border-zinc-300" {...register("featured")} />
        Feature this product on the storefront
      </label>
      <div className="flex justify-end gap-2 pt-1">
        <Button type="button" variant="ghost" onClick={onCancel}>
          Cancel
        </Button>
        <Button type="submit" disabled={submitting}>
          {submitting ? "Saving…" : product ? "Save changes" : "Create product"}
        </Button>
      </div>
    </form>
  );
}
