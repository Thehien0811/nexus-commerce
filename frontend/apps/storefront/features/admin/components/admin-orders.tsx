"use client";

import * as React from "react";
import { ChevronLeft, ChevronRight, ShoppingCart } from "lucide-react";
import {
  Alert,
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
  getErrorMessage,
  type OrdersResponse,
  type OrderStatus,
} from "@nexus/api-client";
import { formatDateTime, formatMoney, ORDER_STATUS_LABELS } from "@/lib/format";
import { EmptyState, ErrorState } from "@/components/common";
import { useAdminOrders, useUpdateOrderStatus } from "../hooks/use-admin";

const PAGE_SIZE = 20;

export function AdminOrders({ initialOrders }: { initialOrders?: OrdersResponse }) {
  const [status, setStatus] = React.useState<OrderStatus | "">("");
  const [page, setPage] = React.useState(1);
  const [pageError, setPageError] = React.useState<string | null>(null);
  const isInitial = page === 1 && !status;
  const query = useAdminOrders(
    { status: status || undefined, page, pageSize: PAGE_SIZE },
    isInitial ? initialOrders : undefined,
  );
  const updateStatus = useUpdateOrderStatus();

  async function handleStatusChange(orderId: string, nextStatus: OrderStatus) {
    setPageError(null);
    try {
      await updateStatus.mutateAsync({ id: orderId, status: nextStatus });
    } catch (err) {
      setPageError(getErrorMessage(err, "Unable to update order status"));
    }
  }

  const data = query.data;
  const totalPages = data ? Math.max(1, Math.ceil(data.total / data.pageSize)) : 1;

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="w-full max-w-xs">
          <Select
            value={status}
            onChange={(event) => {
              setStatus(event.target.value as OrderStatus | "");
              setPage(1);
            }}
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

      {pageError ? <Alert variant="destructive">{pageError}</Alert> : null}

      {query.isPending ? (
        <div className="space-y-3">
          {[0, 1, 2, 3].map((key) => (
            <Skeleton key={key} className="h-14 w-full rounded-xl" />
          ))}
        </div>
      ) : query.isError ? (
        <ErrorState
          title="Could not load orders"
          message={query.error instanceof Error ? query.error.message : undefined}
        />
      ) : !data || data.items.length === 0 ? (
        <EmptyState
          icon={ShoppingCart}
          title="No orders found"
          description={status ? "Try a different status filter." : "Orders appear here once customers check out."}
        />
      ) : (
        <>
          <Card className="overflow-hidden">
            <CardContent className="p-0">
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>Order</TableHead>
                    <TableHead>Customer</TableHead>
                    <TableHead>Items</TableHead>
                    <TableHead>Total</TableHead>
                    <TableHead>Placed</TableHead>
                    <TableHead>Status</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {data.items.map((order) => {
                    const updating = updateStatus.isPending && updateStatus.variables?.id === order.id;
                    return (
                      <TableRow key={order.id}>
                        <TableCell className="font-mono text-xs">{order.id}</TableCell>
                        <TableCell>{order.userEmail}</TableCell>
                        <TableCell>{order.items.reduce((sum, item) => sum + item.quantity, 0)}</TableCell>
                        <TableCell className="font-medium">{formatMoney(order.totalCents, order.currency)}</TableCell>
                        <TableCell className="text-xs text-zinc-500">{formatDateTime(order.createdAt)}</TableCell>
                        <TableCell>
                          <Select
                            value={order.status}
                            disabled={updating}
                            aria-label={`Status for order ${order.id}`}
                            className="h-9 w-40"
                            onChange={(event) => handleStatusChange(order.id, event.target.value as OrderStatus)}
                          >
                            {ORDER_STATUSES.map((value) => (
                              <option key={value} value={value}>
                                {ORDER_STATUS_LABELS[value]}
                              </option>
                            ))}
                          </Select>
                        </TableCell>
                      </TableRow>
                    );
                  })}
                </TableBody>
              </Table>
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
