"use client";

import * as React from "react";
import { FolderTree, Pencil, Plus, Trash2 } from "lucide-react";
import {
  Alert,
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
  type Category,
} from "@nexus/api-client";
import { EmptyState, ErrorState } from "@/components/common";
import {
  useAdminCategories,
  useCreateCategory,
  useDeleteCategory,
  useUpdateCategory,
} from "../hooks/use-admin";
import type { CategoryFormValues } from "../schemas";
import { CategoryForm } from "./category-form";

export function AdminCategories({ initialCategories }: { initialCategories?: CategoriesResponse }) {
  const categoriesQuery = useAdminCategories(initialCategories);
  const createCategory = useCreateCategory();
  const updateCategory = useUpdateCategory();
  const deleteCategory = useDeleteCategory();
  const [dialogOpen, setDialogOpen] = React.useState(false);
  const [editing, setEditing] = React.useState<Category | null>(null);
  const [pageError, setPageError] = React.useState<string | null>(null);

  function openCreate() {
    setEditing(null);
    setDialogOpen(true);
  }

  function openEdit(category: Category) {
    setEditing(category);
    setDialogOpen(true);
  }

  async function handleSubmit(values: CategoryFormValues) {
    const body = {
      name: values.name.trim(),
      slug: values.slug.trim(),
      description: values.description.trim(),
      imageUrl: values.imageUrl.trim(),
    };
    if (editing) {
      await updateCategory.mutateAsync({ id: editing.id, body });
    } else {
      await createCategory.mutateAsync(body);
    }
    setDialogOpen(false);
  }

  async function handleDelete(category: Category) {
    if (!window.confirm(`Delete category "${category.name}"?`)) return;
    setPageError(null);
    try {
      await deleteCategory.mutateAsync(category.id);
    } catch (err) {
      setPageError(getErrorMessage(err, "Unable to delete category"));
    }
  }

  const categories = categoriesQuery.data?.items ?? [];

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <p className="text-sm text-zinc-500">
          {categoriesQuery.data ? `${categoriesQuery.data.items.length} categor${categoriesQuery.data.items.length === 1 ? "y" : "ies"}` : "Categories"}
        </p>
        <Button onClick={openCreate}>
          <Plus className="h-4 w-4" /> Add category
        </Button>
      </div>

      {pageError ? <Alert variant="destructive">{pageError}</Alert> : null}

      {categoriesQuery.isPending ? (
        <div className="space-y-3">
          {[0, 1, 2].map((key) => (
            <Skeleton key={key} className="h-16 w-full rounded-xl" />
          ))}
        </div>
      ) : categoriesQuery.isError ? (
        <ErrorState
          title="Could not load categories"
          message={categoriesQuery.error instanceof Error ? categoriesQuery.error.message : undefined}
        />
      ) : categories.length === 0 ? (
        <EmptyState
          icon={FolderTree}
          title="No categories yet"
          description="Create a category so products can be organized."
        />
      ) : (
        <Card className="overflow-hidden">
          <CardContent className="p-0">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Name</TableHead>
                  <TableHead>Slug</TableHead>
                  <TableHead>Description</TableHead>
                  <TableHead>Products</TableHead>
                  <TableHead className="text-right">Actions</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {categories.map((category) => (
                  <TableRow key={category.id}>
                    <TableCell className="font-medium">{category.name}</TableCell>
                    <TableCell className="font-mono text-xs">{category.slug}</TableCell>
                    <TableCell className="max-w-sm truncate text-zinc-500">{category.description || "—"}</TableCell>
                    <TableCell>{category.productCount}</TableCell>
                    <TableCell>
                      <div className="flex justify-end gap-1">
                        <Button variant="ghost" size="icon" aria-label={`Edit ${category.name}`} onClick={() => openEdit(category)}>
                          <Pencil className="h-4 w-4" />
                        </Button>
                        <Button
                          variant="ghost"
                          size="icon"
                          aria-label={`Delete ${category.name}`}
                          onClick={() => handleDelete(category)}
                          disabled={deleteCategory.isPending}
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
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{editing ? "Edit category" : "New category"}</DialogTitle>
            <DialogDescription>Categories group products on the storefront.</DialogDescription>
          </DialogHeader>
          <CategoryForm
            key={editing?.id ?? "new"}
            category={editing}
            onSubmit={handleSubmit}
            onCancel={() => setDialogOpen(false)}
            submitting={createCategory.isPending || updateCategory.isPending}
          />
        </DialogContent>
      </Dialog>
    </div>
  );
}
