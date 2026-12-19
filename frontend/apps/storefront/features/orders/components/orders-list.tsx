"use client";

import * as React from "react";
import Link from "next/link";
import { ChevronLeft, ChevronRight, PackageSearch } from "lucide-react";
import {
  Button,
  Card,
  CardContent,
  Select,
  Skeleton,
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@nexus/ui";
import {
  ORDER_STATUSES,
  type OrdersResponse,
  type OrderStatus,
} from "@nexus/api-client";
import { EmptyState, ErrorState } from "@/components/common";
import { ORDER_STATUS_LABELS, formatDate, formatMoney } from "@/lib/format";
import { useOrders } from "../hooks/use-orders";
import { OrderStatusBadge } from "./order-status-badge";

const PAGE_SIZE = 10;

export function OrdersList({
  initialData,
  initialStatus,
}: {
  initialData?: OrdersResponse;
  initialStatus?: OrderStatus;
}) {
  const [status, setStatus] = React.useState<OrderStatus | "">(initialStatus ?? "");
  const [page, setPage] = React.useState(1);
  const isInitial = page === 1 && status === (initialStatus ?? "");
  const query = useOrders(
    { status: status || undefined, page, pageSize: PAGE_SIZE },
    isInitial ? initialData : undefined,
  );

  const data = query.data;
  const totalPages = data ? Math.max(1, Math.ceil(data.total / data.pageSize)) : 1;

  function handleStatusChange(value: string) {
    setStatus(value as OrderStatus | "");
    setPage(1);
  }

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="w-full max-w-xs">
          <Select
            value={status}
            onChange={(event) => handleStatusChange(event.target.value)}
            aria-label="Filter orders by status"
          >
            <option value="">All statuses</option>
            {ORDER_STATUSES.map((value) => (
              <option key={value} value={value}>
                {ORDER_STATUS_LABELS[value]}
              </option>
            ))}
          </Select>
        </div>
        {data ? (
          <p className="text-sm text-zinc-500">
            {query.isFetching && !query.isPending ? "Updating…" : `${data.total} order${data.total === 1 ? "" : "s"}`}
          </p>
        ) : null}
      </div>

      {query.isPending ? (
        <div className="space-y-3">
          {[0, 1, 2].map((key) => (
            <Skeleton key={key} className="h-16 w-full rounded-xl" />
          ))}
        </div>
      ) : query.isError ? (
        <ErrorState title="Could not load orders" message={query.error instanceof Error ? query.error.message : undefined} />
      ) : !data || data.items.length === 0 ? (
        <EmptyState
          icon={PackageSearch}
          title="No orders found"
          description={status ? "Try a different status filter." : "When you place an order it will appear here."}
          actionLabel={status ? undefined : "Start shopping"}
          actionHref={status ? undefined : "/products"}
        />
      ) : (
        <>
          <Card className="overflow-hidden">
            <CardContent className="p-0">
              <div className="hidden sm:block">
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>Order</TableHead>
                      <TableHead>Date</TableHead>
                      <TableHead>Items</TableHead>
                      <TableHead>Total</TableHead>
                      <TableHead>Status</TableHead>
                      <TableHead className="text-right">Action</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {data.items.map((order) => (
                      <TableRow key={order.id}>
                        <TableCell className="font-mono text-xs">{order.id}</TableCell>
                        <TableCell>{formatDate(order.createdAt)}</TableCell>
                        <TableCell>{order.items.reduce((sum, item) => sum + item.quantity, 0)}</TableCell>
                        <TableCell className="font-medium">{formatMoney(order.totalCents, order.currency)}</TableCell>
                        <TableCell>
                          <OrderStatusBadge status={order.status} />
                        </TableCell>
                        <TableCell className="text-right">
                          <Button variant="outline" size="sm" asChild>
                            <Link href={`/orders/${order.id}`}>View</Link>
                          </Button>
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              </div>
              <div className="divide-y divide-zinc-200 sm:hidden">
                {data.items.map((order) => (
                  <Link key={order.id} href={`/orders/${order.id}`} className="block p-4 hover:bg-zinc-50">
                    <div className="flex items-center justify-between gap-2">
                      <span className="font-mono text-xs text-zinc-500">{order.id}</span>
                      <OrderStatusBadge status={order.status} />
                    </div>
                    <div className="mt-2 flex items-center justify-between text-sm">
                      <span>{formatDate(order.createdAt)}</span>
                      <span className="font-semibold">{formatMoney(order.totalCents, order.currency)}</span>
                    </div>
                  </Link>
                ))}
              </div>
            </CardContent>
          </Card>

          {totalPages > 1 ? (
            <div className="flex items-center justify-center gap-2">
              <Button variant="outline" size="sm" disabled={page <= 1} onClick={() => setPage((p) => p - 1)}>
                <ChevronLeft className="h-4 w-4" /> Previous
              </Button>
              <span className="px-2 text-sm text-zinc-600">
                {page} / {totalPages}
              </span>
              <Button variant="outline" size="sm" disabled={page >= totalPages} onClick={() => setPage((p) => p + 1)}>
                Next <ChevronRight className="h-4 w-4" />
              </Button>
            </div>
          ) : null}
        </>
      )}
    </div>
  );
}
