"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  getErrorMessage,
  type Address,
  type AddressInput,
  type AddressesResponse,
  type Profile,
  type UpdateProfileRequest,
} from "@nexus/api-client";
import { browserApi } from "@/lib/client";

export const accountKeys = {
  profile: ["profile"] as const,
  addresses: ["addresses"] as const,
};

function assertData<T>(data: T | undefined, error: unknown, response: Response, fallback: string): T {
  if (!response.ok || data === undefined) {
    throw new Error(getErrorMessage(error, fallback));
  }
  return data;
}

export function useProfile(initialData?: Profile) {
  return useQuery<Profile>({
    queryKey: accountKeys.profile,
    queryFn: async () => {
      const { data, error, response } = await browserApi.GET("/users/me");
      return assertData(data, error, response, "Unable to load your profile");
    },
    initialData,
    staleTime: 30_000,
  });
}

export function useUpdateProfile() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (values: UpdateProfileRequest) => {
      const { data, error, response } = await browserApi.PATCH("/users/me", { body: values });
      return assertData(data, error, response, "Unable to update your profile");
    },
    onSuccess: (profile) => {
      queryClient.setQueryData(accountKeys.profile, profile);
    },
  });
}

export function useAddresses(initialData?: AddressesResponse) {
  return useQuery<AddressesResponse>({
    queryKey: accountKeys.addresses,
    queryFn: async () => {
      const { data, error, response } = await browserApi.GET("/users/me/addresses");
      return assertData(data, error, response, "Unable to load your addresses");
    },
    initialData,
    staleTime: 15_000,
  });
}

export function useCreateAddress() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (input: AddressInput) => {
      const { data, error, response } = await browserApi.POST("/users/me/addresses", { body: input });
      return assertData(data, error, response, "Unable to save the address");
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: accountKeys.addresses });
    },
  });
}

export function useUpdateAddress() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (input: { id: string; body: AddressInput }) => {
      const { data, error, response } = await browserApi.PATCH("/users/me/addresses/{id}", {
        params: { path: { id: input.id } },
        body: input.body,
      });
      return assertData(data, error, response, "Unable to update the address");
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: accountKeys.addresses });
    },
  });
}

export function useDeleteAddress() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (id: string) => {
      const { error, response } = await browserApi.DELETE("/users/me/addresses/{id}", {
        params: { path: { id } },
      });
      if (!response.ok) throw new Error(getErrorMessage(error, "Unable to delete the address"));
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: accountKeys.addresses });
    },
  });
}

export function useSetDefaultAddress() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (id: string) => {
      const { data, error, response } = await browserApi.POST("/users/me/addresses/{id}/default", {
        params: { path: { id } },
      });
      return assertData(data, error, response, "Unable to update the default address");
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: accountKeys.addresses });
    },
  });
}

export function toAddressInput(values: {
  label: string;
  fullName: string;
  phone: string;
  line1: string;
  line2: string;
  city: string;
  state: string;
  postalCode: string;
  country: string;
  isDefault: boolean;
}): AddressInput {
  return {
    label: values.label,
    fullName: values.fullName,
    phone: values.phone,
    line1: values.line1,
    line2: values.line2,
    city: values.city,
    state: values.state,
    postalCode: values.postalCode,
    country: values.country,
    isDefault: values.isDefault,
  };
}

export function addressToValues(address: Address | null): {
  label: string;
  fullName: string;
  phone: string;
  line1: string;
  line2: string;
  city: string;
  state: string;
  postalCode: string;
  country: string;
  isDefault: boolean;
} {
  return {
    label: address?.label ?? "Home",
    fullName: address?.fullName ?? "",
    phone: address?.phone ?? "",
    line1: address?.line1 ?? "",
    line2: address?.line2 ?? "",
    city: address?.city ?? "",
    state: address?.state ?? "",
    postalCode: address?.postalCode ?? "",
    country: address?.country ?? "United States",
    isDefault: address?.isDefault ?? false,
  };
}
