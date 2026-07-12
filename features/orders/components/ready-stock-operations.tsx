"use client"

import { useState, useTransition } from "react"
import { toast } from "sonner"

import { OrderStatusBadge, PaymentStatusBadge } from "@/components/admin/status-badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { runOrderCommandAction, recordPaymentAction, recordRefundAction, requestReturnAction, inspectReturnAction, linkExchangeAction, type OrderCommand } from "@/features/orders/actions/orders-actions"
import { readyStockCapabilities, type Order } from "@/lib/domain/orders"
import { formatBDT, poishaToTaka } from "@/lib/format/money"
import type { ReturnDisposition, ReturnRecord } from "@/lib/api/orders"

function useOperation() {
  const [isPending, startTransition] = useTransition()
  const run = (operation: () => Promise<{ ok: boolean; message: string }>, after?: () => void) => startTransition(async () => {
    const result = await operation()
    if (result.ok) { toast.success(result.message); after?.() } else toast.error(result.message)
  })
  return { isPending, run }
}

export function ReadyStockOperations({ order }: { order: Order }) {
  const lifecycle = useOperation()
  const payment = useOperation()
  const [returnPending, startReturnTransition] = useTransition()
  const [cancelReason, setCancelReason] = useState("")
  const [deliveryFailureReason, setDeliveryFailureReason] = useState("")
  const [amount, setAmount] = useState(order.amount_due ? String(poishaToTaka(order.amount_due)) : "")
  const [method, setMethod] = useState(order.payment_plan === "cod_only" ? "cod" : "bkash_manual")
  const [reference, setReference] = useState("")
  const [refundAmount, setRefundAmount] = useState("")
  const [refundReason, setRefundReason] = useState("")
  const [refundPolicy, setRefundPolicy] = useState<"return" | "cancellation" | "correction">(order.order_status === "cancelled" ? "cancellation" : "return")
  const [includeDeliveryCharge, setIncludeDeliveryCharge] = useState(false)
  const [deliveryChargeOverrideReason, setDeliveryChargeOverrideReason] = useState("")
  const [returnReason, setReturnReason] = useState("")
  const [returnQuantities, setReturnQuantities] = useState<Record<string, number>>({})
  const [requestedReturn, setRequestedReturn] = useState<ReturnRecord | null>(null)
  const [dispositions, setDispositions] = useState<Record<string, ReturnDisposition>>({})
  const [replacementOrderId, setReplacementOrderId] = useState("")

  const command = (name: OrderCommand) => lifecycle.run(() => runOrderCommandAction(order.id, name, cancelReason))
  const { canConfirm, canCancel, canDispatch, canDeliver, canReturn } = readyStockCapabilities(order)
  const canFailDelivery = order.delivery_status === "shipped"
  const canRetryDelivery = order.delivery_status === "delivery_failed"
  const submitReturn = () => startReturnTransition(async () => {
    const result = await requestReturnAction(order.id, { reason: returnReason, items: Object.entries(returnQuantities).filter(([, quantity]) => quantity > 0).map(([order_item_id, quantity]) => ({ order_item_id, quantity })) })
    if (!result.ok) {
      toast.error(result.message)
      return
    }
    setRequestedReturn(result.result)
    setDispositions(Object.fromEntries(result.result.items.map((item) => [item.id, "sellable"])))
    toast.success(result.message)
  })
  const inspectReturn = () => requestedReturn && startReturnTransition(async () => {
    const result = await inspectReturnAction(requestedReturn.id, { items: requestedReturn.items.map((item) => ({ return_item_id: item.id, disposition: dispositions[item.id] })) })
    if (!result.ok) {
      toast.error(result.message)
      return
    }
    setRequestedReturn(result.result)
    toast.success(result.message)
  })
  const linkExchange = () => requestedReturn && startReturnTransition(async () => {
    const result = await linkExchangeAction(requestedReturn.id, replacementOrderId)
    if (!result.ok) { toast.error(result.message); return }
    setRequestedReturn(result.result)
    toast.success(result.message)
  })

  return <div className="grid gap-6 md:grid-cols-2">
    <Card><CardHeader><CardTitle className="text-base">Order & delivery lifecycle</CardTitle></CardHeader><CardContent className="space-y-4">
      <div className="flex flex-wrap items-center gap-2"><OrderStatusBadge status={order.order_status} /><span className="text-sm text-muted-foreground">Delivery: {order.delivery_status.replaceAll("_", " ")}</span></div>
      <div className="grid grid-cols-1 sm:grid-cols-3 gap-2"><Button disabled={!canConfirm || lifecycle.isPending} onClick={() => command("confirm")}>Confirm & reserve</Button><Button variant="outline" disabled={!canDispatch || lifecycle.isPending} onClick={() => command("dispatch")}>Dispatch all</Button><Button variant="outline" disabled={!canDeliver || lifecycle.isPending} onClick={() => command("deliver")}>Mark delivered</Button></div>
      {(canFailDelivery || canRetryDelivery) && <div className="grid gap-2 border-t pt-3 sm:grid-cols-[1fr_auto]"><Input value={deliveryFailureReason} onChange={(event) => setDeliveryFailureReason(event.target.value)} placeholder={canFailDelivery ? "Why did delivery fail?" : "Optional retry note"} /><Button variant="outline" disabled={lifecycle.isPending || (canFailDelivery && !deliveryFailureReason.trim())} onClick={() => lifecycle.run(() => runOrderCommandAction(order.id, canFailDelivery ? "delivery_failed" : "delivery_retry", deliveryFailureReason), () => setDeliveryFailureReason(""))}>{canFailDelivery ? "Record failed delivery" : "Retry delivery"}</Button></div>}
      {canCancel && <div className="space-y-2 border-t pt-3"><Input value={cancelReason} onChange={(event) => setCancelReason(event.target.value)} placeholder="Cancellation reason" /><Button variant="destructive" size="sm" disabled={!cancelReason.trim() || lifecycle.isPending} onClick={() => command("cancel")}>Cancel order</Button></div>}
      <p className="text-xs text-muted-foreground">Confirmation reserves all lines atomically. Dispatch consumes every reservation as one command.</p>
    </CardContent></Card>

    <Card><CardHeader><CardTitle className="text-base">Payments & refunds</CardTitle></CardHeader><CardContent className="space-y-4">
      <div className="flex items-center justify-between"><PaymentStatusBadge status={order.payment_status} /><span className="font-semibold">Due: {formatBDT(order.amount_due)}</span></div>
      <div className="grid gap-2 sm:grid-cols-2"><Input type="number" min="1" value={amount} onChange={(event) => setAmount(event.target.value)} placeholder="Amount in taka" /><select className="h-9 rounded-md border border-input bg-background px-3 text-sm" value={method} onChange={(event) => setMethod(event.target.value)}><option value="bkash_manual">bKash</option><option value="nagad_manual">Nagad</option><option value="bank_transfer">Bank transfer</option><option value="cod">COD received</option></select><Input className="sm:col-span-2" value={reference} onChange={(event) => setReference(event.target.value)} placeholder="External transaction/reference" /></div>
      <Button size="sm" disabled={payment.isPending} onClick={() => payment.run(() => recordPaymentAction(order.id, { amount, method, external_reference: reference }), () => { setReference("") })}>Record verified payment</Button>
      <div className="grid gap-2 border-t pt-3 sm:grid-cols-2">
        <Input type="number" min="1" value={refundAmount} onChange={(event) => setRefundAmount(event.target.value)} placeholder="Refund amount" />
        <Input value={refundReason} onChange={(event) => setRefundReason(event.target.value)} placeholder="Required explanation" />
        <select className="h-9 rounded-md border border-input bg-background px-3 text-sm" value={refundPolicy} onChange={(event) => setRefundPolicy(event.target.value as typeof refundPolicy)}>
          <option value="return">Accepted return</option>
          <option value="cancellation">Cancellation</option>
          <option value="correction">Explained correction</option>
        </select>
        <label className="flex items-center gap-2 text-sm">
          <input type="checkbox" checked={includeDeliveryCharge} onChange={(event) => setIncludeDeliveryCharge(event.target.checked)} /> Include delivery charge override
        </label>
        {includeDeliveryCharge && <Input className="sm:col-span-2" value={deliveryChargeOverrideReason} onChange={(event) => setDeliveryChargeOverrideReason(event.target.value)} placeholder="Delivery-charge override reason" />}
        <Button className="sm:col-span-2" variant="outline" size="sm" disabled={!refundAmount || !refundReason || payment.isPending || (includeDeliveryCharge && !deliveryChargeOverrideReason.trim())} onClick={() => payment.run(() => recordRefundAction(order.id, { amount: refundAmount, reason: refundReason, policy: refundPolicy, include_delivery_charge: includeDeliveryCharge, delivery_charge_override_reason: deliveryChargeOverrideReason }), () => { setRefundAmount(""); setRefundReason(""); setIncludeDeliveryCharge(false); setDeliveryChargeOverrideReason("") })}>Record refund</Button>
      </div>
    </CardContent></Card>

    {canReturn && <Card className="md:col-span-2"><CardHeader><CardTitle className="text-base">Returns & exchanges</CardTitle></CardHeader><CardContent className="space-y-4">{!requestedReturn ? <><div className="grid gap-2 sm:grid-cols-2">{order.items?.map((item) => <label key={item.id} className="flex items-center justify-between gap-3 rounded-md border p-3 text-sm"><span>{item.product_name_snapshot}<span className="block text-xs text-muted-foreground">Ordered: {item.quantity}</span></span><Input className="w-24" type="number" min="0" max={item.quantity} value={returnQuantities[item.id] ?? 0} onChange={(event) => setReturnQuantities((current) => ({ ...current, [item.id]: Number(event.target.value) }))} /></label>)}</div><Input value={returnReason} onChange={(event) => setReturnReason(event.target.value)} placeholder="Return reason" /><Button disabled={returnPending || !returnReason.trim() || !Object.values(returnQuantities).some((qty) => qty > 0)} onClick={submitReturn}>Create return request</Button></> : <><div className="rounded-md border border-amber-200 bg-amber-50 p-3 text-sm text-amber-900">Return {requestedReturn.id} is {requestedReturn.status}.{requestedReturn.status !== "inspected" && " Inspect every item after receiving the parcel."}</div>{requestedReturn.status !== "inspected" && requestedReturn.items.map((item) => <label key={item.id} className="flex items-center justify-between gap-3 text-sm"><span>Return item {item.id.slice(0, 8)} · quantity {item.quantity}</span><select className="h-9 rounded-md border border-input bg-background px-3" value={dispositions[item.id] ?? "sellable"} onChange={(event) => setDispositions((current) => ({ ...current, [item.id]: event.target.value as ReturnDisposition }))}><option value="sellable">Sellable — return to stock</option><option value="damaged">Damaged</option><option value="rejected">Rejected</option></select></label>)}{requestedReturn.status !== "inspected" && <Button disabled={returnPending} onClick={inspectReturn}>Complete inspection</Button>}<div className="grid gap-2 border-t pt-4 sm:grid-cols-[1fr_auto]"><Input value={requestedReturn.replacement_order_id ?? replacementOrderId} onChange={(event) => setReplacementOrderId(event.target.value)} placeholder="Replacement order UUID" disabled={Boolean(requestedReturn.replacement_order_id)} /><Button variant="outline" disabled={returnPending || Boolean(requestedReturn.replacement_order_id) || !replacementOrderId} onClick={linkExchange}>{requestedReturn.replacement_order_id ? "Exchange linked" : "Link replacement order"}</Button></div></>}</CardContent></Card>}
  </div>
}
