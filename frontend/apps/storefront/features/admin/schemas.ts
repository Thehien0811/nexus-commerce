import { z } from "zod";

export const productFormSchema = z.object({
  name: z.string().trim().min(2, "Name is required").max(160),
  slug: z
    .string()
    .trim()
    .min(2, "Slug is required")
    .max(160)
    .regex(/^[a-z0-9]+(?:-[a-z0-9]+)*$/, "Use lowercase letters, numbers and hyphens"),
  sku: z.string().trim().min(2, "SKU is required").max(64),
  categoryId: z.string().min(1, "Select a category"),
  description: z.string().trim().max(4000),
  imageUrl: z.string().trim().max(500),
  price: z
    .string()
    .trim()
    .min(1, "Price is required")
    .refine((value) => Number.isFinite(Number(value)) && Number(value) > 0, "Enter a valid price"),
  currency: z.string().trim().min(3, "Currency is required").max(3, "Use a 3-letter code"),
  featured: z.boolean(),
  initialStock: z
    .string()
    .trim()
    .refine((value) => value === "" || (/^\d+$/.test(value) && Number(value) >= 0), "Enter a whole number"),
  lowStockThreshold: z
    .string()
    .trim()
    .refine((value) => value === "" || (/^\d+$/.test(value) && Number(value) >= 1), "Enter a number of at least 1"),
});

export type ProductFormValues = z.infer<typeof productFormSchema>;

export const categoryFormSchema = z.object({
  name: z.string().trim().min(2, "Name is required").max(120),
  slug: z
    .string()
    .trim()
    .min(2, "Slug is required")
    .max(120)
    .regex(/^[a-z0-9]+(?:-[a-z0-9]+)*$/, "Use lowercase letters, numbers and hyphens"),
  description: z.string().trim().max(2000),
  imageUrl: z.string().trim().max(500),
});

export type CategoryFormValues = z.infer<typeof categoryFormSchema>;

export const inventoryFormSchema = z.object({
  quantity: z
    .string()
    .trim()
    .regex(/^\d+$/, "Enter a whole number")
    .refine((value) => Number(value) >= 0, "Quantity must be zero or more"),
  lowStockThreshold: z
    .string()
    .trim()
    .regex(/^\d+$/, "Enter a whole number")
    .refine((value) => Number(value) >= 1, "Threshold must be at least 1"),
});

export type InventoryFormValues = z.infer<typeof inventoryFormSchema>;
