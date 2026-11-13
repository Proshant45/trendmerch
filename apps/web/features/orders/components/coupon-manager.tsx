"use client"

import { useState, useTransition } from "react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import type { Coupon } from "@/lib/api/orders"
import { formatBDT, takaToPoisha } from "@/lib/format/money"
import { createCouponAction, updateCouponAction } from "../actions/orders-actions"

export function CouponManager({ coupons }: { coupons: Coupon[] }) {
  const [pending, startTransition] = useTransition()
  const [code, setCode] = useState("")
  const [type, setType] = useState<Coupon["discount_type"]>("percentage")
  const [value, setValue] = useState("")
  const [maxDiscount, setMaxDiscount] = useState("")
  const [minimumSubtotal, setMinimumSubtotal] = useState("")
  const [usageLimit, setUsageLimit] = useState("")
  const [perCustomerLimit, setPerCustomerLimit] = useState("")
  const [startsAt, setStartsAt] = useState("")
  const [endsAt, setEndsAt] = useState("")
  const [readyStock, setReadyStock] = useState(true)
  const [preorder, setPreorder] = useState(false)
  const [dropIds, setDropIds] = useState("")
  const [productIds, setProductIds] = useState("")
  const [reducesAdvance, setReducesAdvance] = useState(false)

  function create() {
    const numericValue = type === "fixed" ? takaToPoisha(Number(value)) : type === "percentage" ? Number(value) : 0
    startTransition(async () => {
      const result = await createCouponAction({ code, discount_type: type, value: numericValue, max_discount: type === "percentage" && maxDiscount ? takaToPoisha(Number(maxDiscount)) : null, minimum_subtotal: takaToPoisha(Number(minimumSubtotal || 0)), starts_at: startsAt ? new Date(startsAt).toISOString() : null, ends_at: endsAt ? new Date(endsAt).toISOString() : null, usage_limit: usageLimit ? Number(usageLimit) : null, per_customer_limit: perCustomerLimit ? Number(perCustomerLimit) : null, active: true, eligible_order_types: [...(readyStock ? ["ready_stock" as const] : []), ...(preorder ? ["preorder" as const] : [])], drop_ids: dropIds.split(",").map((id) => id.trim()).filter(Boolean), product_ids: productIds.split(",").map((id) => id.trim()).filter(Boolean), reduces_required_advance: reducesAdvance })
      if (result.ok) toast.success(result.message)
      else toast.error(result.message)
      if (result.ok) window.location.reload()
    })
  }

  function toggle(coupon: Coupon) {
    startTransition(async () => {
      const result = await updateCouponAction(coupon.id, { ...coupon, active: !coupon.active })
      if (result.ok) toast.success(result.message)
      else toast.error(result.message)
      if (result.ok) window.location.reload()
    })
  }

  return (
    <div className="grid gap-6 lg:grid-cols-[360px_1fr]">
      <Card>
        <CardHeader><CardTitle>New coupon</CardTitle></CardHeader>
        <CardContent className="space-y-3">
          <input value={code} onChange={(event) => setCode(event.target.value)} placeholder="CODE" className="w-full rounded border px-3 py-2 text-sm uppercase" />
          <select value={type} onChange={(event) => setType(event.target.value as typeof type)} className="w-full rounded border px-3 py-2 text-sm">
            <option value="percentage">Percentage</option>
            <option value="fixed">Fixed subtotal discount</option>
            <option value="free_shipping">Free shipping</option>
          </select>
          {type !== "free_shipping" && <input type="number" min="1" value={value} onChange={(event) => setValue(event.target.value)} placeholder={type === "percentage" ? "Percent" : "Amount in BDT"} className="w-full rounded border px-3 py-2 text-sm" />}
          {type === "percentage" && <input type="number" min="1" value={maxDiscount} onChange={(event) => setMaxDiscount(event.target.value)} placeholder="Maximum discount in BDT (optional)" className="w-full rounded border px-3 py-2 text-sm" />}
          <input type="number" min="0" value={minimumSubtotal} onChange={(event) => setMinimumSubtotal(event.target.value)} placeholder="Minimum subtotal in BDT" className="w-full rounded border px-3 py-2 text-sm" />
          <div className="grid grid-cols-2 gap-2"><input type="number" min="1" value={usageLimit} onChange={(event) => setUsageLimit(event.target.value)} placeholder="Total uses" className="w-full rounded border px-3 py-2 text-sm" /><input type="number" min="1" value={perCustomerLimit} onChange={(event) => setPerCustomerLimit(event.target.value)} placeholder="Uses/customer" className="w-full rounded border px-3 py-2 text-sm" /></div>
          <div className="grid grid-cols-2 gap-2"><input type="datetime-local" value={startsAt} onChange={(event) => setStartsAt(event.target.value)} className="w-full rounded border px-3 py-2 text-xs" /><input type="datetime-local" value={endsAt} onChange={(event) => setEndsAt(event.target.value)} className="w-full rounded border px-3 py-2 text-xs" /></div>
          <fieldset className="grid gap-2 rounded border p-3 text-xs"><legend className="px-1 font-semibold">Eligible orders</legend><label className="flex gap-2"><input type="checkbox" checked={readyStock} onChange={(event) => setReadyStock(event.target.checked)} />Ready stock</label><label className="flex gap-2"><input type="checkbox" checked={preorder} onChange={(event) => setPreorder(event.target.checked)} />Preorder</label><label className="flex gap-2"><input type="checkbox" checked={reducesAdvance} onChange={(event) => setReducesAdvance(event.target.checked)} disabled={!preorder} />Discount reduces required advance</label></fieldset>
          <input value={dropIds} onChange={(event) => setDropIds(event.target.value)} placeholder="Drop IDs, comma-separated (optional)" className="w-full rounded border px-3 py-2 text-xs" />
          <input value={productIds} onChange={(event) => setProductIds(event.target.value)} placeholder="Product IDs, comma-separated (optional)" className="w-full rounded border px-3 py-2 text-xs" />
          <Button disabled={pending || !code.trim() || (type !== "free_shipping" && !value)} onClick={create}>Create coupon</Button>
        </CardContent>
      </Card>
      <Card>
        <CardHeader><CardTitle>Coupons</CardTitle></CardHeader>
        <CardContent className="space-y-2">
          {coupons.map((coupon) => (
            <div key={coupon.id} className="flex flex-wrap items-center justify-between gap-3 rounded border p-3 text-sm">
              <div><p className="font-bold">{coupon.code}</p><p className="text-xs text-muted-foreground">{coupon.discount_type === "fixed" ? formatBDT(coupon.value) : coupon.discount_type === "percentage" ? `${coupon.value}%` : "Free shipping"} · min {formatBDT(coupon.minimum_subtotal)}</p><p className="mt-1 text-xs text-muted-foreground">{coupon.eligible_order_types.join(" + ").replaceAll("_", " ")}{coupon.drop_ids.length ? ` · ${coupon.drop_ids.length} drop scope(s)` : ""}{coupon.product_ids.length ? ` · ${coupon.product_ids.length} product scope(s)` : ""}{coupon.reduces_required_advance ? " · reduces advance" : ""}</p></div>
              <Button size="sm" variant="outline" disabled={pending} onClick={() => toggle(coupon)}>{coupon.active ? "Deactivate" : "Activate"}</Button>
            </div>
          ))}
          {coupons.length === 0 && <p className="text-sm text-muted-foreground">No coupons created.</p>}
        </CardContent>
      </Card>
    </div>
  )
}
