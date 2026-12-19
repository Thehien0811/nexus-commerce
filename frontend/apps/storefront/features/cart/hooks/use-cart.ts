"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { getErrorMessage, type Cart } from "@nexus/api-client";
import { browserApi } from "@/lib/client";

export const cartKeys = {
  all: ["cart"] as const,
};

function assertData<T>(data: T | undefined, error: unknown, response: Response): T {
  if (!response.ok || data === undefined) {
    throw new Error(getErrorMessage(error, "Unable to update your cart"));
  }
  return data;
}

export function useCart(initialData?: Cart) {
  return useQuery<Cart>({
    queryKey: cartKeys.all,
    queryFn: async () => {
      const { data, error, response } = await browserApi.GET("/cart");
      if (!response.ok || !data) throw new Error(getErrorMessage(error, "Unable to load your cart"));
      return data;
    },
    initialData,
    staleTime: 15_000,
  });
}

export function useAddToCart() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (input: { productId: string; quantity: number }) => {
      const { data, error, response } = await browserApi.POST("/cart/items", { body: input });
      return assertData(data, error, response);
    },
    onSuccess: (cart) => queryClient.setQueryData(cartKeys.all, cart),
  });
}

export function useUpdateCartItem() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (input: { itemId: string; quantity: number }) => {
      const { data, error, response } = await browserApi.PATCH("/cart/items/{id}", {
        params: { path: { id: input.itemId } },
        body: { quantity: input.quantity },
      });
      return assertData(data, error, response);
    },
    onSuccess: (cart) => queryClient.setQueryData(cartKeys.all, cart),
  });
}

export function useRemoveCartItem() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (itemId: string) => {
      const { data, error, response } = await browserApi.DELETE("/cart/items/{id}", {
        params: { path: { id: itemId } },
      });
      return assertData(data, error, response);
    },
    onSuccess: (cart) => queryClient.setQueryData(cartKeys.all, cart),
  });
}

export function useClearCart() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async () => {
      const { data, error, response } = await browserApi.DELETE("/cart");
      return assertData(data, error, response);
    },
    onSuccess: (cart) => queryClient.setQueryData(cartKeys.all, cart),
  });
}
