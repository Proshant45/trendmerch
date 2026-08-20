"use client"

import { Dialog as DialogPrimitive } from "@base-ui/react/dialog"
import { PencilIcon, XIcon } from "lucide-react"
import { useRouter } from "next/navigation"
import { useState, useTransition } from "react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import { Field, FieldDescription, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"
import { updateProductVariantsShippingWeightAction, updateVariantMerchandisingAction } from "@/features/catalog/actions/catalog-actions"
import type { InventoryVariant } from "@/lib/api/inventory"
import { formatBDT, poishaToTaka } from "@/lib/format/money"

export function GeneratedVariantsTable({ productId, variants }: { productId: string; variants: InventoryVariant[] }) {
  const router = useRouter()
  const [editing, setEditing] = useState<InventoryVariant | null>(null)
  const [priceOverride, setPriceOverride] = useState("")
  const [active, setActive] = useState(true)
  const [shippingWeight, setShippingWeight] = useState("")
  const [bulkShippingWeight, setBulkShippingWeight] = useState("")
  const [isPending, startTransition] = useTransition()

  function openEditor(variant: InventoryVariant) {
    setEditing(variant)
    setPriceOverride(variant.price_override === null ? "" : String(poishaToTaka(variant.price_override)))
    setActive(variant.variant_active)
    setShippingWeight(variant.shipping_weight_grams === null ? "" : String(variant.shipping_weight_grams))
  }

  function submit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!editing) return
    const parsedPrice = priceOverride.trim() === "" ? null : Number(priceOverride)
    startTransition(async () => {
      const result = await updateVariantMerchandisingAction(productId, editing.variant_id, {
        price_override: parsedPrice,
        shipping_weight_grams: shippingWeight.trim() === "" ? null : Number(shippingWeight),
        active,
      })
      if (!result.ok) {
        toast.error(result.message)
        return
      }
      toast.success("Variant settings updated.")
      setEditing(null)
      router.refresh()
    })
  }

  function applyWeightToAll(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const weight = Number(bulkShippingWeight)
    startTransition(async () => {
      const result = await updateProductVariantsShippingWeightAction(productId, weight)
      if (!result.ok) {
        toast.error(result.message)
        return
      }
      toast.success(`Set ${weight} g shipping weight on all variants.`)
      setBulkShippingWeight("")
      router.refresh()
    })
  }

  return (
    <>
      <form onSubmit={applyWeightToAll} className="flex flex-col gap-3 rounded-md border bg-muted/30 p-4 sm:flex-row sm:items-end sm:justify-between">
        <Field className="max-w-xs">
          <FieldLabel htmlFor="all-variants-weight">Shipping weight for all variants</FieldLabel>
          <Input id="all-variants-weight" type="number" min="1" step="1" inputMode="numeric" value={bulkShippingWeight} onChange={(event) => setBulkShippingWeight(event.target.value)} placeholder="e.g. 350" required />
          <FieldDescription>Applies one weight to every current variant. You can override individual variants afterward.</FieldDescription>
        </Field>
        <Button type="submit" disabled={isPending || bulkShippingWeight.trim() === ""}>{isPending ? "Applying…" : "Apply to all variants"}</Button>
      </form>
      <div className="grid gap-2 md:hidden">
        {variants.map((variant) => (
          <article key={variant.variant_id} className="rounded-md border p-3">
            <div className="flex items-start justify-between gap-3">
              <div><p className="font-mono text-xs" translate="no">{variant.sku}</p><p className="mt-1 text-sm">{variant.combination}</p></div>
              <span className={variant.variant_active ? "text-xs font-semibold text-emerald-700" : "text-xs text-muted-foreground"}>{variant.variant_active ? "Active" : "Inactive"}</span>
            </div>
            <div className="mt-3 flex items-center justify-between border-y py-2 text-sm">
              <span className="text-muted-foreground">Selling price</span>
              <strong>{formatBDT(variant.resolved_price)}{variant.price_override !== null && <span className="ml-1 text-xs font-normal text-amber-700 dark:text-amber-400">Override</span>}</strong>
            </div>
            <div className="flex items-center justify-between border-b py-2 text-sm">
              <span className="text-muted-foreground">Shipping weight</span>
              <strong className={variant.shipping_weight_grams ? "" : "text-amber-700 dark:text-amber-400"}>{variant.shipping_weight_grams ? `${variant.shipping_weight_grams} g` : "Not set"}</strong>
            </div>
            <dl className="mt-3 grid grid-cols-3 gap-2 bg-muted/50 p-2 text-center">
              <div><dt className="text-xs font-semibold uppercase text-muted-foreground">On Hand</dt><dd className="font-semibold tabular-nums">{variant.on_hand_quantity}</dd></div>
              <div><dt className="text-xs font-semibold uppercase text-muted-foreground">Reserved</dt><dd className="font-semibold tabular-nums">{variant.reserved_quantity}</dd></div>
              <div><dt className="text-xs font-semibold uppercase text-muted-foreground">Available</dt><dd className="font-semibold tabular-nums">{variant.available_quantity}</dd></div>
            </dl>
            <Button className="mt-3 w-full" variant="outline" size="sm" onClick={() => openEditor(variant)}><PencilIcon aria-hidden="true" /> {variant.shipping_weight_grams ? "Edit Variant" : "Set Shipping Weight"}</Button>
          </article>
        ))}
      </div>
      <div className="hidden overflow-x-auto rounded-md border md:block">
        <Table>
          <TableHeader><TableRow><TableHead>SKU</TableHead><TableHead>Combination</TableHead><TableHead className="text-right">Weight</TableHead><TableHead className="text-right">Price</TableHead><TableHead className="text-right">On Hand</TableHead><TableHead className="text-right">Reserved</TableHead><TableHead className="text-right">Available</TableHead><TableHead>Status</TableHead><TableHead className="text-right">Action</TableHead></TableRow></TableHeader>
          <TableBody>
            {variants.map((variant) => (
              <TableRow key={variant.variant_id}>
                <TableCell className="font-mono text-xs" translate="no">{variant.sku}</TableCell>
                <TableCell>{variant.combination}</TableCell>
                <TableCell className={variant.shipping_weight_grams ? "text-right tabular-nums" : "text-right text-amber-700 dark:text-amber-400 font-medium"}>{variant.shipping_weight_grams ? `${variant.shipping_weight_grams} g` : "Not set"}</TableCell>
                <TableCell className="text-right tabular-nums">{formatBDT(variant.resolved_price)}{variant.price_override !== null && <span className="block text-xs text-amber-700 dark:text-amber-400 font-medium">Override</span>}</TableCell>
                <TableCell className="text-right tabular-nums">{variant.on_hand_quantity}</TableCell><TableCell className="text-right tabular-nums">{variant.reserved_quantity}</TableCell><TableCell className="text-right font-semibold tabular-nums">{variant.available_quantity}</TableCell>
                <TableCell><span className={variant.variant_active ? "text-sm text-emerald-700 dark:text-emerald-400 font-medium" : "text-sm text-muted-foreground"}>{variant.variant_active ? "Active" : "Inactive"}</span></TableCell>
                <TableCell className="text-right"><Button variant="outline" size="sm" onClick={() => openEditor(variant)}><PencilIcon aria-hidden="true" /> {variant.shipping_weight_grams ? "Edit" : "Set weight"}</Button></TableCell>
              </TableRow>
            ))}
            {variants.length === 0 && <TableRow><TableCell colSpan={9} className="h-24 text-center text-muted-foreground">Save options to generate variants.</TableCell></TableRow>}
          </TableBody>
        </Table>
      </div>

      <DialogPrimitive.Root open={editing !== null} onOpenChange={(open) => !open && setEditing(null)}>
        <DialogPrimitive.Portal>
          <DialogPrimitive.Backdrop className="fixed inset-0 z-50 bg-black/30 backdrop-blur-xs" />
          <DialogPrimitive.Popup className="fixed left-1/2 top-1/2 z-50 w-[calc(100vw-2rem)] max-w-md -translate-x-1/2 -translate-y-1/2 rounded-lg border bg-background shadow-xl">
            <div className="flex items-start justify-between border-b px-5 py-4"><div><DialogPrimitive.Title className="font-semibold">Edit Variant</DialogPrimitive.Title><DialogPrimitive.Description className="mt-1 text-sm text-muted-foreground">{editing?.combination} · <span className="font-mono" translate="no">{editing?.sku}</span></DialogPrimitive.Description></div><DialogPrimitive.Close render={<Button variant="ghost" size="icon-sm" aria-label="Close variant editor" />}><XIcon aria-hidden="true" /></DialogPrimitive.Close></div>
            <form onSubmit={submit} className="grid gap-5 p-5">
              <Field><FieldLabel htmlFor="variant-price">Price override (BDT)</FieldLabel><Input id="variant-price" type="number" min="0" step="1" inputMode="numeric" value={priceOverride} onChange={(event) => setPriceOverride(event.target.value)} placeholder={editing ? String(poishaToTaka(editing.resolved_price)) : ""} /><FieldDescription>Leave blank to inherit the product base price. Customer-facing prices are rounded to whole taka.</FieldDescription></Field>
              <Field><FieldLabel htmlFor="variant-weight">Shipping weight (grams)</FieldLabel><Input id="variant-weight" type="number" min="1" step="1" inputMode="numeric" value={shippingWeight} onChange={(event) => setShippingWeight(event.target.value)} placeholder="Required for Pathao booking" /><FieldDescription>Required for Pathao. New orders snapshot this value; missing snapshots on existing unbooked orders are filled when you calculate a quote.</FieldDescription></Field>
              <label className="flex items-start gap-3 rounded-md border p-3"><input type="checkbox" className="mt-1 size-4 accent-brand-accent-ink" checked={active} onChange={(event) => setActive(event.target.checked)} /><span><span className="block text-sm font-medium">Available for sale</span><span className="text-xs text-muted-foreground">Inactive variants remain in inventory history but cannot be ordered.</span></span></label>
              <div className="flex justify-end gap-2 border-t pt-4"><Button type="button" variant="outline" onClick={() => setEditing(null)}>Cancel</Button><Button type="submit" disabled={isPending}>{isPending ? "Saving…" : "Save Variant"}</Button></div>
            </form>
          </DialogPrimitive.Popup>
        </DialogPrimitive.Portal>
      </DialogPrimitive.Root>
    </>
  )
}
