"use client"

import { useState, useTransition } from "react"
import { Loader2Icon, PlusIcon, Trash2Icon, Edit2Icon, CheckIcon, XIcon } from "lucide-react"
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
  updateDropProductAction,
  removeDropProductAction,
} from "@/features/drops/actions/drops-actions"

type DropProductManagerProps = {
  dropId: string
  dropStatus: DropStatus
  dropProducts: DropProduct[]
  catalogProducts: Product[]
}

export function DropProductManager({
  dropId,
  dropStatus,
  dropProducts,
  catalogProducts,
}: DropProductManagerProps) {
  const [isPending, startTransition] = useTransition()
  
  // Local state for adding product
  const [selectedProductId, setSelectedProductId] = useState("")
  const [newDropPrice, setNewDropPrice] = useState("")
  
  // Local state for inline editing
  const [editingId, setEditingId] = useState<string | null>(null)
  const [editPrice, setEditPrice] = useState("")
  const [editSortOrder, setEditSortOrder] = useState("")
  const [editFeatured, setEditFeatured] = useState(false)

  const isAddRemoveAllowed = canAddRemoveProducts(dropStatus)
  const isEditAllowed = canEditDropProduct(dropStatus)

  // Filter out products already in the drop
  const dropProductIds = new Set(dropProducts.map((p) => p.product_id))
  const availableProducts = catalogProducts.filter(
    (p) => !dropProductIds.has(p.id) && p.status !== "archived"
  )

  const handleAddProduct = () => {
    if (!selectedProductId) {
      toast.error("Please select a product.")
      return
    }

    const price = newDropPrice ? Number(newDropPrice) : undefined
    if (price !== undefined && (isNaN(price) || price < 0)) {
      toast.error("Price must be a valid positive number.")
      return
    }

    startTransition(async () => {
      const res = await addDropProductAction(dropId, selectedProductId, price)
      if (res.ok) {
        toast.success(res.message)
        setSelectedProductId("")
        setNewDropPrice("")
      } else {
        toast.error(res.message)
      }
    })
  }

  const handleStartEdit = (dp: DropProduct) => {
    setEditingId(dp.id)
    setEditPrice(dp.drop_price_bdt?.toString() ?? "")
    setEditSortOrder(dp.sort_order.toString())
    setEditFeatured(dp.featured)
  }

  const handleSaveEdit = (dpId: string) => {
    const price = editPrice ? Number(editPrice) : null
    if (price !== null && (isNaN(price) || price < 0)) {
      toast.error("Price must be a valid positive number.")
      return
    }

    const sortOrder = Number(editSortOrder)
    if (isNaN(sortOrder) || sortOrder < 0) {
      toast.error("Sort order must be a valid number.")
      return
    }

    startTransition(async () => {
      const res = await updateDropProductAction(dpId, dropId, {
        drop_price_bdt: price,
        sort_order: sortOrder,
        featured: editFeatured,
      })
      if (res.ok) {
        toast.success(res.message)
        setEditingId(null)
      } else {
        toast.error(res.message)
      }
    })
  }

  const handleRemoveProduct = (dpId: string) => {
    if (!confirm("Are you sure you want to remove this product from the drop?")) {
      return
    }

    startTransition(async () => {
      const res = await removeDropProductAction(dpId, dropId)
      if (res.ok) {
        toast.success(res.message)
      } else {
        toast.error(res.message)
      }
    })
  }

  return (
    <div className="grid gap-6">
      {/* Product List Table */}
      <div className="overflow-hidden rounded-md border bg-background">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Product Name</TableHead>
              <TableHead>Base Price</TableHead>
              <TableHead>Drop Price</TableHead>
              <TableHead>Featured</TableHead>
              <TableHead>Sort Order</TableHead>
              {isEditAllowed && <TableHead className="text-right">Actions</TableHead>}
            </TableRow>
          </TableHeader>
          <TableBody>
            {dropProducts.map((dp) => {
              const isEditing = editingId === dp.id

              return (
                <TableRow key={dp.id}>
                  <TableCell className="font-medium">
                    {dp.product_name}
                  </TableCell>
                  <TableCell>৳{dp.base_price}</TableCell>
                  <TableCell>
                    {isEditing ? (
                      <Input
                        type="number"
                        min={0}
                        value={editPrice}
                        onChange={(e) => setEditPrice(e.target.value)}
                        className="h-8 w-24"
                        placeholder={`৳${dp.base_price}`}
                      />
                    ) : (
                      dp.drop_price_bdt !== null && dp.drop_price_bdt !== undefined ? (
                        <span className="font-semibold text-emerald-600">৳{dp.drop_price_bdt}</span>
                      ) : (
                        <span className="text-muted-foreground italic">Use base price (৳{dp.base_price})</span>
                      )
                    )}
                  </TableCell>
                  <TableCell>
                    {isEditing ? (
                      <input
                        type="checkbox"
                        checked={editFeatured}
                        onChange={(e) => setEditFeatured(e.target.checked)}
                        className="size-4 rounded border-gray-300 text-indigo-600 focus:ring-indigo-500"
                      />
                    ) : (
                      dp.featured ? (
                        <span className="inline-flex items-center rounded-md bg-amber-50 px-2 py-1 text-xs font-medium text-amber-800 ring-1 ring-inset ring-amber-600/20">
                          Featured
                        </span>
                      ) : (
                        "-"
                      )
                    )}
                  </TableCell>
                  <TableCell>
                    {isEditing ? (
                      <Input
                        type="number"
                        min={0}
                        value={editSortOrder}
                        onChange={(e) => setEditSortOrder(e.target.value)}
                        className="h-8 w-20"
                      />
                    ) : (
                      dp.sort_order
                    )}
                  </TableCell>
                  {isEditAllowed && (
                    <TableCell className="text-right">
                      <div className="flex justify-end gap-2">
                        {isEditing ? (
                          <>
                            <Button
                              variant="outline"
                              size="sm"
                              onClick={() => handleSaveEdit(dp.id)}
                              disabled={isPending}
                            >
                              <CheckIcon className="size-3" />
                            </Button>
                            <Button
                              variant="ghost"
                              size="sm"
                              onClick={() => setEditingId(null)}
                              disabled={isPending}
                            >
                              <XIcon className="size-3" />
                            </Button>
                          </>
                        ) : (
                          <>
                            <Button
                              variant="outline"
                              size="sm"
                              onClick={() => handleStartEdit(dp)}
                              disabled={isPending}
                            >
                              <Edit2Icon className="size-3 mr-1" />
                              Edit
                            </Button>
                            {isAddRemoveAllowed && (
                              <Button
                                variant="destructive"
                                size="sm"
                                onClick={() => handleRemoveProduct(dp.id)}
                                disabled={isPending}
                              >
                                <Trash2Icon className="size-3" />
                              </Button>
                            )}
                          </>
                        )}
                      </div>
                    </TableCell>
                  )}
                </TableRow>
              )
            })}

            {dropProducts.length === 0 && (
              <TableRow>
                <TableCell
                  colSpan={isEditAllowed ? 6 : 5}
                  className="h-24 text-center text-muted-foreground"
                >
                  No products in this drop yet.
                </TableCell>
              </TableRow>
            )}
          </TableBody>
        </Table>
      </div>

      {/* Add Product section */}
      {isAddRemoveAllowed && (
        <div className="rounded-md border p-4 bg-muted/40">
          <h4 className="text-sm font-semibold mb-3">Add Product to Drop</h4>
          <div className="flex flex-wrap items-end gap-4">
            <div className="grid gap-1.5 flex-1 min-w-[200px]">
              <label htmlFor="select-product" className="text-xs font-medium text-muted-foreground">
                Product
              </label>
              <select
                id="select-product"
                value={selectedProductId}
                onChange={(e) => setSelectedProductId(e.target.value)}
                disabled={isPending || availableProducts.length === 0}
                className="h-9 rounded-md border border-input bg-transparent px-3 py-1 text-sm shadow-sm transition-colors focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
              >
                <option value="">Select a product...</option>
                {availableProducts.map((p) => (
                  <option key={p.id} value={p.id}>
                    {p.name} (Base: ৳{p.base_price})
                  </option>
                ))}
              </select>
            </div>
            <div className="grid gap-1.5 w-32">
              <label htmlFor="new-drop-price" className="text-xs font-medium text-muted-foreground">
                Drop Price Override (৳)
              </label>
              <Input
                id="new-drop-price"
                type="number"
                min={0}
                value={newDropPrice}
                onChange={(e) => setNewDropPrice(e.target.value)}
                disabled={isPending || !selectedProductId}
                placeholder="Optional"
                className="h-9"
              />
            </div>
            <Button
              onClick={handleAddProduct}
              disabled={isPending || !selectedProductId}
              className="h-9"
            >
              {isPending ? (
                <Loader2Icon className="size-4 animate-spin mr-1" />
              ) : (
                <PlusIcon className="size-4 mr-1" />
              )}
              Add to Drop
            </Button>
          </div>
          {availableProducts.length === 0 && (
            <p className="text-xs text-muted-foreground mt-2">
              No additional active products available to add.
            </p>
          )}
        </div>
      )}
    </div>
  )
}
