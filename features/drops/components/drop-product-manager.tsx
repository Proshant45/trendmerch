"use client"

import { useState, useTransition } from "react"
import {
  CheckIcon,
  ChevronDownIcon,
  ChevronRightIcon,
  Edit2Icon,
  Loader2Icon,
  PlusIcon,
  Trash2Icon,
  XIcon,
} from "lucide-react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import type { Product } from "@/lib/domain/catalog"
import type { DropProduct, DropStatus } from "@/lib/domain/drops"
import { canAddRemoveProducts, canEditDropProduct } from "@/lib/domain/drops"
import {
  addDropProductAction,
  removeDropProductAction,
  updateDropProductAction,
  restoreReadyStockAction,
} from "@/features/drops/actions/drops-actions"
import { DropVariantManager } from "@/features/drops/components/drop-variant-manager"

type DropProductManagerProps = {
  dropId: string
  dropStatus: DropStatus
  dropProducts: DropProduct[]
  catalogProducts: Product[]
  canRestoreReadyStock?: boolean
}

export function DropProductManager({
  dropId,
  dropStatus,
  dropProducts,
  catalogProducts,
  canRestoreReadyStock = false,
}: DropProductManagerProps) {
  const [isPending, startTransition] = useTransition()
  const [selectedProductId, setSelectedProductId] = useState("")
  const [newProductionMinimum, setNewProductionMinimum] = useState("")
  const [editingId, setEditingId] = useState<string | null>(null)
  const [expandedId, setExpandedId] = useState<string | null>(
    dropProducts.find((product) => !product.variants?.length)?.id ?? null,
  )
  const [editMinimum, setEditMinimum] = useState("")
  const [editSortOrder, setEditSortOrder] = useState("")
  const [editFeatured, setEditFeatured] = useState(false)

  const isAddRemoveAllowed = canAddRemoveProducts(dropStatus)
  const isEditAllowed = canEditDropProduct(dropStatus)
  const productById = new Map(catalogProducts.map((product) => [product.id, product]))
  const selectedProductIds = new Set(dropProducts.map((product) => product.product_id))
  const availableProducts = catalogProducts.filter(
    (product) => product.status === "active" && !selectedProductIds.has(product.id),
  )

  function handleAddProduct() {
    const minimum = Number(newProductionMinimum)
    if (!selectedProductId) {
      toast.error("Select a storefront-ready product.")
      return
    }
    if (!Number.isInteger(minimum) || minimum < 1) {
      toast.error("Production minimum must be at least 1 unit.")
      return
    }

    startTransition(async () => {
      const result = await addDropProductAction(dropId, selectedProductId, minimum)
      if (!result.ok) {
        toast.error(result.message)
        return
      }
      toast.success(result.message)
      setSelectedProductId("")
      setNewProductionMinimum("")
    })
  }

  function startEdit(product: DropProduct) {
    setEditingId(product.id)
    setEditMinimum(product.production_minimum?.toString() ?? "")
    setEditSortOrder(product.sort_order.toString())
    setEditFeatured(product.featured)
  }

  function saveEdit(dropProductId: string) {
    const productionMinimum = Number(editMinimum)
    const sortOrder = Number(editSortOrder)
    if (!Number.isInteger(productionMinimum) || productionMinimum < 1) {
      toast.error("Production minimum must be at least 1 unit.")
      return
    }
    if (!Number.isInteger(sortOrder) || sortOrder < 0) {
      toast.error("Sort order must be zero or greater.")
      return
    }

    startTransition(async () => {
      const result = await updateDropProductAction(dropProductId, dropId, {
        production_minimum: productionMinimum,
        sort_order: sortOrder,
        featured: editFeatured,
      })
      if (!result.ok) {
        toast.error(result.message)
        return
      }
      toast.success(result.message)
      setEditingId(null)
    })
  }

  function removeProduct(dropProductId: string) {
    if (!confirm("Remove this product and all of its selected preorder variants?")) {
      return
    }
    startTransition(async () => {
      const result = await removeDropProductAction(dropProductId, dropId)
      if (!result.ok) {
        toast.error(result.message)
        return
      }
      toast.success(result.message)
    })
  }

  function restoreReadyStock(productId: string) {
    if (!confirm("Restore unallocated surplus from this production run to ready stock?")) return
    startTransition(async () => {
      const result = await restoreReadyStockAction(dropId, productId)
      if (result.ok) toast.success(result.message)
      else toast.error(result.message)
    })
  }

  return (
    <div className="grid gap-5">
      <div className="overflow-hidden rounded-md border bg-background">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Product</TableHead>
              <TableHead>Selected variants</TableHead>
              <TableHead>Production minimum</TableHead>
              <TableHead>Featured</TableHead>
              <TableHead>Sort</TableHead>
              {(isEditAllowed || isAddRemoveAllowed) && (
                <TableHead className="text-right">Actions</TableHead>
              )}
            </TableRow>
          </TableHeader>
          <TableBody>
            {dropProducts.map((dropProduct) => {
              const isEditing = editingId === dropProduct.id
              const isExpanded = expandedId === dropProduct.id
              const product = productById.get(dropProduct.product_id)
              const variantCount = dropProduct.variants?.length ?? 0

              return (
                <ProductRows
                  key={dropProduct.id}
                  dropId={dropId}
                  dropProduct={dropProduct}
                  catalogProduct={product}
                  isEditing={isEditing}
                  isExpanded={isExpanded}
                  isPending={isPending}
                  isEditAllowed={isEditAllowed}
                  isAddRemoveAllowed={isAddRemoveAllowed}
                  editMinimum={editMinimum}
                  editSortOrder={editSortOrder}
                  editFeatured={editFeatured}
                  variantCount={variantCount}
                  onMinimumChange={setEditMinimum}
                  onSortOrderChange={setEditSortOrder}
                  onFeaturedChange={setEditFeatured}
                  onEdit={() => startEdit(dropProduct)}
                  onCancelEdit={() => setEditingId(null)}
                  onSave={() => saveEdit(dropProduct.id)}
                  onRemove={() => removeProduct(dropProduct.id)}
                  onToggleVariants={() => setExpandedId(isExpanded ? null : dropProduct.id)}
                />
              )
            })}
            {dropProducts.length === 0 && (
              <TableRow>
                <TableCell colSpan={6} className="h-24 text-center text-muted-foreground">
                  Add a storefront-ready product, then select its preorder variants and terms.
                </TableCell>
              </TableRow>
            )}
          </TableBody>
        </Table>
      </div>

      {canRestoreReadyStock && dropProducts.length > 0 && (
        <section className="rounded-md border p-4">
          <h3 className="text-sm font-semibold">Ready-stock restoration</h3>
          <p className="mt-1 text-xs text-muted-foreground">Move remaining accepted production surplus into sellable inventory once per product.</p>
          <div className="mt-3 flex flex-wrap gap-2">
            {dropProducts.map((dropProduct) => (
              <Button key={dropProduct.id} size="sm" variant="outline" disabled={isPending} onClick={() => restoreReadyStock(dropProduct.product_id)}>
                Restore {dropProduct.product_name}
              </Button>
            ))}
          </div>
        </section>
      )}

      {isAddRemoveAllowed && (
        <section className="rounded-md border bg-muted/40 p-4" aria-labelledby="add-drop-product">
          <div className="mb-3 grid gap-0.5">
            <h3 id="add-drop-product" className="text-sm font-semibold">Add product</h3>
            <p className="text-xs text-muted-foreground">Only active catalog products can be committed to a preorder drop.</p>
          </div>
          <div className="flex flex-wrap items-end gap-3">
            <label className="grid min-w-[15rem] flex-1 gap-1.5 text-xs font-medium text-muted-foreground" htmlFor="select-product">
              Product
              <select
                id="select-product"
                value={selectedProductId}
                onChange={(event) => setSelectedProductId(event.target.value)}
                disabled={isPending || availableProducts.length === 0}
                className="h-9 rounded-md border border-input bg-background px-3 text-sm text-foreground"
              >
                <option value="">Select a product…</option>
                {availableProducts.map((product) => (
                  <option key={product.id} value={product.id}>{product.name}</option>
                ))}
              </select>
            </label>
            <label className="grid w-40 gap-1.5 text-xs font-medium text-muted-foreground" htmlFor="production-minimum">
              Minimum units
              <Input
                id="production-minimum"
                min={1}
                type="number"
                value={newProductionMinimum}
                onChange={(event) => setNewProductionMinimum(event.target.value)}
                disabled={isPending || !selectedProductId}
                placeholder="e.g. 24"
              />
            </label>
            <Button onClick={handleAddProduct} disabled={isPending || !selectedProductId} className="h-9">
              {isPending ? <Loader2Icon className="size-4 animate-spin" /> : <PlusIcon className="size-4" />}
              Add product
            </Button>
          </div>
        </section>
      )}
    </div>
  )
}

function ProductRows({
  dropId,
  dropProduct,
  catalogProduct,
  isEditing,
  isExpanded,
  isPending,
  isEditAllowed,
  isAddRemoveAllowed,
  editMinimum,
  editSortOrder,
  editFeatured,
  variantCount,
  onMinimumChange,
  onSortOrderChange,
  onFeaturedChange,
  onEdit,
  onCancelEdit,
  onSave,
  onRemove,
  onToggleVariants,
}: {
  dropId: string
  dropProduct: DropProduct
  catalogProduct?: Product
  isEditing: boolean
  isExpanded: boolean
  isPending: boolean
  isEditAllowed: boolean
  isAddRemoveAllowed: boolean
  editMinimum: string
  editSortOrder: string
  editFeatured: boolean
  variantCount: number
  onMinimumChange: (value: string) => void
  onSortOrderChange: (value: string) => void
  onFeaturedChange: (value: boolean) => void
  onEdit: () => void
  onCancelEdit: () => void
  onSave: () => void
  onRemove: () => void
  onToggleVariants: () => void
}) {
  return (
    <>
      <TableRow>
        <TableCell className="font-medium">{dropProduct.product_name}</TableCell>
        <TableCell>
          <Button variant="ghost" size="sm" onClick={onToggleVariants} className="-ml-2 font-mono text-xs">
            {isExpanded ? <ChevronDownIcon /> : <ChevronRightIcon />}
            {variantCount} selected
          </Button>
        </TableCell>
        <TableCell>
          {isEditing ? (
            <Input min={1} type="number" value={editMinimum} onChange={(event) => onMinimumChange(event.target.value)} className="h-8 w-24" />
          ) : (
            <span className="font-mono text-sm">{dropProduct.production_minimum ?? "—"}</span>
          )}
        </TableCell>
        <TableCell>
          {isEditing ? (
            <input aria-label="Featured product" checked={editFeatured} type="checkbox" onChange={(event) => onFeaturedChange(event.target.checked)} className="size-4 accent-primary" />
          ) : dropProduct.featured ? "Yes" : "—"}
        </TableCell>
        <TableCell>
          {isEditing ? (
            <Input min={0} type="number" value={editSortOrder} onChange={(event) => onSortOrderChange(event.target.value)} className="h-8 w-20" />
          ) : dropProduct.sort_order}
        </TableCell>
        {(isEditAllowed || isAddRemoveAllowed) && (
          <TableCell className="text-right">
            <div className="flex justify-end gap-1">
              {isEditing ? (
                <>
                  <Button aria-label="Save product changes" size="icon-sm" variant="outline" onClick={onSave} disabled={isPending}><CheckIcon /></Button>
                  <Button aria-label="Cancel product changes" size="icon-sm" variant="ghost" onClick={onCancelEdit} disabled={isPending}><XIcon /></Button>
                </>
              ) : (
                <>
                  {isEditAllowed && <Button size="sm" variant="outline" onClick={onEdit} disabled={isPending}><Edit2Icon /> Edit</Button>}
                  {isAddRemoveAllowed && <Button aria-label="Remove product" size="icon-sm" variant="destructive" onClick={onRemove} disabled={isPending}><Trash2Icon /></Button>}
                </>
              )}
            </div>
          </TableCell>
        )}
      </TableRow>
      {isExpanded && (
        <TableRow className="bg-muted/35 hover:bg-muted/35">
          <TableCell colSpan={6} className="p-4">
            {catalogProduct ? (
              <DropVariantManager
                catalogProduct={catalogProduct}
                dropId={dropId}
                dropProduct={dropProduct}
                editable={isEditAllowed}
              />
            ) : (
              <p className="text-sm text-muted-foreground">This catalog product is unavailable for variant configuration.</p>
            )}
          </TableCell>
        </TableRow>
      )}
    </>
  )
}
