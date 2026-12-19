"use client";

import * as React from "react";
import Image from "next/image";
import { Package, Pencil, Plus, Trash2 } from "lucide-react";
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
  type CategoriesResponse,
  type Product,
  type ProductsResponse,
} from "@nexus/api-client";
import { formatMoney } from "@/lib/format";
import { EmptyState, ErrorState } from "@/components/common";
import {
  useAdminCategories,
  useAdminProducts,
  useCreateProduct,
  useDeleteProduct,
  useUpdateProduct,
} from "../hooks/use-admin";
import type { ProductFormValues } from "../schemas";
import { ProductForm } from "./product-form";

export function AdminProducts({
  initialProducts,
  initialCategories,
}: {
  initialProducts?: ProductsResponse;
  initialCategories?: CategoriesResponse;
}) {
  const productsQuery = useAdminProducts(initialProducts);
  const categoriesQuery = useAdminCategories(initialCategories);
  const createProduct = useCreateProduct();
  const updateProduct = useUpdateProduct();
  const deleteProduct = useDeleteProduct();
  const [dialogOpen, setDialogOpen] = React.useState(false);
  const [editing, setEditing] = React.useState<Product | null>(null);
  const [pageError, setPageError] = React.useState<string | null>(null);

  const categories = React.useMemo(() => categoriesQuery.data?.items ?? [], [categoriesQuery.data]);
  const categoryMap = React.useMemo(
    () => new Map(categories.map((category) => [category.id, category.name])),
    [categories],
  );

  function openCreate() {
    setEditing(null);
    setDialogOpen(true);
  }

  function openEdit(product: Product) {
    setEditing(product);
    setDialogOpen(true);
  }

  async function handleSubmit(values: ProductFormValues) {
    const body = {
      name: values.name.trim(),
      slug: values.slug.trim(),
      sku: values.sku.trim(),
      categoryId: values.categoryId,
      description: values.description.trim(),
      imageUrl: values.imageUrl.trim(),
      priceCents: Math.round(Number(values.price) * 100),
      currency: values.currency.trim().toUpperCase(),
      featured: values.featured,
    };
    if (editing) {
      await updateProduct.mutateAsync({ id: editing.id, body });
    } else {
      await createProduct.mutateAsync({
        ...body,
        initialStock: Number(values.initialStock || 0),
        lowStockThreshold: Number(values.lowStockThreshold || 5),
      });
    }
    setDialogOpen(false);
  }

  async function handleDelete(product: Product) {
    if (!window.confirm(`Delete "${product.name}"? This cannot be undone.`)) return;
    setPageError(null);
    try {
      await deleteProduct.mutateAsync(product.id);
    } catch (err) {
      setPageError(getErrorMessage(err, "Unable to delete product"));
    }
  }

  const products = productsQuery.data?.items ?? [];

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <p className="text-sm text-zinc-500">
            {productsQuery.data ? `${productsQuery.data.total} product${productsQuery.data.total === 1 ? "" : "s"}` : "Products"}
          </p>
        </div>
        <Button onClick={openCreate}>
          <Plus className="h-4 w-4" /> Add product
        </Button>
      </div>

      {pageError ? <Alert variant="destructive">{pageError}</Alert> : null}

      {productsQuery.isPending ? (
        <div className="space-y-3">
          {[0, 1, 2, 3].map((key) => (
            <Skeleton key={key} className="h-16 w-full rounded-xl" />
          ))}
        </div>
      ) : productsQuery.isError ? (
        <ErrorState
          title="Could not load products"
          message={productsQuery.error instanceof Error ? productsQuery.error.message : undefined}
        />
      ) : products.length === 0 ? (
        <EmptyState
          icon={Package}
          title="No products yet"
          description="Create your first product to populate the catalog."
        />
      ) : (
        <Card className="overflow-hidden">
          <CardContent className="p-0">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Product</TableHead>
                  <TableHead>Category</TableHead>
                  <TableHead>SKU</TableHead>
                  <TableHead>Price</TableHead>
                  <TableHead>Stock</TableHead>
                  <TableHead>Featured</TableHead>
                  <TableHead className="text-right">Actions</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {products.map((product) => (
                  <TableRow key={product.id}>
                    <TableCell>
                      <div className="flex items-center gap-3">
                        <div className="relative flex h-10 w-10 shrink-0 items-center justify-center overflow-hidden rounded-lg bg-zinc-100">
                          {product.imageUrl ? (
                            <Image src={product.imageUrl} alt={product.name} width={40} height={40} className="h-full w-full object-cover" />
                          ) : (
                            <Package className="h-4 w-4 text-zinc-400" />
                          )}
                        </div>
                        <div className="min-w-0">
                          <p className="truncate font-medium">{product.name}</p>
                          <p className="truncate text-xs text-zinc-500">/{product.slug}</p>
                        </div>
                      </div>
                    </TableCell>
                    <TableCell>{categoryMap.get(product.categoryId) ?? product.categoryName}</TableCell>
                    <TableCell className="font-mono text-xs">{product.sku}</TableCell>
                    <TableCell className="font-medium">{formatMoney(product.priceCents, product.currency)}</TableCell>
                    <TableCell>
                      {product.stock <= 0 ? (
                        <Badge variant="danger">Out of stock</Badge>
                      ) : product.stock <= 5 ? (
                        <Badge variant="warning">{product.stock} left</Badge>
                      ) : (
                        <span>{product.stock}</span>
                      )}
                    </TableCell>
                    <TableCell>{product.featured ? <Badge variant="secondary">Featured</Badge> : <span className="text-zinc-400">—</span>}</TableCell>
                    <TableCell>
                      <div className="flex justify-end gap-1">
                        <Button variant="ghost" size="icon" aria-label={`Edit ${product.name}`} onClick={() => openEdit(product)}>
                          <Pencil className="h-4 w-4" />
                        </Button>
                        <Button
                          variant="ghost"
                          size="icon"
                          aria-label={`Delete ${product.name}`}
                          onClick={() => handleDelete(product)}
                          disabled={deleteProduct.isPending}
                          className="text-red-600 hover:bg-red-50 hover:text-red-700"
                        >
                          <Trash2 className="h-4 w-4" />
                        </Button>
                      </div>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </CardContent>
        </Card>
      )}

      <Dialog open={dialogOpen} onOpenChange={setDialogOpen}>
        <DialogContent className="max-w-2xl">
          <DialogHeader>
            <DialogTitle>{editing ? "Edit product" : "New product"}</DialogTitle>
            <DialogDescription>
              {editing ? "Update catalog details for this product." : "Products are created in the catalog and initialized in inventory."}
            </DialogDescription>
          </DialogHeader>
          <ProductForm
            key={editing?.id ?? "new"}
            product={editing}
            categories={categories}
            onSubmit={handleSubmit}
            onCancel={() => setDialogOpen(false)}
            submitting={createProduct.isPending || updateProduct.isPending}
          />
        </DialogContent>
      </Dialog>
    </div>
  );
}
