import { z } from "zod";

export const checkoutSchema = z.object({
  addressId: z.string().min(1, "Select a shipping address"),
  paymentMethod: z.enum(["card", "wallet", "cod"], {
    errorMap: () => ({ message: "Select a payment method" }),
  }),
});

export type CheckoutValues = z.infer<typeof checkoutSchema>;
