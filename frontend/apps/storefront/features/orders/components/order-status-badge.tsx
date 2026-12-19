import { Badge } from "@nexus/ui";
import type { OrderStatus } from "@nexus/api-client";
import { ORDER_STATUS_BADGE, ORDER_STATUS_LABELS } from "@/lib/format";

export function OrderStatusBadge({ status }: { status: OrderStatus }) {
  return <Badge variant={ORDER_STATUS_BADGE[status] ?? "secondary"}>{ORDER_STATUS_LABELS[status] ?? status}</Badge>;
}
