"use client";

import * as React from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { ChevronLeft, ChevronRight, Search, SlidersHorizontal, Warehouse } from "lucide-react";
import {
  Alert,
  Badge,
  Button,
  Card,
  CardContent,
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  Input,
  Label,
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
  getErrorMessage,
  type InventoryItem,
  type InventoryResponse,
  type UpdateInventoryRequest,
} from "@nexus/api-client";
import { formatDateTime } from "@/lib/format";
import { EmptyState, ErrorState } from "@/components/common";
import { useAdminInventory, useUpdateInventory } from "../hooks/use-admin";
import { inventoryFormSchema, type InventoryFormValues } from "../schemas";

const PAGE_SIZE = 20;

function InventoryAdjustForm({
  item,
  productName,
  onSubmit,
  onCancel,
  submitting,
}: {
  item: InventoryItem;
  productName?: string;
  onSubmit: (body: UpdateInventoryRequest) => Promise<void>;
  onCancel: () => void;
  submitting: boolean;
}) {
  const [formError, setFormError] = React.useState<string | null>(null);
  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<InventoryFormValues>({
    resolver: zodResolver(inventoryFormSchema),
    defaultValues: {
      quantity: String(item.quantity),
      lowStockThreshold: String(item.lowStockThreshold),
    },
  });

  const submit = handleSubmit(async (values) => {
    setFormError(null);
    try {
      await onSubmit({
        quantity: Number(values.quantity),
        lowStockThreshold: Number(values.lowStockThreshold),
      });
    } catch (err) {
      setFormError(getErrorMessage(err, "Unable to update inventory"));
    }
  });

  return (
    <form onSubmit={submit} className="space-y-4" noValidate>
      {formError ? <Alert variant="destructive">{formError}</Alert> : null}
      <div className="rounded-lg bg-zinc-50 p-3 text-sm">
        <p className="font-medium">{productName ?? "Product"}</p>
        <p className="font-mono text-xs text-zinc-500">
          {item.sku} · {item.productId}
        </p>
      </div>
      <div className="grid gap-4 sm:grid-cols-2">
        <div className="space-y-1.5">
          <Label htmlFor="inventory-quantity">Quantity on hand</Label>
          <Input id="inventory-quantity" type="number" min={0} {...register("quantity")} />
          {errors.quantity ? <p className="field-error">{errors.quantity.message}</p> : null}
        </div>
        <div className="space-y-1.5">
          <Label htmlFor="inventory-threshold">Low stock threshold</Label>
          <Input id="inventory-threshold" type="number" min={1} {...register("lowStockThreshold")} />
          {errors.lowStockThreshold ? <p className="field-error">{errors.lowStockThreshold.message}</p> : null}
        </div>
      </div>
      <p className="text-xs text-zinc-500">
        Reserved units: {item.reserved}. Setting quantity below reserved units may fail validation.
      </p>
      <div className="flex justify-end gap-2">
        <Button type="button" variant="ghost" onClick={onCancel}>
          Cancel
        </Button>
        <Button type="submit" disabled={submitting}>
          {submitting ? "Saving…" : "Update stock"}
        </Button>
      </div>
    </form>
  );
}

export function AdminInventory({
  initialInventory,
  productNames,
}: {
  initialInventory?: InventoryResponse;
  productNames: Record<string, string>;
}) {
  const [page, setPage] = React.useState(1);
  const [lowStockOnly, setLowStockOnly] = React.useState(false);
  const [queryDraft, setQueryDraft] = React.useState("");
  const [appliedQuery, setAppliedQuery] = React.useState("");
  const [adjusting, setAdjusting] = React.useState<InventoryItem | null>(null);
  const [pageError, setPageError] = React.useState<string | null>(null);

  const isInitial = page === 1 && !lowStockOnly && !appliedQuery;
  const query = useAdminInventory(
    {
      page,
      pageSize: PAGE_SIZE,
      lowStock: lowStockOnly ? true : undefined,
      query: appliedQuery || undefined,
    },
    isInitial ? initialInventory : undefined,
  );
  const updateInventory = useUpdateInventory();

  function handleSearch(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setAppliedQuery(queryDraft.trim());
    setPage(1);
  }

  async function handleAdjust(body: UpdateInventoryRequest) {
    if (!adjusting) return;
    await updateInventory.mutateAsync({ productId: adjusting.productId, body });
    setAdjusting(null);
  }

  const data = query.data;
  const totalPages = data ? Math.max(1, Math.ceil(data.total / data.pageSize)) : 1;

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <form onSubmit={handleSearch} className="flex w-full max-w-md items-center gap-2">
          <div className="relative flex-1">
            <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-zinc-400" />
            <Input
              value={queryDraft}
              onChange={(event) => setQueryDraft(event.target.value)}
              placeholder="Search by SKU or product…"
              aria-label="Search inventory"
              className="pl-9"
            />
          </div>
          <Button type="submit" variant="outline">
            Search
          </Button>
        </form>
        <div className="w-full max-w-48">
          <Select
            value={lowStockOnly ? "low" : "all"}
            onChange={(event) => {
              setLowStockOnly(event.target.value === "low");
              setPage(1);
            }}
            aria-label="Filter inventory by stock level"
          >
            <option value="all">All inventory</option>
            <option value="low">Low stock only</option>
          </Select>
        </div>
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
          title="Could not load inventory"
          message={query.error instanceof Error ? query.error.message : undefined}
        />
      ) : !data || data.items.length === 0 ? (
        <EmptyState
          icon={Warehouse}
          title="No inventory records"
          description={appliedQuery || lowStockOnly ? "Try changing your filters." : "Inventory appears when products are created."}
        />
      ) : (
        <>
          <Card className="overflow-hidden">
            <CardContent className="p-0">
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>Product</TableHead>
                    <TableHead>SKU</TableHead>
                    <TableHead>On hand</TableHead>
                    <TableHead>Reserved</TableHead>
                    <TableHead>Available</TableHead>
                    <TableHead>Threshold</TableHead>
                    <TableHead>Updated</TableHead>
                    <TableHead className="text-right">Action</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {data.items.map((item) => {
                    const low = item.available <= item.lowStockThreshold;
                    return (
                      <TableRow key={item.productId}>
                        <TableCell>
                          <p className="font-medium">{productNames[item.productId] ?? "Unknown product"}</p>
                          <p className="font-mono text-[11px] text-zinc-500">{item.productId}</p>
                        </TableCell>
                        <TableCell className="font-mono text-xs">{item.sku}</TableCell>
                        <TableCell>{item.quantity}</TableCell>
                        <TableCell>{item.reserved}</TableCell>
                        <TableCell>
                          {low ? (
                            <Badge variant={item.available <= 0 ? "danger" : "warning"}>{item.available} low</Badge>
                          ) : (
                            <span>{item.available}</span>
                          )}
                        </TableCell>
                        <TableCell>{item.lowStockThreshold}</TableCell>
                        <TableCell className="text-xs text-zinc-500">{formatDateTime(item.updatedAt)}</TableCell>
                        <TableCell className="text-right">
                          <Button
                            variant="outline"
                            size="sm"
                            onClick={() => {
                              setPageError(null);
                              setAdjusting(item);
                            }}
                          >
                            <SlidersHorizontal className="h-3.5 w-3.5" /> Adjust
                          </Button>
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

      <Dialog open={adjusting !== null} onOpenChange={(open) => { if (!open) setAdjusting(null); }}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Adjust inventory</DialogTitle>
            <DialogDescription>Set the stock quantity and low stock threshold.</DialogDescription>
          </DialogHeader>
          {adjusting ? (
            <InventoryAdjustForm
              key={adjusting.productId}
              item={adjusting}
              productName={productNames[adjusting.productId]}
              onSubmit={handleAdjust}
              onCancel={() => setAdjusting(null)}
              submitting={updateInventory.isPending}
            />
          ) : null}
        </DialogContent>
      </Dialog>
    </div>
  );
}
