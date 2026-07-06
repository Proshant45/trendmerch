"use client"

import { Dialog as DialogPrimitive } from "@base-ui/react/dialog"
import {
  Loader2Icon,
  PencilIcon,
  PlusIcon,
  TrashIcon,
  XIcon,
} from "lucide-react"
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
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import {
  createVariantAction,
  deleteVariantAction,
  updateVariantAction,
} from "@/features/catalog/actions/catalog-actions"
import {
  initialCatalogFormState,
  type CatalogFormState,
} from "@/features/catalog/catalog-form-state"
import {
  T_SHIRT_TYPES,
  tshirtTypeLabels,
  type ProductVariant,
} from "@/lib/domain/catalog"

type VariantManagerProps = {
  productId: string
  variants: ProductVariant[]
  basePrice: number
}

const selectClassName =
  "h-8 w-full rounded-lg border border-input bg-transparent px-2.5 py-1 text-sm outline-none transition-colors focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 disabled:pointer-events-none disabled:opacity-50"

export function VariantManager({
  productId,
  variants,
  basePrice,
}: VariantManagerProps) {
  const [isCreateOpen, setIsCreateOpen] = useState(false)
  const [editingVariant, setEditingVariant] = useState<ProductVariant | null>(null)
  
  const [isPending, startTransition] = useTransition()
  const [formState, setFormState] = useState<CatalogFormState>(initialCatalogFormState)

  const handleCreateSubmit = async (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    const formData = new FormData(e.currentTarget)

    startTransition(async () => {
      const result = await createVariantAction(productId, initialCatalogFormState, formData)
      if (result.ok) {
        toast.success("Variant created successfully!")
        setIsCreateOpen(false)
        setFormState(initialCatalogFormState)
      } else {
        setFormState(result)
        toast.error(result.message || "Failed to create variant.")
      }
    })
  }

  const handleEditSubmit = async (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    if (!editingVariant) return
    const formData = new FormData(e.currentTarget)

    startTransition(async () => {
      const result = await updateVariantAction(productId, editingVariant.id, initialCatalogFormState, formData)
      if (result.ok) {
        toast.success("Variant updated successfully!")
        setEditingVariant(null)
        setFormState(initialCatalogFormState)
      } else {
        setFormState(result)
        toast.error(result.message || "Failed to update variant.")
      }
    })
  }

  const handleDelete = async (variantId: string) => {
    if (!confirm("Are you sure you want to delete this variant?")) return

    startTransition(async () => {
      try {
        await deleteVariantAction(productId, variantId)
        toast.success("Variant deleted successfully!")
      } catch (error) {
        console.error("Delete variant error:", error)
        toast.error("Failed to delete variant.")
      }
    })
  }

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between gap-3">
        <h3 className="text-lg font-semibold tracking-tight">Product Variants</h3>
        <Button size="sm" onClick={() => {
          setFormState(initialCatalogFormState)
          setIsCreateOpen(true)
        }}>
          <PlusIcon className="size-3.5" />
          Add Variant
        </Button>
      </div>

      <div className="overflow-hidden rounded-md border bg-background">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Type</TableHead>
              <TableHead>Size</TableHead>
              <TableHead>Color</TableHead>
              <TableHead>Price (BDT)</TableHead>
              <TableHead>Stock / Available</TableHead>
              <TableHead>Status</TableHead>
              <TableHead className="text-right">Actions</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {variants.map((v) => (
              <TableRow key={v.id}>
                <TableCell className="font-medium text-sm">
                  {tshirtTypeLabels[v.tshirt_type]}
                </TableCell>
                <TableCell className="font-mono text-sm">{v.size}</TableCell>
                <TableCell>
                  <div className="flex items-center gap-2">
                    {v.color_hex && (
                      <div
                        className="size-3.5 shrink-0 rounded-full border border-border shadow-xs"
                        style={{ backgroundColor: v.color_hex }}
                      />
                    )}
                    <span className="text-sm">{v.color_name}</span>
                  </div>
                </TableCell>
                <TableCell className="text-sm">
                  {v.price_override ? (
                    <div className="flex items-center gap-1.5">
                      <span className="font-semibold text-emerald-700">৳{v.resolved_price}</span>
                      <span className="text-xs text-muted-foreground line-through">৳{basePrice}</span>
                    </div>
                  ) : (
                    <span>৳{v.resolved_price}</span>
                  )}
                </TableCell>
                <TableCell className="text-sm">
                  <span className="font-medium">{v.stock_quantity}</span>
                  <span className="mx-1 text-muted-foreground text-xs">/</span>
                  <span className="text-muted-foreground">{v.available_stock} available</span>
                </TableCell>
                <TableCell>
                  <span
                    className={`inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium border ${
                      v.active
                        ? "bg-emerald-50 text-emerald-700 border-emerald-200"
                        : "bg-zinc-50 text-zinc-600 border-zinc-200"
                    }`}
                  >
                    {v.active ? "Active" : "Inactive"}
                  </span>
                </TableCell>
                <TableCell>
                  <div className="flex justify-end gap-2">
                    <Button
                      variant="outline"
                      size="icon-xs"
                      onClick={() => {
                        setFormState(initialCatalogFormState)
                        setEditingVariant(v)
                      }}
                      title="Edit variant"
                    >
                      <PencilIcon className="size-3" />
                      <span className="sr-only">Edit</span>
                    </Button>
                    <Button
                      variant="destructive"
                      size="icon-xs"
                      onClick={() => handleDelete(v.id)}
                      title="Delete variant"
                    >
                      <TrashIcon className="size-3" />
                      <span className="sr-only">Delete</span>
                    </Button>
                  </div>
                </TableCell>
              </TableRow>
            ))}

            {variants.length === 0 && (
              <TableRow>
                <TableCell
                  colSpan={7}
                  className="h-24 text-center text-muted-foreground text-sm"
                >
                  No variants defined for this product yet.
                </TableCell>
              </TableRow>
            )}
          </TableBody>
        </Table>
      </div>

      {/* CREATE VARIANT DIALOG */}
      <DialogPrimitive.Root open={isCreateOpen} onOpenChange={setIsCreateOpen}>
        <DialogPrimitive.Portal>
          <DialogPrimitive.Backdrop className="fixed inset-0 z-50 bg-black/20 backdrop-blur-xs transition-opacity duration-150" />
          <DialogPrimitive.Popup className="fixed top-1/2 left-1/2 z-50 grid w-[calc(100vw-2rem)] max-w-lg -translate-x-1/2 -translate-y-1/2 overflow-hidden rounded-lg border bg-background shadow-xl outline-none transition duration-150">
            <div className="flex items-start justify-between gap-4 border-b px-5 py-4">
              <DialogPrimitive.Title className="text-base font-semibold">
                Add Product Variant
              </DialogPrimitive.Title>
              <DialogPrimitive.Close render={<Button variant="ghost" size="icon-sm" className="-mt-1 -mr-1" />}>
                <XIcon aria-hidden />
                <span className="sr-only">Close</span>
              </DialogPrimitive.Close>
            </div>
            
            <form onSubmit={handleCreateSubmit} className="p-5">
              <FieldGroup className="gap-4">
                <div className="grid gap-4 sm:grid-cols-2">
                  <Field data-invalid={Boolean(formState.fieldErrors?.tshirt_type)}>
                    <FieldLabel htmlFor="var-type">Fit / Type</FieldLabel>
                    <select
                      id="var-type"
                      name="tshirt_type"
                      defaultValue="regular"
                      className={selectClassName}
                      disabled={isPending}
                      required
                    >
                      {T_SHIRT_TYPES.map((type) => (
                        <option key={type} value={type}>
                          {tshirtTypeLabels[type]}
                        </option>
                      ))}
                    </select>
                    <FieldError
                      errors={formState.fieldErrors?.tshirt_type?.map((message) => ({ message }))}
                    />
                  </Field>

                  <Field data-invalid={Boolean(formState.fieldErrors?.size)}>
                    <FieldLabel htmlFor="var-size">Size</FieldLabel>
                    <Input
                      id="var-size"
                      name="size"
                      placeholder="e.g. M, L, XL"
                      disabled={isPending}
                      required
                    />
                    <FieldError
                      errors={formState.fieldErrors?.size?.map((message) => ({ message }))}
                    />
                  </Field>
                </div>

                <div className="grid gap-4 sm:grid-cols-2">
                  <Field data-invalid={Boolean(formState.fieldErrors?.color_name)}>
                    <FieldLabel htmlFor="var-color">Color Name</FieldLabel>
                    <Input
                      id="var-color"
                      name="color_name"
                      placeholder="e.g. Royal Blue"
                      disabled={isPending}
                      required
                    />
                    <FieldError
                      errors={formState.fieldErrors?.color_name?.map((message) => ({ message }))}
                    />
                  </Field>

                  <Field data-invalid={Boolean(formState.fieldErrors?.color_hex)}>
                    <FieldLabel htmlFor="var-hex">Color Hex (Optional)</FieldLabel>
                    <Input
                      id="var-hex"
                      name="color_hex"
                      placeholder="e.g. #0000FF"
                      disabled={isPending}
                    />
                    <FieldError
                      errors={formState.fieldErrors?.color_hex?.map((message) => ({ message }))}
                    />
                  </Field>
                </div>

                <div className="grid gap-4 sm:grid-cols-2">
                  <Field data-invalid={Boolean(formState.fieldErrors?.price_override)}>
                    <FieldLabel htmlFor="var-price">Price Override (Optional BDT)</FieldLabel>
                    <Input
                      id="var-price"
                      name="price_override"
                      type="number"
                      min="0"
                      step="1"
                      placeholder={`Default: ৳${basePrice}`}
                      disabled={isPending}
                    />
                    <FieldError
                      errors={formState.fieldErrors?.price_override?.map((message) => ({ message }))}
                    />
                  </Field>

                  <Field data-invalid={Boolean(formState.fieldErrors?.stock_quantity)}>
                    <FieldLabel htmlFor="var-stock">Stock Quantity</FieldLabel>
                    <Input
                      id="var-stock"
                      name="stock_quantity"
                      type="number"
                      min="0"
                      step="1"
                      defaultValue={0}
                      disabled={isPending}
                      required
                    />
                    <FieldError
                      errors={formState.fieldErrors?.stock_quantity?.map((message) => ({ message }))}
                    />
                  </Field>
                </div>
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
                  Create Variant
                </Button>
              </div>
            </form>
          </DialogPrimitive.Popup>
        </DialogPrimitive.Portal>
      </DialogPrimitive.Root>

      {/* EDIT VARIANT DIALOG */}
      <DialogPrimitive.Root open={Boolean(editingVariant)} onOpenChange={(open) => {
        if (!open) setEditingVariant(null)
      }}>
        <DialogPrimitive.Portal>
          <DialogPrimitive.Backdrop className="fixed inset-0 z-50 bg-black/20 backdrop-blur-xs transition-opacity duration-150" />
          <DialogPrimitive.Popup className="fixed top-1/2 left-1/2 z-50 grid w-[calc(100vw-2rem)] max-w-lg -translate-x-1/2 -translate-y-1/2 overflow-hidden rounded-lg border bg-background shadow-xl outline-none transition duration-150">
            <div className="flex items-start justify-between gap-4 border-b px-5 py-4">
              <DialogPrimitive.Title className="text-base font-semibold">
                Edit Variant: {editingVariant?.size} - {editingVariant?.color_name}
              </DialogPrimitive.Title>
              <DialogPrimitive.Close render={<Button variant="ghost" size="icon-sm" className="-mt-1 -mr-1" />}>
                <XIcon aria-hidden />
                <span className="sr-only">Close</span>
              </DialogPrimitive.Close>
            </div>
            
            {editingVariant && (
              <form onSubmit={handleEditSubmit} className="p-5">
                <FieldGroup className="gap-4">
                  <div className="grid gap-4 sm:grid-cols-2">
                    <Field data-invalid={Boolean(formState.fieldErrors?.tshirt_type)}>
                      <FieldLabel htmlFor="edit-type">Fit / Type</FieldLabel>
                      <select
                        id="edit-type"
                        name="tshirt_type"
                        defaultValue={editingVariant.tshirt_type}
                        className={selectClassName}
                        disabled={isPending}
                        required
                      >
                        {T_SHIRT_TYPES.map((type) => (
                          <option key={type} value={type}>
                            {tshirtTypeLabels[type]}
                          </option>
                        ))}
                      </select>
                      <FieldError
                        errors={formState.fieldErrors?.tshirt_type?.map((message) => ({ message }))}
                      />
                    </Field>

                    <Field data-invalid={Boolean(formState.fieldErrors?.size)}>
                      <FieldLabel htmlFor="edit-size">Size</FieldLabel>
                      <Input
                        id="edit-size"
                        name="size"
                        defaultValue={editingVariant.size}
                        disabled={isPending}
                        required
                      />
                      <FieldError
                        errors={formState.fieldErrors?.size?.map((message) => ({ message }))}
                      />
                    </Field>
                  </div>

                  <div className="grid gap-4 sm:grid-cols-2">
                    <Field data-invalid={Boolean(formState.fieldErrors?.color_name)}>
                      <FieldLabel htmlFor="edit-color">Color Name</FieldLabel>
                      <Input
                        id="edit-color"
                        name="color_name"
                        defaultValue={editingVariant.color_name}
                        disabled={isPending}
                        required
                      />
                      <FieldError
                        errors={formState.fieldErrors?.color_name?.map((message) => ({ message }))}
                      />
                    </Field>

                    <Field data-invalid={Boolean(formState.fieldErrors?.color_hex)}>
                      <FieldLabel htmlFor="edit-hex">Color Hex (Optional)</FieldLabel>
                      <Input
                        id="edit-hex"
                        name="color_hex"
                        defaultValue={editingVariant.color_hex ?? ""}
                        disabled={isPending}
                      />
                      <FieldError
                        errors={formState.fieldErrors?.color_hex?.map((message) => ({ message }))}
                      />
                    </Field>
                  </div>

                  <div className="grid gap-4 sm:grid-cols-2">
                    <Field data-invalid={Boolean(formState.fieldErrors?.price_override)}>
                      <FieldLabel htmlFor="edit-price">Price Override (Optional BDT)</FieldLabel>
                      <Input
                        id="edit-price"
                        name="price_override"
                        type="number"
                        min="0"
                        step="1"
                        defaultValue={editingVariant.price_override ?? ""}
                        placeholder={`Default: ৳${basePrice}`}
                        disabled={isPending}
                      />
                      <FieldError
                        errors={formState.fieldErrors?.price_override?.map((message) => ({ message }))}
                      />
                    </Field>

                    <Field data-invalid={Boolean(formState.fieldErrors?.stock_quantity)}>
                      <FieldLabel htmlFor="edit-stock">Stock Quantity</FieldLabel>
                      <Input
                        id="edit-stock"
                        name="stock_quantity"
                        type="number"
                        min="0"
                        step="1"
                        defaultValue={editingVariant.stock_quantity}
                        disabled={isPending}
                        required
                      />
                      <FieldError
                        errors={formState.fieldErrors?.stock_quantity?.map((message) => ({ message }))}
                      />
                    </Field>
                  </div>

                  <Field className="flex flex-row items-center gap-2 pt-2">
                    <input
                      id="edit-active"
                      name="active"
                      type="checkbox"
                      value="true"
                      defaultChecked={editingVariant.active}
                      className="size-4 rounded-sm border-border bg-transparent outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
                      disabled={isPending}
                    />
                    <FieldLabel htmlFor="edit-active" className="select-none font-medium">Active variant (available for sale)</FieldLabel>
                  </Field>
                </FieldGroup>

                {formState.message && (
                  <p className="mt-4 rounded-md border border-amber-200 bg-amber-50 px-3 py-2 text-sm text-amber-900">
                    {formState.message}
                  </p>
                )}

                <div className="mt-5 flex justify-end gap-3">
                  <Button type="button" variant="outline" onClick={() => setEditingVariant(null)} disabled={isPending}>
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
