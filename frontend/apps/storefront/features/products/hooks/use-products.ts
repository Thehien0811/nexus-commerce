"use client";

import { useQuery } from "@tanstack/react-query";
import { getErrorMessage, type ProductsResponse } from "@nexus/api-client";
import { browserApi } from "@/lib/client";
import { toApiProductQuery, type ProductListParams } from "../lib/query";

export function useProducts(params: ProductListParams, initialData?: ProductsResponse) {
  return useQuery<ProductsResponse>({
    queryKey: ["products", toApiProductQuery(params)],
    queryFn: async () => {
      const { data, error, response } = await browserApi.GET("/products", {
        params: { query: toApiProductQuery(params) },
      });
      if (!response.ok || !data) throw new Error(getErrorMessage(error, "Unable to load products"));
      return data;
    },
    initialData,
  });
}
