import Link from "next/link";
import { CheckCircle2 } from "lucide-react";
import { Alert, Button, Card, CardContent, CardHeader, CardTitle, Separator } from "@nexus/ui";
import type { Order } from "@nexus/api-client";
import { formatDateTime, formatMoney } from "@/lib/format";
import { OrderStatusBadge } from "@/features/orders/components/order-status-badge";
import { OrderTimeline } from "@/features/orders/components/order-timeline";

export function OrderConfirmation({ order }: { order: Order }) {
  return (
    <div className="mx-auto max-w-3xl space-y-6">
      <div className="flex flex-col items-center rounded-2xl border border-emerald-200 bg-emerald-50 px-6 py-10 text-center">
        <CheckCircle2 className="h-10 w-10 text-emerald-600" />
        <h1 className="mt-3 text-2xl font-bold tracking-tight">Thank you for your order</h1>
        <p className="mt-1 text-sm text-zinc-600">
          Order <span className="font-mono font-medium">{order.id}</span> was placed on {formatDateTime(order.createdAt)}.
        </p>
        <div className="mt-3">
          <OrderStatusBadge status={order.status} />
        </div>
      </div>

      {order.status === "cancelled" ? (
        <Alert variant="destructive">This order has been cancelled. Any authorized payment will be reversed.</Alert>
      ) : (
        <Card>
          <CardHeader>
            <CardTitle>Order progress</CardTitle>
          </CardHeader>
          <CardContent>
            <OrderTimeline status={order.status} />
          </CardContent>
        </Card>
      )}

      <Card>
        <CardHeader>
          <CardTitle>Order details</CardTitle>
        </CardHeader>
        <CardContent className="space-y-4">
          <ul className="space-y-3">
            {order.items.map((item) => (
              <li key={item.id} className="flex justify-between gap-4 text-sm">
                <div>
                  <p className="font-medium">{item.name}</p>
                  <p className="text-xs text-zinc-500">
                    SKU {item.sku} · {item.quantity} × {formatMoney(item.priceCents, order.currency)}
                  </p>
                </div>
                <span className="font-medium">{formatMoney(item.lineTotalCents, order.currency)}</span>
              </li>
            ))}
          </ul>
          <Separator />
          <div className="space-y-2 text-sm">
            <div className="flex justify-between">
              <span className="text-zinc-500">Subtotal</span>
              <span>{formatMoney(order.subtotalCents, order.currency)}</span>
            </div>
            <div className="flex justify-between">
              <span className="text-zinc-500">Shipping</span>
              <span>{order.shippingCents === 0 ? "Free" : formatMoney(order.shippingCents, order.currency)}</span>
            </div>
            <div className="flex justify-between text-base font-semibold">
              <span>Total</span>
              <span>{formatMoney(order.totalCents, order.currency)}</span>
            </div>
          </div>
          <Separator />
          <div className="grid gap-4 text-sm sm:grid-cols-2">
            <div>
              <p className="font-semibold">Shipping to</p>
              <p className="mt-1 text-zinc-600">{order.shippingAddress.fullName}</p>
              <p className="text-zinc-600">
                {order.shippingAddress.line1}
                {order.shippingAddress.line2 ? `, ${order.shippingAddress.line2}` : ""}
              </p>
              <p className="text-zinc-600">
                {[order.shippingAddress.city, order.shippingAddress.state, order.shippingAddress.postalCode]
                  .filter(Boolean)
                  .join(", ")}
              </p>
              <p className="text-zinc-600">{order.shippingAddress.country}</p>
            </div>
            <div>
              <p className="font-semibold">Payment</p>
              <p className="mt-1 text-zinc-600">Method: {order.paymentMethod}</p>
              <p className="text-zinc-600">Status: {order.paymentStatus}</p>
              {order.paymentId ? <p className="text-zinc-600">Reference: {order.paymentId}</p> : null}
            </div>
          </div>
        </CardContent>
      </Card>

      <div className="flex flex-wrap justify-center gap-3">
        <Button asChild>
          <Link href={`/orders/${order.id}`}>Track this order</Link>
        </Button>
        <Button variant="outline" asChild>
          <Link href="/orders">All orders</Link>
        </Button>
        <Button variant="ghost" asChild>
          <Link href="/products">Continue shopping</Link>
        </Button>
      </div>
    </div>
  );
}
