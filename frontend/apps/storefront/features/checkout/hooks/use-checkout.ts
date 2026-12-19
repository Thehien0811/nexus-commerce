"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { getErrorMessage, type Cart, type CreateOrderRequest, type Order } from "@nexus/api-client";
import { browserApi } from "@/lib/client";
import { cartKeys } from "@/features/cart/hooks/use-cart";

export function useCreateOrder() {
  const queryClient = useQueryClient();
  return useMutation<Order, Error, CreateOrderRequest>({
    mutationFn: async (input) => {
      const { data, error, response } = await browserApi.POST("/orders", { body: input });
      if (!response.ok || !data) {
        throw new Error(getErrorMessage(error, "Unable to place your order"));
      }
      return data;
    },
    onSuccess: () => {
      queryClient.setQueryData<Cart>(cartKeys.all, (old) =>
        old ? { ...old, items: [], subtotalCents: 0, itemCount: 0 } : old,
      );
      void queryClient.invalidateQueries({ queryKey: cartKeys.all });
      void queryClient.invalidateQueries({ queryKey: ["orders"] });
      void queryClient.invalidateQueries({ queryKey: ["admin"] });
    },
  });
}
