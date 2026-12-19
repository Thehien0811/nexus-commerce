import Link from "next/link";
import { ChevronLeft } from "lucide-react";
import { Alert, Button, Card, CardContent, CardHeader, CardTitle, Separator } from "@nexus/ui";
import type { Order } from "@nexus/api-client";
import { formatDateTime, formatMoney } from "@/lib/format";
import { OrderStatusBadge } from "./order-status-badge";
import { OrderTimeline } from "./order-timeline";

export function OrderDetail({ order }: { order: Order }) {
  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <Button variant="ghost" size="sm" asChild className="-ml-2 mb-2">
            <Link href="/orders">
              <ChevronLeft className="h-4 w-4" /> Back to orders
            </Link>
          </Button>
          <div className="flex flex-wrap items-center gap-3">
            <h1 className="text-2xl font-bold tracking-tight">Order</h1>
            <span className="font-mono text-sm text-zinc-500">{order.id}</span>
            <OrderStatusBadge status={order.status} />
          </div>
          <p className="mt-1 text-sm text-zinc-500">Placed on {formatDateTime(order.createdAt)}</p>
        </div>
      </div>

      {order.status === "cancelled" ? (
        <Alert variant="destructive">This order was cancelled. Contact support if you have any questions.</Alert>
      ) : (
        <Card>
          <CardHeader>
            <CardTitle>Tracking</CardTitle>
          </CardHeader>
          <CardContent>
            <OrderTimeline status={order.status} />
            <p className="mt-4 text-sm text-zinc-500">Last updated {formatDateTime(order.updatedAt)}</p>
          </CardContent>
        </Card>
      )}

      <div className="grid gap-6 lg:grid-cols-[1fr_340px]">
        <Card>
          <CardHeader>
            <CardTitle>Items</CardTitle>
          </CardHeader>
          <CardContent className="space-y-4">
            <ul className="space-y-4">
              {order.items.map((item) => (
                <li key={item.id} className="flex justify-between gap-4">
                  <div>
                    <p className="font-medium">{item.name}</p>
                    <p className="mt-0.5 text-xs text-zinc-500">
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
          </CardContent>
        </Card>

        <div className="space-y-6">
          <Card>
            <CardHeader>
              <CardTitle>Shipping address</CardTitle>
            </CardHeader>
            <CardContent className="text-sm text-zinc-600">
              <p className="font-medium text-zinc-900">{order.shippingAddress.fullName}</p>
              <p className="mt-1">
                {order.shippingAddress.line1}
                {order.shippingAddress.line2 ? `, ${order.shippingAddress.line2}` : ""}
              </p>
              <p>
                {[order.shippingAddress.city, order.shippingAddress.state, order.shippingAddress.postalCode]
                  .filter(Boolean)
                  .join(", ")}
              </p>
              <p>{order.shippingAddress.country}</p>
              {order.shippingAddress.phone ? <p className="mt-1">{order.shippingAddress.phone}</p> : null}
            </CardContent>
          </Card>
          <Card>
            <CardHeader>
              <CardTitle>Payment</CardTitle>
            </CardHeader>
            <CardContent className="space-y-1 text-sm text-zinc-600">
              <p>Method: {order.paymentMethod}</p>
              <p>Status: {order.paymentStatus}</p>
              {order.paymentId ? <p className="break-all">Reference: {order.paymentId}</p> : null}
            </CardContent>
          </Card>
        </div>
      </div>
    </div>
  );
}
