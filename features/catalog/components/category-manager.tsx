"use client"

import { Dialog as DialogPrimitive } from "@base-ui/react/dialog"
import { Loader2Icon, PencilIcon, PlusIcon, TrashIcon, XIcon } from "lucide-react"
import { useState, useTransition } from "react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import {
  Field,
  FieldError,
  FieldGroup,
  FieldLabel,
} from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { Textarea } from "@/components/ui/textarea"
import { CategoryImageEditor } from "@/features/catalog/components/category-image-editor"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import {
  createCategoryAction,
  deleteCategoryAction,
  updateCategoryAction,
} from "@/features/catalog/actions/catalog-actions"
import {
  initialCatalogFormState,
  type CatalogFormState,
} from "@/features/catalog/catalog-form-state"
import {
  CATEGORY_STATUSES,
  categoryStatusLabels,
  buildCategoryTree,
  getDescendantIds,
  type Category,
} from "@/lib/domain/catalog"

type CategoryManagerProps = {
  categories: Category[]
}

const selectClassName =
  "h-8 w-full rounded-lg border border-input bg-transparent px-2.5 py-1 text-sm outline-none transition-colors focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 disabled:pointer-events-none disabled:opacity-50"

export function CategoryManager({ categories }: CategoryManagerProps) {
  const treeCategories = buildCategoryTree(categories)

  const [isCreateOpen, setIsCreateOpen] = useState(false)
  const [editingCategory, setEditingCategory] = useState<Category | null>(null)

  const [isPending, startTransition] = useTransition()
  const [formState, setFormState] = useState<CatalogFormState>(initialCatalogFormState)

  const [slug, setSlug] = useState("")
  const [isSlugManuallyEdited, setIsSlugManuallyEdited] = useState(false)

  const handleCreateOpen = () => {
    setFormState(initialCatalogFormState)
    setSlug("")
    setIsSlugManuallyEdited(false)
    setIsCreateOpen(true)
  }

  const handleEditOpen = (cat: Category) => {
    setFormState(initialCatalogFormState)
    setEditingCategory(cat)
  }

  const handleNameChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    if (!isSlugManuallyEdited) {
      const generated = e.target.value
        .toLowerCase()
        .replace(/[^a-z0-9]+/g, "-")
        .replace(/^-+|-+$/g, "")
      setSlug(generated)
    }
  }

  const handleCreateSubmit = (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    const formData = new FormData(e.currentTarget)

    startTransition(async () => {
      const result = await createCategoryAction(initialCatalogFormState, formData)
      if (result.ok) {
        toast.success("Category created successfully!")
        setIsCreateOpen(false)
        setFormState(initialCatalogFormState)
      } else {
        setFormState(result)
        toast.error(result.message || "Failed to create category.")
      }
    })
  }

  const handleEditSubmit = (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    if (!editingCategory) return
    const formData = new FormData(e.currentTarget)

    startTransition(async () => {
      const result = await updateCategoryAction(editingCategory.id, initialCatalogFormState, formData)
      if (result.ok) {
        toast.success("Category updated successfully!")
        setEditingCategory(null)
        setFormState(initialCatalogFormState)
      } else {
        setFormState(result)
        toast.error(result.message || "Failed to update category.")
      }
    })
  }

  const handleDelete = (categoryId: string) => {
    if (
      !confirm(
        "Archive this category? Categories containing products cannot be archived. Descendant categories will no longer be publicly visible when an ancestor is inactive."
      )
    ) {
      return
    }

    startTransition(async () => {
      try {
        await deleteCategoryAction(categoryId)
        toast.success("Category archived.")
      } catch (error) {
        console.error("Delete category error:", error)
        toast.error("Failed to delete category.")
      }
    })
  }

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between gap-3">
        <h3 className="text-lg font-semibold tracking-tight">Product Categories</h3>
        <Button size="sm" onClick={handleCreateOpen}>
          <PlusIcon className="size-3.5" />
          Add Category
        </Button>
      </div>

      <div className="grid gap-2 md:hidden">
        {treeCategories.map((category) => (
          <article key={category.id} className="rounded-md border bg-card p-4" style={{ marginLeft: `${Math.min(category.depth, 3) * 12}px` }}>
            <div className="flex items-start justify-between gap-3">
              <div className="min-w-0">
                <p className="truncate font-semibold">{category.name}</p>
                <p className="truncate font-mono text-xs text-muted-foreground" translate="no">{category.slug}</p>
              </div>
              <span className={category.status === "active" ? "text-xs font-semibold text-emerald-700" : "text-xs text-muted-foreground"}>{categoryStatusLabels[category.status]}</span>
            </div>
            {category.description && <p className="mt-2 line-clamp-2 text-sm text-muted-foreground">{category.description}</p>}
            <div className="mt-3 flex justify-end gap-2 border-t pt-3">
              <Button variant="outline" size="sm" onClick={() => handleEditOpen(category)}><PencilIcon aria-hidden="true" /> Edit</Button>
              <Button variant="destructive" size="sm" onClick={() => handleDelete(category.id)}><TrashIcon aria-hidden="true" /> Archive</Button>
            </div>
          </article>
        ))}
        {treeCategories.length === 0 && <div className="rounded-md border border-dashed p-8 text-center text-sm text-muted-foreground">No categories defined yet.</div>}
      </div>

      <div className="hidden overflow-x-auto rounded-md border bg-background md:block">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Slug</TableHead>
              <TableHead>Category Name</TableHead>
              <TableHead>Description</TableHead>
              <TableHead>Sort Order</TableHead>
              <TableHead>Status</TableHead>
              <TableHead className="text-right">Actions</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {treeCategories.map((c) => (
              <TableRow key={c.id}>
                <TableCell className="font-mono text-xs">{c.slug}</TableCell>
                <TableCell className="font-medium text-sm">
                  <div className="flex items-center">
                    {c.depth > 0 && (
                      <span className="text-muted-foreground mr-1.5 font-mono select-none">
                        {"\u00A0".repeat((c.depth - 1) * 4)}└─
                      </span>
                    )}
                    {c.name}
                  </div>
                </TableCell>
                <TableCell className="text-sm max-w-xs truncate" title={c.description}>
                  {c.description || <span className="text-muted-foreground italic">No description</span>}
                </TableCell>
                <TableCell className="text-sm font-medium">{c.sort_order}</TableCell>
                <TableCell>
                  <span
                    className={`inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium border ${
                      c.status === "active"
                        ? "bg-emerald-50 text-emerald-700 border-emerald-200"
                        : "bg-zinc-50 text-zinc-600 border-zinc-200"
                    }`}
                  >
                    {categoryStatusLabels[c.status]}
                  </span>
                </TableCell>
                <TableCell>
                  <div className="flex justify-end gap-2">
                    <Button
                      variant="outline"
                      size="icon-xs"
                      onClick={() => handleEditOpen(c)}
                      title="Edit category"
                    >
                      <PencilIcon className="size-3" />
                      <span className="sr-only">Edit</span>
                    </Button>
                    <Button
                      variant="destructive"
                      size="icon-xs"
                      onClick={() => handleDelete(c.id)}
                      title="Archive category"
                    >
                      <TrashIcon className="size-3" />
                      <span className="sr-only">Archive</span>
                    </Button>
                  </div>
                </TableCell>
              </TableRow>
            ))}

            {treeCategories.length === 0 && (
              <TableRow>
                <TableCell
                  colSpan={6}
                  className="h-24 text-center text-muted-foreground text-sm"
                >
                  No categories defined yet.
                </TableCell>
              </TableRow>
            )}
          </TableBody>
        </Table>
      </div>

      {/* CREATE CATEGORY DIALOG */}
      <DialogPrimitive.Root open={isCreateOpen} onOpenChange={setIsCreateOpen}>
        <DialogPrimitive.Portal>
          <DialogPrimitive.Backdrop className="fixed inset-0 z-50 bg-black/20 backdrop-blur-xs transition-opacity duration-150" />
          <DialogPrimitive.Popup className="fixed top-1/2 left-1/2 z-50 grid w-[calc(100vw-2rem)] max-w-lg -translate-x-1/2 -translate-y-1/2 overflow-hidden rounded-lg border bg-background shadow-xl outline-none transition duration-150">
            <div className="flex items-start justify-between gap-4 border-b px-5 py-4">
              <DialogPrimitive.Title className="text-base font-semibold">
                Add Category
              </DialogPrimitive.Title>
              <DialogPrimitive.Close render={<Button variant="ghost" size="icon-sm" className="-mt-1 -mr-1" />}>
                <XIcon aria-hidden />
                <span className="sr-only">Close</span>
              </DialogPrimitive.Close>
            </div>

            <form onSubmit={handleCreateSubmit} className="p-5">
              <FieldGroup className="gap-4">
                <div className="grid gap-4 sm:grid-cols-2">
                  <Field data-invalid={Boolean(formState.fieldErrors?.name)}>
                    <FieldLabel htmlFor="cat-name">Category Name</FieldLabel>
                    <Input
                      id="cat-name"
                      name="name"
                      onChange={handleNameChange}
                      placeholder="e.g. Headwear"
                      disabled={isPending}
                      required
                    />
                    <FieldError
                      errors={formState.fieldErrors?.name?.map((message) => ({ message }))}
                    />
                  </Field>

                  <Field data-invalid={Boolean(formState.fieldErrors?.slug)}>
                    <FieldLabel htmlFor="cat-slug">Slug</FieldLabel>
                    <Input
                      id="cat-slug"
                      name="slug"
                      value={slug}
                      onChange={(e) => {
                        setSlug(e.target.value)
                        setIsSlugManuallyEdited(true)
                      }}
                      placeholder="e.g. headwear"
                      disabled={isPending}
                      required
                    />
                    <FieldError
                      errors={formState.fieldErrors?.slug?.map((message) => ({ message }))}
                    />
                  </Field>
                </div>

                <div className="grid gap-4 sm:grid-cols-2">
                  <Field data-invalid={Boolean(formState.fieldErrors?.parent_category_id)}>
                    <FieldLabel htmlFor="cat-parent">Parent Category (Optional)</FieldLabel>
                    <select
                      id="cat-parent"
                      name="parent_category_id"
                      className={selectClassName}
                      disabled={isPending}
                      defaultValue=""
                    >
                      <option value="">None (Root Category)</option>
                      {treeCategories.map((cat) => (
                        <option key={cat.id} value={cat.id}>
                          {"\u00A0".repeat(cat.depth * 2)}
                          {cat.depth > 0 ? "└─ " : ""}
                          {cat.name}
                        </option>
                      ))}
                    </select>
                    <FieldError
                      errors={formState.fieldErrors?.parent_category_id?.map((message) => ({ message }))}
                    />
                  </Field>

                  <Field data-invalid={Boolean(formState.fieldErrors?.sort_order)}>
                    <FieldLabel htmlFor="cat-sort">Sort Order</FieldLabel>
                    <Input
                      id="cat-sort"
                      name="sort_order"
                      type="number"
                      min="0"
                      step="1"
                      defaultValue={0}
                      disabled={isPending}
                      required
                    />
                    <FieldError
                      errors={formState.fieldErrors?.sort_order?.map((message) => ({ message }))}
                    />
                  </Field>
                </div>

                <Field data-invalid={Boolean(formState.fieldErrors?.description)}>
                  <FieldLabel htmlFor="cat-desc">Description (Optional)</FieldLabel>
                  <Textarea
                    id="cat-desc"
                    name="description"
                    placeholder="Short description of products in this category..."
                    disabled={isPending}
                    rows={3}
                  />
                  <FieldError
                    errors={formState.fieldErrors?.description?.map((message) => ({ message }))}
                  />
                </Field>
              </FieldGroup>

              {formState.message && (
                <p className="mt-4 rounded-md border border-amber-200 bg-amber-50 px-3 py-2 text-sm text-amber-900">
                  {formState.message}
                </p>
              )}

              <div className="mt-5 flex justify-end gap-3">
                <Button type="button" variant="outline" onClick={() => setIsCreateOpen(false)} disabled={isPending}>
                  Cancel
                </Button>
                <Button type="submit" disabled={isPending}>
                  {isPending && <Loader2Icon className="animate-spin" />}
                  Create Category
                </Button>
              </div>
            </form>
          </DialogPrimitive.Popup>
        </DialogPrimitive.Portal>
      </DialogPrimitive.Root>

      {/* EDIT CATEGORY DIALOG */}
      <DialogPrimitive.Root open={Boolean(editingCategory)} onOpenChange={(open) => {
        if (!open) setEditingCategory(null)
      }}>
        <DialogPrimitive.Portal>
          <DialogPrimitive.Backdrop className="fixed inset-0 z-50 bg-black/20 backdrop-blur-xs transition-opacity duration-150" />
          <DialogPrimitive.Popup className="fixed top-1/2 left-1/2 z-50 grid w-[calc(100vw-2rem)] max-w-lg -translate-x-1/2 -translate-y-1/2 overflow-hidden rounded-lg border bg-background shadow-xl outline-none transition duration-150">
            <div className="flex items-start justify-between gap-4 border-b px-5 py-4">
              <DialogPrimitive.Title className="text-base font-semibold">
                Edit Category: {editingCategory?.name}
              </DialogPrimitive.Title>
              <DialogPrimitive.Close render={<Button variant="ghost" size="icon-sm" className="-mt-1 -mr-1" />}>
                <XIcon aria-hidden />
                <span className="sr-only">Close</span>
              </DialogPrimitive.Close>
            </div>

            {editingCategory && (
              <form onSubmit={handleEditSubmit} className="p-5">
                <FieldGroup className="gap-4">
                  <div className="grid gap-4 sm:grid-cols-2">
                    <Field data-invalid={Boolean(formState.fieldErrors?.name)}>
                      <FieldLabel htmlFor="edit-cat-name">Category Name</FieldLabel>
                      <Input
                        id="edit-cat-name"
                        name="name"
                        defaultValue={editingCategory.name}
                        disabled={isPending}
                        required
                      />
                      <FieldError
                        errors={formState.fieldErrors?.name?.map((message) => ({ message }))}
                      />
                    </Field>

                    <Field data-invalid={Boolean(formState.fieldErrors?.slug)}>
                      <FieldLabel htmlFor="edit-cat-slug">Slug</FieldLabel>
                      <Input
                        id="edit-cat-slug"
                        name="slug"
                        defaultValue={editingCategory.slug}
                        disabled={isPending}
                        required
                      />
                      <FieldError
                        errors={formState.fieldErrors?.slug?.map((message) => ({ message }))}
                      />
                    </Field>
                  </div>

                  <Field data-invalid={Boolean(formState.fieldErrors?.parent_category_id)}>
                    <FieldLabel htmlFor="edit-cat-parent">Parent Category (Optional)</FieldLabel>
                    <select
                      id="edit-cat-parent"
                      name="parent_category_id"
                      className={selectClassName}
                      disabled={isPending}
                      defaultValue={editingCategory.parent_category_id ?? ""}
                    >
                      <option value="">None (Root Category)</option>
                      {treeCategories
                        .filter((cat) => {
                          const forbidden = new Set<string>([
                            editingCategory.id,
                            ...getDescendantIds(editingCategory.id, categories),
                          ])
                          return !forbidden.has(cat.id)
                        })
                        .map((cat) => (
                          <option key={cat.id} value={cat.id}>
                            {"\u00A0".repeat(cat.depth * 2)}
                            {cat.depth > 0 ? "└─ " : ""}
                            {cat.name}
                          </option>
                        ))}
                    </select>
                    <FieldError
                      errors={formState.fieldErrors?.parent_category_id?.map((message) => ({ message }))}
                    />
                  </Field>

                  <div className="grid gap-4 sm:grid-cols-2">
                    <Field data-invalid={Boolean(formState.fieldErrors?.sort_order)}>
                      <FieldLabel htmlFor="edit-cat-sort">Sort Order</FieldLabel>
                      <Input
                        id="edit-cat-sort"
                        name="sort_order"
                        type="number"
                        min="0"
                        step="1"
                        defaultValue={editingCategory.sort_order}
                        disabled={isPending}
                        required
                      />
                      <FieldError
                        errors={formState.fieldErrors?.sort_order?.map((message) => ({ message }))}
                      />
                    </Field>

                    <Field data-invalid={Boolean(formState.fieldErrors?.status)}>
                      <FieldLabel htmlFor="edit-cat-status">Status</FieldLabel>
                      <select
                        id="edit-cat-status"
                        name="status"
                        defaultValue={editingCategory.status}
                        className={selectClassName}
                        disabled={isPending}
                        required
                      >
                        {CATEGORY_STATUSES.map((status) => (
                          <option key={status} value={status}>
                            {categoryStatusLabels[status]}
                          </option>
                        ))}
                      </select>
                      <FieldError
                        errors={formState.fieldErrors?.status?.map((message) => ({ message }))}
                      />
                    </Field>
                  </div>

                  <Field data-invalid={Boolean(formState.fieldErrors?.description)}>
                    <FieldLabel htmlFor="edit-cat-desc">Description (Optional)</FieldLabel>
                    <Textarea
                      id="edit-cat-desc"
                      name="description"
                      defaultValue={editingCategory.description ?? ""}
                      disabled={isPending}
                      rows={3}
                    />
                    <FieldError
                      errors={formState.fieldErrors?.description?.map((message) => ({ message }))}
                    />
                  </Field>

                  <CategoryImageEditor category={editingCategory} onChange={setEditingCategory} />
                </FieldGroup>

                {formState.message && (
                  <p className="mt-4 rounded-md border border-amber-200 bg-amber-50 px-3 py-2 text-sm text-amber-900">
                    {formState.message}
                  </p>
                )}

                <div className="mt-5 flex justify-end gap-3">
                  <Button type="button" variant="outline" onClick={() => setEditingCategory(null)} disabled={isPending}>
                    Cancel
                  </Button>
                  <Button type="submit" disabled={isPending}>
                    {isPending && <Loader2Icon className="animate-spin" />}
                    Save Changes
                  </Button>
                </div>
              </form>
            )}
          </DialogPrimitive.Popup>
        </DialogPrimitive.Portal>
      </DialogPrimitive.Root>
    </div>
  )
}
