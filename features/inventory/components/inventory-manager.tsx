"use client"

import { useState, useTransition } from "react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"
import { adjustInventoryAction } from "@/features/inventory/actions/inventory-actions"
import { INVENTORY_REASONS, type InventoryDiscrepancy } from "@/lib/api/inventory"
import type { Product, ProductVariant } from "@/lib/domain/catalog"

type VariantChoice = ProductVariant & { productName: string }

export function InventoryManager({ products, discrepancies, reconciliationAvailable }: { products: Product[]; discrepancies: InventoryDiscrepancy[]; reconciliationAvailable: boolean }) {
  const variants: VariantChoice[] = products.flatMap((product) => (product.variants ?? []).map((variant) => ({ ...variant, productName: product.name })))
  const [variantId, setVariantId] = useState(variants[0]?.id ?? "")
  const [quantity, setQuantity] = useState("")
  const [reason, setReason] = useState<(typeof INVENTORY_REASONS)[number]>("restock")
  const [note, setNote] = useState("")
  const [isPending, startTransition] = useTransition()

  const submit = (event: React.FormEvent) => {
    event.preventDefault()
    startTransition(async () => {
      const result = await adjustInventoryAction({ variant_id: variantId, quantity_delta: quantity, reason, note })
      if (!result.ok) {
        toast.error(result.message)
        return
      }
      setQuantity(""); setNote("")
      toast.success(`Balance updated: ${result.balance.on_hand_quantity} on hand, ${result.balance.reserved_quantity} reserved.`)
    })
  }

  return <div className="space-y-8">
    <form onSubmit={submit} className="grid gap-4 rounded-lg border bg-card p-5 lg:grid-cols-2">
      <div className="lg:col-span-2"><h2 className="font-semibold">Post stock movement</h2><p className="text-sm text-muted-foreground">Use a positive quantity for incoming stock and a negative quantity for corrections, damage, or loss.</p></div>
      <label className="grid gap-1.5 text-sm font-medium">Variant<select className="h-9 rounded-md border border-input bg-background px-3" value={variantId} onChange={(event) => setVariantId(event.target.value)} required>{variants.map((variant) => <option key={variant.id} value={variant.id}>{variant.productName} — {variant.sku || variant.option_values?.map((value) => value.label).join(" / ") || variant.id}</option>)}</select></label>
      <label className="grid gap-1.5 text-sm font-medium">Quantity delta<Input type="number" value={quantity} onChange={(event) => setQuantity(event.target.value)} placeholder="e.g. 20 or -2" required /></label>
      <label className="grid gap-1.5 text-sm font-medium">Reason<select className="h-9 rounded-md border border-input bg-background px-3" value={reason} onChange={(event) => setReason(event.target.value as typeof reason)}>{INVENTORY_REASONS.map((item) => <option key={item} value={item}>{item.replaceAll("_", " ")}</option>)}</select></label>
      <label className="grid gap-1.5 text-sm font-medium">Audit note<Input value={note} onChange={(event) => setNote(event.target.value)} placeholder="Supplier receipt, correction details…" /></label>
      <div className="lg:col-span-2 flex justify-end"><Button disabled={isPending || variants.length === 0}>{isPending ? "Posting…" : "Post movement"}</Button></div>
    </form>
    <div className="overflow-hidden rounded-lg border"><div className="border-b px-5 py-4"><h2 className="font-semibold">Ledger reconciliation</h2><p className="text-sm text-muted-foreground">Only mismatches between cached balances and immutable records appear here.</p></div><Table><TableHeader><TableRow><TableHead>Variant</TableHead><TableHead>Status</TableHead><TableHead>On hand cache / ledger</TableHead><TableHead>Reserved cache / active</TableHead><TableHead>Next action</TableHead></TableRow></TableHeader><TableBody>{discrepancies.map((row) => { const variant = variants.find((item) => item.id === row.VariantID); return <TableRow key={`${row.VariantID}-${row.LocationID}`}><TableCell><span className="block font-medium">{variant?.productName ?? "Unknown product"}</span><span className="font-mono text-xs text-muted-foreground">{variant?.sku || row.VariantID}</span></TableCell><TableCell><span className="rounded-full border border-amber-300 bg-amber-50 px-2 py-0.5 text-xs font-medium text-amber-800">Mismatch</span></TableCell><TableCell>{row.CachedOnHand} / {row.MovementOnHand}</TableCell><TableCell>{row.CachedReserved} / {row.ActiveReserved}</TableCell><TableCell><Button type="button" variant="outline" size="sm" onClick={() => setVariantId(row.VariantID)}>Prepare correction</Button></TableCell></TableRow>})}{!reconciliationAvailable && <TableRow><TableCell colSpan={5} className="h-24 text-center text-destructive">Reconciliation is unavailable. No balance assertion has been made.</TableCell></TableRow>}{reconciliationAvailable && discrepancies.length === 0 && <TableRow><TableCell colSpan={5} className="h-24 text-center text-muted-foreground">All balances reconcile.</TableCell></TableRow>}</TableBody></Table></div>
  </div>
}
