import { z } from "zod";

export const loginSchema = z.object({
  email: z.string().trim().email("Enter a valid email address"),
  password: z.string().min(1, "Password is required"),
});

export type LoginValues = z.infer<typeof loginSchema>;

export const registerSchema = z
  .object({
    name: z.string().trim().min(2, "Name must be at least 2 characters").max(80, "Name is too long"),
    email: z.string().trim().email("Enter a valid email address"),
    password: z.string().min(8, "Password must be at least 8 characters").max(128),
    confirmPassword: z.string(),
  })
  .refine((data) => data.password === data.confirmPassword, {
    message: "Passwords do not match",
    path: ["confirmPassword"],
  });

export type RegisterValues = z.infer<typeof registerSchema>;

export const profileSchema = z.object({
  name: z.string().trim().min(2, "Name must be at least 2 characters").max(80, "Name is too long"),
  phone: z.string().trim().max(40, "Phone number is too long"),
});

export type ProfileValues = z.infer<typeof profileSchema>;

export const addressSchema = z.object({
  label: z.string().trim().max(40, "Label is too long"),
  fullName: z.string().trim().min(2, "Full name is required").max(120),
  phone: z.string().trim().max(40, "Phone number is too long"),
  line1: z.string().trim().min(3, "Street address is required").max(160),
  line2: z.string().trim().max(160, "Address line is too long"),
  city: z.string().trim().min(2, "City is required").max(80),
  state: z.string().trim().max(80),
  postalCode: z.string().trim().min(2, "Postal code is required").max(24),
  country: z.string().trim().min(2, "Country is required").max(80),
  isDefault: z.boolean(),
});

export type AddressValues = z.infer<typeof addressSchema>;
