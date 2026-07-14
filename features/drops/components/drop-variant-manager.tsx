"use client"

import { useState, useTransition } from "react"
import { CheckIcon, Edit2Icon, Loader2Icon, PlusIcon, Trash2Icon, XIcon } from "lucide-react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"
import {
  addDropVariantAction,
  removeDropVariantAction,
  updateDropVariantAction,
} from "@/features/drops/actions/drops-actions"
import type { Product, ProductVariant } from "@/lib/domain/catalog"
import type { DropProduct, DropVariant } from "@/lib/domain/drops"
import { formatBDT, poishaToTaka } from "@/lib/format/money"

export function DropVariantManager({
  catalogProduct,
  dropId,
  dropProduct,
  editable,
}: {
  catalogProduct: Product
  dropId: string
  dropProduct: DropProduct
  editable: boolean
}) {
  const [isPending, startTransition] = useTransition()
  const [selectedVariantId, setSelectedVariantId] = useState("")
  const [preorderPrice, setPreorderPrice] = useState("")
  const [requiredAdvance, setRequiredAdvance] = useState("")
  const [editingId, setEditingId] = useState<string | null>(null)
  const [editPrice, setEditPrice] = useState("")
  const [editAdvance, setEditAdvance] = useState("")
  const selectedVariantIds = new Set((dropProduct.variants ?? []).map((variant) => variant.variant_id))
  const availableVariants = (catalogProduct.variants ?? []).filter(
    (variant) => variant.active && !selectedVariantIds.has(variant.id),
  )

  function selectVariant(variantId: string) {
    setSelectedVariantId(variantId)
    const variant = availableVariants.find((item) => item.id === variantId)
    if (variant) {
      const resolvedPrice = poishaToTaka(variant.resolved_price).toString()
      setPreorderPrice(resolvedPrice)
      setRequiredAdvance(resolvedPrice)
    }
  }

  function termsAreValid(priceValue: string, advanceValue: string) {
    const price = Number(priceValue)
    const advance = Number(advanceValue)
    if (!Number.isInteger(price) || price < 0 || !Number.isInteger(advance) || advance < 0 || advance > price) {
      toast.error("Enter whole-taka terms with advance no greater than the preorder price.")
      return null
    }
    return { price, advance }
  }

  function addVariant() {
    const terms = termsAreValid(preorderPrice, requiredAdvance)
    if (!selectedVariantId || !terms) return
    startTransition(async () => {
      const result = await addDropVariantAction(dropId, dropProduct.id, {
        variant_id: selectedVariantId,
        preorder_price: terms.price,
        required_advance: terms.advance,
      })
      if (!result.ok) { toast.error(result.message); return }
      toast.success(result.message)
      setSelectedVariantId("")
      setPreorderPrice("")
      setRequiredAdvance("")
    })
  }

  function saveVariant(variant: DropVariant) {
    const terms = termsAreValid(editPrice, editAdvance)
    if (!terms) return
    startTransition(async () => {
      const result = await updateDropVariantAction(dropId, variant.id, {
        preorder_price: terms.price,
        required_advance: terms.advance,
      })
      if (!result.ok) { toast.error(result.message); return }
      toast.success(result.message)
      setEditingId(null)
    })
  }

  function removeVariant(variant: DropVariant) {
    if (!confirm(`Remove ${variant.sku} from this preorder assortment?`)) return
    startTransition(async () => {
      const result = await removeDropVariantAction(dropId, variant.id)
      if (!result.ok) { toast.error(result.message); return }
      toast.success(result.message)
    })
  }

  return (
    <div className="grid gap-4">
      <div className="flex flex-wrap items-baseline justify-between gap-2">
        <div>
          <h4 className="text-sm font-semibold">Preorder variants</h4>
          <p className="text-xs text-muted-foreground">Select only the purchasable variants promised by this drop. Terms lock when the drop goes live.</p>
        </div>
        <span className="font-mono text-xs text-muted-foreground">{dropProduct.variants?.length ?? 0} selected</span>
      </div>
      <div className="overflow-hidden rounded-md border bg-background">
        <Table>
          <TableHeader><TableRow><TableHead>SKU / option</TableHead><TableHead>Preorder price</TableHead><TableHead>Required advance</TableHead>{editable && <TableHead className="text-right">Actions</TableHead>}</TableRow></TableHeader>
          <TableBody>
            {(dropProduct.variants ?? []).map((variant) => {
              const isEditing = editingId === variant.id
              return <TableRow key={variant.id}>
                <TableCell className="font-mono text-xs font-semibold">{variant.sku}</TableCell>
                <TableCell>{isEditing ? <Input className="h-8 w-28" min={0} type="number" value={editPrice} onChange={(event) => setEditPrice(event.target.value)} /> : formatBDT(variant.preorder_price)}</TableCell>
                <TableCell>{isEditing ? <Input className="h-8 w-28" min={0} type="number" value={editAdvance} onChange={(event) => setEditAdvance(event.target.value)} /> : formatBDT(variant.required_advance)}</TableCell>
                {editable && <TableCell className="text-right"><div className="flex justify-end gap-1">
                  {isEditing ? <><Button aria-label="Save preorder terms" size="icon-sm" variant="outline" disabled={isPending} onClick={() => saveVariant(variant)}><CheckIcon /></Button><Button aria-label="Cancel preorder terms" size="icon-sm" variant="ghost" disabled={isPending} onClick={() => setEditingId(null)}><XIcon /></Button></> : <><Button size="sm" variant="outline" disabled={isPending} onClick={() => { setEditingId(variant.id); setEditPrice(poishaToTaka(variant.preorder_price).toString()); setEditAdvance(poishaToTaka(variant.required_advance).toString()) }}><Edit2Icon /> Edit</Button><Button aria-label="Remove preorder variant" size="icon-sm" variant="destructive" disabled={isPending} onClick={() => removeVariant(variant)}><Trash2Icon /></Button></>}
                </div></TableCell>}
              </TableRow>
            })}
            {(dropProduct.variants ?? []).length === 0 && <TableRow><TableCell className="h-16 text-center text-muted-foreground" colSpan={4}>No variants selected. This product cannot be scheduled until at least one is added.</TableCell></TableRow>}
          </TableBody>
        </Table>
      </div>
      {editable && <div className="flex flex-wrap items-end gap-3 border-t pt-4">
        <label className="grid min-w-[13rem] flex-1 gap-1.5 text-xs font-medium text-muted-foreground" htmlFor={`variant-${dropProduct.id}`}>Catalog variant
          <select id={`variant-${dropProduct.id}`} value={selectedVariantId} onChange={(event) => selectVariant(event.target.value)} disabled={isPending || availableVariants.length === 0} className="h-9 rounded-md border border-input bg-background px-3 text-sm text-foreground">
            <option value="">Select a variant…</option>
            {availableVariants.map((variant) => <option key={variant.id} value={variant.id}>{variantLabel(variant)} · {formatBDT(variant.resolved_price)}</option>)}
          </select>
        </label>
        <label className="grid w-36 gap-1.5 text-xs font-medium text-muted-foreground" htmlFor={`price-${dropProduct.id}`}>Preorder price (৳)
          <Input id={`price-${dropProduct.id}`} min={0} type="number" value={preorderPrice} onChange={(event) => setPreorderPrice(event.target.value)} disabled={isPending || !selectedVariantId} />
        </label>
        <label className="grid w-36 gap-1.5 text-xs font-medium text-muted-foreground" htmlFor={`advance-${dropProduct.id}`}>Required advance (৳)
          <Input id={`advance-${dropProduct.id}`} min={0} type="number" value={requiredAdvance} onChange={(event) => setRequiredAdvance(event.target.value)} disabled={isPending || !selectedVariantId} />
        </label>
        <Button className="h-9" disabled={isPending || !selectedVariantId} onClick={addVariant}>{isPending ? <Loader2Icon className="size-4 animate-spin" /> : <PlusIcon className="size-4" />} Add variant</Button>
      </div>}
    </div>
  )
}

function variantLabel(variant: ProductVariant) {
  const options = variant.option_values?.map((value) => value.label).join(" / ")
  return options || variant.sku
}
