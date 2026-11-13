"use client"

import { Loader2Icon, PlusIcon, Trash2Icon } from "lucide-react"
import { useState, useTransition } from "react"

import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { deleteProductSaleAction, saveProductSaleAction } from "@/features/catalog/actions/catalog-actions"
import type { ProductSale, ProductVariant } from "@/lib/domain/catalog"
import { poishaToTaka } from "@/lib/format/money"

function localDateTime(value?: string) {
  if (!value) return ""
  const date = new Date(value)
  const offset = date.getTimezoneOffset() * 60_000
  return new Date(date.getTime() - offset).toISOString().slice(0, 16)
}

export function ProductSaleManager({ productId, variants, initialSales }: { productId: string; variants: ProductVariant[]; initialSales: ProductSale[] }) {
  const [message, setMessage] = useState("")
  const [pending, startTransition] = useTransition()
  return <div className="grid gap-4">
    <div><h3 className="font-semibold">Special sales</h3><p className="mt-1 text-sm text-muted-foreground">Schedule a lower ready-stock price for the whole product or one variant. Coupons apply afterward.</p></div>
    {initialSales.map((sale) => <SaleForm key={sale.id} sale={sale} productId={productId} variants={variants} pending={pending} onSubmit={(input) => startTransition(async () => { const result = await saveProductSaleAction(productId, sale.id, input); setMessage(result.ok ? "Sale saved." : result.message) })} onDelete={() => startTransition(async () => { const result = await deleteProductSaleAction(productId, sale.id); setMessage(result.ok ? "Sale deleted. Refreshing…" : result.message); if (result.ok) window.location.reload() })} />)}
    <SaleForm productId={productId} variants={variants} pending={pending} onSubmit={(input) => startTransition(async () => { const result = await saveProductSaleAction(productId, null, input); setMessage(result.ok ? "Sale created. Refreshing…" : result.message); if (result.ok) window.location.reload() })} />
    {message ? <p className="text-sm text-muted-foreground" role="status">{message}</p> : null}
  </div>
}

function SaleForm({ sale, productId, variants, pending, onSubmit, onDelete }: { sale?: ProductSale; productId: string; variants: ProductVariant[]; pending: boolean; onSubmit: (input: unknown) => void; onDelete?: () => void }) {
  return <form className="grid gap-3 rounded-md border p-4" action={(formData) => onSubmit({ product_id: productId, variant_id: formData.get("variant_id") || null, sale_price: Number(formData.get("sale_price")), label: formData.get("label"), starts_at: new Date(String(formData.get("starts_at"))).toISOString(), ends_at: new Date(String(formData.get("ends_at"))).toISOString(), active: formData.get("active") === "on" })}>
    <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
      <select aria-label="Sale target" name="variant_id" defaultValue={sale?.variant_id ?? ""} className="h-9 rounded-md border bg-background px-3 text-sm"><option value="">All variants</option>{variants.map((variant) => <option key={variant.id} value={variant.id}>{variant.sku || variant.combination_key}</option>)}</select>
      <Input aria-label="Sale price in BDT" name="sale_price" type="number" min="0" step="1" defaultValue={sale ? poishaToTaka(sale.sale_price) : undefined} placeholder="Sale price (BDT)" required />
      <Input aria-label="Sale label" name="label" defaultValue={sale?.label} placeholder="Label, e.g. Eid Special" />
      <label className="flex h-9 items-center gap-2 rounded-md border px-3 text-sm"><input name="active" type="checkbox" defaultChecked={sale?.active ?? true} /> Active</label>
      <Input aria-label="Sale starts at" name="starts_at" type="datetime-local" defaultValue={localDateTime(sale?.starts_at)} required />
      <Input aria-label="Sale ends at" name="ends_at" type="datetime-local" defaultValue={localDateTime(sale?.ends_at)} required />
    </div>
    <div className="flex justify-end gap-2">{onDelete ? <Button type="button" size="sm" variant="destructive" disabled={pending} onClick={onDelete}><Trash2Icon /> Delete</Button> : null}<Button type="submit" size="sm" disabled={pending}>{pending ? <Loader2Icon className="animate-spin" /> : sale ? null : <PlusIcon />}{sale ? "Save sale" : "Create sale"}</Button></div>
  </form>
}
