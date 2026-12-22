export interface ApiResponseMeta {
  requestId: string;
  pagination?: {
    page: number;
    pageSize: number;
    totalItems: number;
    totalPages: number;
  };
}

export function successEnvelope<T>(data: T, requestId?: string) {
  return {
    success: true as const,
    data,
    meta: { requestId: requestId ?? crypto.randomUUID() },
  };
}

export function errorEnvelope(code: string, message: string, requestId?: string) {
  return {
    success: false as const,
    error: { code, message },
    meta: { requestId: requestId ?? crypto.randomUUID() },
  };
}
