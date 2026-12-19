"use client";

import Link from "next/link";
import { AlertTriangle, DollarSign, Package, ShoppingCart, Users } from "lucide-react";
import {
  Alert,
  Badge,
  Button,
  Card,
  CardContent,
  CardHeader,
  CardTitle,
  Skeleton,
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@nexus/ui";
import type { AdminStats } from "@nexus/api-client";
import { formatDate, formatMoney } from "@/lib/format";
import { OrderStatusBadge } from "@/features/orders/components/order-status-badge";
import { useAdminStats } from "../hooks/use-admin";

export function AdminDashboard({ initialStats }: { initialStats?: AdminStats }) {
  const statsQuery = useAdminStats(14, initialStats);

  if (statsQuery.isPending) {
    return (
      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-5">
        {[0, 1, 2, 3, 4].map((key) => (
          <Skeleton key={key} className="h-28 w-full rounded-xl" />
        ))}
      </div>
    );
  }

  if (statsQuery.isError) {
    return <Alert variant="destructive">{statsQuery.error instanceof Error ? statsQuery.error.message : "Unable to load statistics"}</Alert>;
  }

  const stats = statsQuery.data;
  if (!stats) return null;

  const cards = [
    { label: "Total revenue", value: formatMoney(stats.totalRevenueCents), icon: DollarSign },
    { label: "Orders", value: String(stats.ordersCount), icon: ShoppingCart },
    { label: "Products", value: String(stats.productsCount), icon: Package },
    { label: "Customers", value: String(stats.customersCount), icon: Users },
    { label: "Low stock items", value: String(stats.lowStockCount), icon: AlertTriangle, warn: stats.lowStockCount > 0 },
  ];

  const maxRevenue = Math.max(1, ...stats.salesByDay.map((day) => day.revenueCents));

  return (
    <div className="space-y-6">
      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-5">
        {cards.map((card) => {
          const Icon = card.icon;
          return (
            <Card key={card.label}>
              <CardContent className="p-5">
                <div className="flex items-center justify-between">
                  <p className="text-xs font-medium uppercase tracking-wide text-zinc-500">{card.label}</p>
                  <Icon className={`h-4 w-4 ${card.warn ? "text-amber-600" : "text-zinc-400"}`} />
                </div>
                <p className="mt-3 text-2xl font-bold tracking-tight">{card.value}</p>
              </CardContent>
            </Card>
          );
        })}
      </div>

      <div className="grid gap-6 lg:grid-cols-[1fr_360px]">
        <Card>
          <CardHeader className="flex-row items-center justify-between space-y-0">
            <CardTitle>Revenue · last 14 days</CardTitle>
            <span className="text-xs text-zinc-500">Paid orders</span>
          </CardHeader>
          <CardContent>
            <div className="flex h-48 items-end gap-1.5">
              {stats.salesByDay.map((day) => {
                const pct = Math.max(4, Math.round((day.revenueCents / maxRevenue) * 100));
                return (
                  <div
                    key={day.date}
                    className="group relative flex h-full flex-1 flex-col justify-end"
                    title={`${day.date}: ${formatMoney(day.revenueCents)} · ${day.ordersCount} orders`}
                  >
                    <div
                      className="w-full rounded-t bg-zinc-900/80 transition-colors group-hover:bg-zinc-900"
                      style={{ height: `${pct}%` }}
                    />
                  </div>
                );
              })}
            </div>
            <div className="mt-2 flex justify-between text-[10px] text-zinc-400">
              <span>{stats.salesByDay[0]?.date?.slice(5) ?? ""}</span>
              <span>{stats.salesByDay[stats.salesByDay.length - 1]?.date?.slice(5) ?? ""}</span>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Operations</CardTitle>
          </CardHeader>
          <CardContent className="space-y-3">
            <Button asChild variant="outline" className="w-full justify-start">
              <Link href="/admin/products">Manage products</Link>
            </Button>
            <Button asChild variant="outline" className="w-full justify-start">
              <Link href="/admin/inventory">
                Review inventory
                {stats.lowStockCount > 0 ? (
                  <Badge variant="warning" className="ml-auto">
                    {stats.lowStockCount} low
                  </Badge>
                ) : null}
              </Link>
            </Button>
            <Button asChild variant="outline" className="w-full justify-start">
              <Link href="/admin/orders">Process orders</Link>
            </Button>
          </CardContent>
        </Card>
      </div>

      <Card>
        <CardHeader className="flex-row items-center justify-between space-y-0">
          <CardTitle>Recent orders</CardTitle>
          <Button asChild variant="link" size="sm">
            <Link href="/admin/orders">View all</Link>
          </Button>
        </CardHeader>
        <CardContent className="p-0">
          {stats.recentOrders.length === 0 ? (
            <p className="px-6 pb-6 text-sm text-zinc-500">No orders have been placed yet.</p>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Order</TableHead>
                  <TableHead>Customer</TableHead>
                  <TableHead>Date</TableHead>
                  <TableHead>Total</TableHead>
                  <TableHead>Status</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {stats.recentOrders.map((order) => (
                  <TableRow key={order.id}>
                    <TableCell className="font-mono text-xs">{order.id}</TableCell>
                    <TableCell>{order.userEmail}</TableCell>
                    <TableCell>{formatDate(order.createdAt)}</TableCell>
                    <TableCell className="font-medium">{formatMoney(order.totalCents, order.currency)}</TableCell>
                    <TableCell>
                      <OrderStatusBadge status={order.status} />
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
