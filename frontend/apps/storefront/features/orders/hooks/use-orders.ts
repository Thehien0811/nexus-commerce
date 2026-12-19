"use client";

import { keepPreviousData, useQuery } from "@tanstack/react-query";
import {
  getErrorMessage,
  type Order,
  type OrdersResponse,
  type OrderStatus,
} from "@nexus/api-client";
import { browserApi } from "@/lib/client";

export interface OrderListParams {
  status?: OrderStatus;
  page: number;
  pageSize: number;
}

export const orderKeys = {
  all: ["orders"] as const,
  list: (params: OrderListParams) => ["orders", "list", params] as const,
  detail: (id: string) => ["orders", "detail", id] as const,
};

export function useOrders(params: OrderListParams, initialData?: OrdersResponse) {
  return useQuery<OrdersResponse>({
    queryKey: orderKeys.list(params),
    queryFn: async () => {
      const { data, error, response } = await browserApi.GET("/orders", {
        params: {
          query: {
            status: params.status,
            page: params.page,
            pageSize: params.pageSize,
          },
        },
      });
      if (!response.ok || !data) throw new Error(getErrorMessage(error, "Unable to load your orders"));
      return data;
    },
    initialData,
    placeholderData: keepPreviousData,
  });
}

export function useOrder(id: string, initialData?: Order) {
  return useQuery<Order>({
    queryKey: orderKeys.detail(id),
    queryFn: async () => {
      const { data, error, response } = await browserApi.GET("/orders/{id}", {
        params: { path: { id } },
      });
      if (!response.ok || !data) throw new Error(getErrorMessage(error, "Unable to load the order"));
      return data;
    },
    initialData,
    enabled: Boolean(id),
  });
}
