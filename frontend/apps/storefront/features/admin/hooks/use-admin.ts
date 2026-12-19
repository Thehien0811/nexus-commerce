"use client";

import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  getErrorMessage,
  type AdminStats,
  type CategoriesResponse,
  type Category,
  type CategoryInput,
  type InventoryItem,
  type InventoryResponse,
  type Order,
  type OrdersResponse,
  type OrderStatus,
  type Product,
  type ProductCreateRequest,
  type ProductUpdateRequest,
  type ProductsResponse,
  type UpdateInventoryRequest,
} from "@nexus/api-client";
import { browserApi } from "@/lib/client";

export const adminKeys = {
  all: ["admin"] as const,
  stats: (days: number) => ["admin", "stats", days] as const,
  products: ["admin", "products"] as const,
  categories: ["admin", "categories"] as const,
  inventory: (params: InventoryQueryParams) => ["admin", "inventory", params] as const,
  orders: (params: AdminOrdersQueryParams) => ["admin", "orders", params] as const,
};

export interface InventoryQueryParams {
  page: number;
  pageSize: number;
  lowStock?: boolean;
  query?: string;
}

export interface AdminOrdersQueryParams {
  status?: OrderStatus;
  page: number;
  pageSize: number;
}

function assertData<T>(data: T | undefined, error: unknown, response: Response, fallback: string): T {
  if (!response.ok || data === undefined) {
    throw new Error(getErrorMessage(error, fallback));
  }
  return data;
}

export function useAdminStats(days = 14, initialData?: AdminStats) {
  return useQuery<AdminStats>({
    queryKey: adminKeys.stats(days),
    queryFn: async () => {
      const { data, error, response } = await browserApi.GET("/admin/stats", {
        params: { query: { days } },
      });
      return assertData(data, error, response, "Unable to load dashboard statistics");
    },
    initialData,
    placeholderData: keepPreviousData,
  });
}

export function useAdminProducts(initialData?: ProductsResponse) {
  return useQuery<ProductsResponse>({
    queryKey: adminKeys.products,
    queryFn: async () => {
      const { data, error, response } = await browserApi.GET("/products", {
        params: { query: { page: 1, pageSize: 100, sort: "newest" } },
      });
      return assertData(data, error, response, "Unable to load products");
    },
    initialData,
    placeholderData: keepPreviousData,
  });
}

export function useAdminCategories(initialData?: CategoriesResponse) {
  return useQuery<CategoriesResponse>({
    queryKey: adminKeys.categories,
    queryFn: async () => {
      const { data, error, response } = await browserApi.GET("/categories");
      return assertData(data, error, response, "Unable to load categories");
    },
    initialData,
    placeholderData: keepPreviousData,
  });
}

export function useAdminInventory(params: InventoryQueryParams, initialData?: InventoryResponse) {
  return useQuery<InventoryResponse>({
    queryKey: adminKeys.inventory(params),
    queryFn: async () => {
      const { data, error, response } = await browserApi.GET("/admin/inventory", {
        params: {
          query: {
            page: params.page,
            pageSize: params.pageSize,
            lowStock: params.lowStock,
            query: params.query,
          },
        },
      });
      return assertData(data, error, response, "Unable to load inventory");
    },
    initialData,
    placeholderData: keepPreviousData,
  });
}

export function useAdminOrders(params: AdminOrdersQueryParams, initialData?: OrdersResponse) {
  return useQuery<OrdersResponse>({
    queryKey: adminKeys.orders(params),
    queryFn: async () => {
      const { data, error, response } = await browserApi.GET("/admin/orders", {
        params: {
          query: {
            status: params.status,
            page: params.page,
            pageSize: params.pageSize,
          },
        },
      });
      return assertData(data, error, response, "Unable to load orders");
    },
    initialData,
    placeholderData: keepPreviousData,
  });
}

function useAdminInvalidate() {
  const queryClient = useQueryClient();
  return () => {
    void queryClient.invalidateQueries({ queryKey: adminKeys.all });
    void queryClient.invalidateQueries({ queryKey: ["products"] });
    void queryClient.invalidateQueries({ queryKey: ["categories"] });
  };
}

export function useCreateProduct() {
  const invalidate = useAdminInvalidate();
  const queryClient = useQueryClient();
  return useMutation<Product, Error, ProductCreateRequest>({
    mutationFn: async (input) => {
      const { data, error, response } = await browserApi.POST("/admin/products", { body: input });
      return assertData(data, error, response, "Unable to create product");
    },
    onSuccess: (product) => {
      queryClient.setQueryData<ProductsResponse>(adminKeys.products, (old) =>
        old ? { ...old, items: [product, ...old.items], total: old.total + 1 } : old,
      );
      invalidate();
    },
  });
}

export function useUpdateProduct() {
  const invalidate = useAdminInvalidate();
  return useMutation<Product, Error, { id: string; body: ProductUpdateRequest }>({
    mutationFn: async ({ id, body }) => {
      const { data, error, response } = await browserApi.PATCH("/admin/products/{id}", {
        params: { path: { id } },
        body,
      });
      return assertData(data, error, response, "Unable to update product");
    },
    onSuccess: invalidate,
  });
}

export function useDeleteProduct() {
  const invalidate = useAdminInvalidate();
  return useMutation<void, Error, string>({
    mutationFn: async (id) => {
      const { error, response } = await browserApi.DELETE("/admin/products/{id}", {
        params: { path: { id } },
      });
      if (!response.ok) throw new Error(getErrorMessage(error, "Unable to delete product"));
    },
    onSuccess: invalidate,
  });
}

export function useCreateCategory() {
  const invalidate = useAdminInvalidate();
  return useMutation<Category, Error, CategoryInput>({
    mutationFn: async (input) => {
      const { data, error, response } = await browserApi.POST("/admin/categories", { body: input });
      return assertData(data, error, response, "Unable to create category");
    },
    onSuccess: invalidate,
  });
}

export function useUpdateCategory() {
  const invalidate = useAdminInvalidate();
  return useMutation<Category, Error, { id: string; body: CategoryInput }>({
    mutationFn: async ({ id, body }) => {
      const { data, error, response } = await browserApi.PATCH("/admin/categories/{id}", {
        params: { path: { id } },
        body,
      });
      return assertData(data, error, response, "Unable to update category");
    },
    onSuccess: invalidate,
  });
}

export function useDeleteCategory() {
  const invalidate = useAdminInvalidate();
  return useMutation<void, Error, string>({
    mutationFn: async (id) => {
      const { error, response } = await browserApi.DELETE("/admin/categories/{id}", {
        params: { path: { id } },
      });
      if (!response.ok) throw new Error(getErrorMessage(error, "Unable to delete category"));
    },
    onSuccess: invalidate,
  });
}

export function useUpdateInventory() {
  const invalidate = useAdminInvalidate();
  return useMutation<InventoryItem, Error, { productId: string; body: UpdateInventoryRequest }>({
    mutationFn: async ({ productId, body }) => {
      const { data, error, response } = await browserApi.PATCH("/admin/inventory/{productId}", {
        params: { path: { productId } },
        body,
      });
      return assertData(data, error, response, "Unable to update inventory");
    },
    onSuccess: invalidate,
  });
}

export function useUpdateOrderStatus() {
  const queryClient = useQueryClient();
  return useMutation<Order, Error, { id: string; status: OrderStatus }>({
    mutationFn: async ({ id, status }) => {
      const { data, error, response } = await browserApi.PATCH("/admin/orders/{id}/status", {
        params: { path: { id } },
        body: { status },
      });
      return assertData(data, error, response, "Unable to update order status");
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: adminKeys.all });
      void queryClient.invalidateQueries({ queryKey: ["orders"] });
    },
  });
}
