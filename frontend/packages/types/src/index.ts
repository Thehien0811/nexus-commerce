import type { components, paths, operations } from "./generated";

export type { components, paths, operations };

type Schemas = components["schemas"];

export type ApiError = Schemas["ApiError"];
export type ApiErrorEnvelope = Schemas["Error"];
export type ApiResponseMeta = Schemas["ApiResponseMeta"];
export type PaginationMeta = Schemas["PaginationMeta"];
export type User = Schemas["User"];
export type AuthResponse = Schemas["AuthResponse"];
export type RegisterRequest = Schemas["RegisterRequest"];
export type LoginRequest = Schemas["LoginRequest"];
export type Profile = Schemas["Profile"];
export type UpdateProfileRequest = Schemas["UpdateProfileRequest"];
export type Address = Schemas["Address"];
export type AddressInput = Schemas["AddressInput"];
export type AddressesResponse = Schemas["AddressesResponse"];
export type Product = Schemas["Product"];
export type ProductsResponse = Schemas["ProductsResponse"];
export type ProductCreateRequest = Schemas["ProductCreateRequest"];
export type ProductUpdateRequest = Schemas["ProductUpdateRequest"];
export type ProductSort = Schemas["ProductSort"];
export type Category = Schemas["Category"];
export type CategoryInput = Schemas["CategoryInput"];
export type CategoriesResponse = Schemas["CategoriesResponse"];
export type Cart = Schemas["Cart"];
export type CartItem = Schemas["CartItem"];
export type AddCartItemRequest = Schemas["AddCartItemRequest"];
export type UpdateCartItemRequest = Schemas["UpdateCartItemRequest"];
export type ShippingAddress = Schemas["ShippingAddress"];
export type CreateOrderRequest = Schemas["CreateOrderRequest"];
export type Order = Schemas["Order"];
export type OrderItem = Schemas["OrderItem"];
export type OrdersResponse = Schemas["OrdersResponse"];
export type UpdateOrderStatusRequest = Schemas["UpdateOrderStatusRequest"];
export type SalesDay = Schemas["SalesDay"];
export type AdminStats = Schemas["AdminStats"];
export type InventoryItem = Schemas["InventoryItem"];
export type InventoryResponse = Schemas["InventoryResponse"];
export type UpdateInventoryRequest = Schemas["UpdateInventoryRequest"];
export type Notification = Schemas["Notification"];
export type NotificationsResponse = Schemas["NotificationsResponse"];

export type OrderStatus = Order["status"];
export type UserRole = User["role"];

export const ORDER_STATUSES: OrderStatus[] = [
  "pending",
  "paid",
  "processing",
  "shipped",
  "delivered",
  "cancelled",
];

export const PRODUCT_SORTS: { value: ProductSort; label: string }[] = [
  { value: "featured", label: "Featured" },
  { value: "newest", label: "Newest" },
  { value: "price_asc", label: "Price: Low to High" },
  { value: "price_desc", label: "Price: High to Low" },
  { value: "name_asc", label: "Name: A to Z" },
  { value: "name_desc", label: "Name: Z to A" },
];

export const PAYMENT_METHODS = [
  { value: "card", label: "Credit / debit card" },
  { value: "wallet", label: "Nexus wallet" },
  { value: "cod", label: "Cash on delivery" },
] as const;
