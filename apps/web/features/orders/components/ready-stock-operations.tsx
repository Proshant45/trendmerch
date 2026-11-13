"use client"

import { useState, useTransition } from "react"
import { toast } from "sonner"

import { OrderStatusBadge, PaymentStatusBadge } from "@/components/admin/status-badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { runOrderCommandAction, recordPaymentAction, recordRefundAction, recordCODCollectionAction, recordCourierPayoutAction, requestReturnAction, inspectReturnAction, linkExchangeAction, type OrderCommand } from "@/features/orders/actions/orders-actions"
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
  const [method, setMethod] = useState("bkash_manual")
  const [reference, setReference] = useState("")
  const [codReference, setCODReference] = useState("")
  const [payoutReference, setPayoutReference] = useState("")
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
  const isCODPlan = order.payment_plan === "cod_only" || order.payment_plan === "advance_then_cod"
  const canRecordCODCollection =
    isCODPlan &&
    order.amount_due > 0 &&
    (order.delivery_status === "delivered" || order.delivery_status === "returned")
  const canRecordCourierPayout = order.payment_status === "cod_payout_pending"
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

  return (
    <div className="grid gap-4 lg:grid-cols-2">
      <Card>
        <CardHeader className="border-b">
          <CardTitle>Order and delivery</CardTitle>
          <p className="text-xs leading-relaxed text-muted-foreground">
            Reserve stock, dispatch the parcel, and close the delivery loop.
          </p>
        </CardHeader>
        <CardContent className="grid gap-4">
          <div className="flex flex-wrap items-center gap-2">
            <OrderStatusBadge status={order.order_status} />
            <span className="text-xs text-muted-foreground">
              Delivery: {order.delivery_status.replaceAll("_", " ")}
            </span>
          </div>

          <div className="grid gap-2 sm:grid-cols-3">
            <Button
              disabled={!canConfirm || lifecycle.isPending}
              onClick={() => command("confirm")}
            >
              {lifecycle.isPending && canConfirm ? "Confirming…" : "Confirm & reserve"}
            </Button>
            <Button
              variant="outline"
              disabled={!canDispatch || lifecycle.isPending}
              onClick={() => command("dispatch")}
            >
              Dispatch all
            </Button>
            <Button
              variant="outline"
              disabled={!canDeliver || lifecycle.isPending}
              onClick={() => command("deliver")}
            >
              Mark delivered
            </Button>
          </div>

          {(canFailDelivery || canRetryDelivery) && (
            <div className="grid gap-2 border-t pt-4 sm:grid-cols-[1fr_auto] sm:items-end">
              <label className="grid gap-1.5 text-xs font-medium" htmlFor="delivery-event-note">
                {canFailDelivery ? "Delivery failure reason" : "Retry note (optional)"}
                <Input
                  id="delivery-event-note"
                  value={deliveryFailureReason}
                  onChange={(event) => setDeliveryFailureReason(event.target.value)}
                  placeholder={canFailDelivery ? "Customer unavailable, address issue…" : "Add context for the retry"}
                />
              </label>
              <Button
                variant="outline"
                disabled={
                  lifecycle.isPending ||
                  (canFailDelivery && !deliveryFailureReason.trim())
                }
                onClick={() =>
                  lifecycle.run(
                    () =>
                      runOrderCommandAction(
                        order.id,
                        canFailDelivery ? "delivery_failed" : "delivery_retry",
                        deliveryFailureReason
                      ),
                    () => setDeliveryFailureReason("")
                  )
                }
              >
                {canFailDelivery ? "Record failed delivery" : "Retry delivery"}
              </Button>
            </div>
          )}

          {canCancel && (
            <div className="grid gap-2 border-t pt-4 sm:grid-cols-[1fr_auto] sm:items-end">
              <label className="grid gap-1.5 text-xs font-medium" htmlFor="cancel-reason">
                Cancellation reason
                <Input
                  id="cancel-reason"
                  value={cancelReason}
                  onChange={(event) => setCancelReason(event.target.value)}
                  placeholder="Required for the audit trail"
                />
              </label>
              <Button
                variant="destructive"
                disabled={!cancelReason.trim() || lifecycle.isPending}
                onClick={() => command("cancel")}
              >
                Cancel order
              </Button>
            </div>
          )}

          <p className="text-xs leading-relaxed text-muted-foreground">
            Confirmation reserves every line together. Dispatch consumes those
            reservations as one recorded command.
          </p>
        </CardContent>
      </Card>

      <Card>
        <CardHeader className="border-b">
          <CardTitle>Payment</CardTitle>
          <div className="flex flex-wrap items-center justify-between gap-2 pt-1">
            <PaymentStatusBadge status={order.payment_status} />
            <span className="text-sm font-semibold tabular-nums">
              Due {formatBDT(order.amount_due)}
            </span>
          </div>
        </CardHeader>
        <CardContent className="grid gap-4">
          {!isCODPlan || order.payment_plan === "advance_then_cod" ? <div className="grid gap-3 sm:grid-cols-2">
            <label className="grid gap-1.5 text-xs font-medium" htmlFor="payment-amount">
              Amount (BDT)
              <Input
                id="payment-amount"
                type="number"
                min="1"
                value={amount}
                onChange={(event) => setAmount(event.target.value)}
                placeholder="Amount in taka"
              />
            </label>
            <label className="grid gap-1.5 text-xs font-medium" htmlFor="payment-method">
              Method
              <select
                id="payment-method"
                className="h-9 rounded-md border border-input bg-background px-3 text-sm"
                value={method}
                onChange={(event) => setMethod(event.target.value)}
              >
                <option value="bkash_manual">bKash</option>
                <option value="nagad_manual">Nagad</option>
                <option value="bank_transfer">Bank transfer</option>
              </select>
            </label>
            <label className="grid gap-1.5 text-xs font-medium sm:col-span-2" htmlFor="payment-reference">
              Transaction reference
              <Input
                id="payment-reference"
                value={reference}
                onChange={(event) => setReference(event.target.value)}
                placeholder="bKash, Nagad, bank, or courier reference"
              />
            </label>
          </div> : null}
          {!isCODPlan || order.payment_plan === "advance_then_cod" ? <Button
            className="justify-self-start"
            disabled={payment.isPending || !amount}
            onClick={() =>
              payment.run(
                () =>
                  recordPaymentAction(order.id, {
                    amount,
                    method,
                    external_reference: reference,
                  }),
                () => setReference("")
              )
            }
          >
            {payment.isPending ? "Recording…" : "Record verified payment"}
          </Button> : null}

          {canRecordCODCollection ? (
            <div className="grid gap-3 rounded-lg bg-muted/45 p-4 sm:grid-cols-[1fr_auto] sm:items-end">
              <label className="grid gap-1.5 text-xs font-medium" htmlFor="cod-reference">
                Courier collection reference
                <Input
                  id="cod-reference"
                  value={codReference}
                  onChange={(event) => setCODReference(event.target.value)}
                  placeholder="Optional delivery or collection reference"
                />
              </label>
              <Button
                disabled={payment.isPending}
                onClick={() =>
                  payment.run(
                    () =>
                      recordCODCollectionAction(order.id, {
                        amount: poishaToTaka(order.amount_due),
                        external_reference: codReference,
                      }),
                    () => setCODReference(""),
                  )
                }
              >
                Record COD collection
              </Button>
              <p className="text-xs leading-relaxed text-muted-foreground sm:col-span-2">
                Confirms the customer paid {formatBDT(order.amount_due)} and issues their receipt. Courier payout remains unsettled.
              </p>
            </div>
          ) : null}

          {canRecordCourierPayout ? (
            <div className="grid gap-3 rounded-lg bg-muted/45 p-4 sm:grid-cols-[1fr_auto] sm:items-end">
              <label className="grid gap-1.5 text-xs font-medium" htmlFor="payout-reference">
                Courier payout reference
                <Input
                  id="payout-reference"
                  value={payoutReference}
                  onChange={(event) => setPayoutReference(event.target.value)}
                  placeholder="Settlement batch or transfer reference"
                />
              </label>
              <Button
                disabled={payment.isPending}
                onClick={() =>
                  payment.run(
                    () => recordCourierPayoutAction(order.id, payoutReference),
                    () => setPayoutReference(""),
                  )
                }
              >
                Record courier payout
              </Button>
              <p className="text-xs leading-relaxed text-muted-foreground sm:col-span-2">
                Internal settlement only. This does not issue another customer receipt.
              </p>
            </div>
          ) : null}

          <details className="group border-t pt-4">
            <summary className="cursor-pointer text-sm font-semibold outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink">
              Record a refund
              <span className="ml-2 text-xs font-normal text-muted-foreground">
                For returns, cancellations, or corrections
              </span>
            </summary>
            <div className="mt-4 grid gap-3 sm:grid-cols-2">
              <label className="grid gap-1.5 text-xs font-medium" htmlFor="refund-amount">
                Refund amount (BDT)
                <Input
                  id="refund-amount"
                  type="number"
                  min="1"
                  value={refundAmount}
                  onChange={(event) => setRefundAmount(event.target.value)}
                />
              </label>
              <label className="grid gap-1.5 text-xs font-medium" htmlFor="refund-policy">
                Reason category
                <select
                  id="refund-policy"
                  className="h-9 rounded-md border border-input bg-background px-3 text-sm"
                  value={refundPolicy}
                  onChange={(event) =>
                    setRefundPolicy(event.target.value as typeof refundPolicy)
                  }
                >
                  <option value="return">Accepted return</option>
                  <option value="cancellation">Cancellation</option>
                  <option value="correction">Explained correction</option>
                </select>
              </label>
              <label className="grid gap-1.5 text-xs font-medium sm:col-span-2" htmlFor="refund-explanation">
                Explanation
                <Input
                  id="refund-explanation"
                  value={refundReason}
                  onChange={(event) => setRefundReason(event.target.value)}
                  placeholder="Required for the audit trail"
                />
              </label>
              <label className="flex min-h-9 items-center gap-2 text-sm sm:col-span-2">
                <input
                  type="checkbox"
                  className="size-4 accent-brand-accent-ink"
                  checked={includeDeliveryCharge}
                  onChange={(event) => setIncludeDeliveryCharge(event.target.checked)}
                />
                Include delivery charge override
              </label>
              {includeDeliveryCharge && (
                <label className="grid gap-1.5 text-xs font-medium sm:col-span-2" htmlFor="delivery-override-reason">
                  Override reason
                  <Input
                    id="delivery-override-reason"
                    value={deliveryChargeOverrideReason}
                    onChange={(event) =>
                      setDeliveryChargeOverrideReason(event.target.value)
                    }
                    placeholder="Explain why delivery is also refunded"
                  />
                </label>
              )}
              <Button
                className="justify-self-start sm:col-span-2"
                variant="outline"
                disabled={
                  !refundAmount ||
                  !refundReason ||
                  payment.isPending ||
                  (includeDeliveryCharge && !deliveryChargeOverrideReason.trim())
                }
                onClick={() =>
                  payment.run(
                    () =>
                      recordRefundAction(order.id, {
                        amount: refundAmount,
                        reason: refundReason,
                        policy: refundPolicy,
                        include_delivery_charge: includeDeliveryCharge,
                        delivery_charge_override_reason:
                          deliveryChargeOverrideReason,
                      }),
                    () => {
                      setRefundAmount("")
                      setRefundReason("")
                      setIncludeDeliveryCharge(false)
                      setDeliveryChargeOverrideReason("")
                    }
                  )
                }
              >
                Record refund
              </Button>
            </div>
          </details>
        </CardContent>
      </Card>

      {canReturn && (
        <Card className="lg:col-span-2">
          <CardHeader className="border-b">
            <CardTitle>Returns and exchanges</CardTitle>
            <p className="text-xs leading-relaxed text-muted-foreground">
              Record the returned quantities, inspect each piece, then link a
              replacement order when needed.
            </p>
          </CardHeader>
          <CardContent className="grid gap-4">
            {!requestedReturn ? (
              <>
                <div className="grid gap-2 sm:grid-cols-2">
                  {order.items?.map((item) => (
                    <label
                      key={item.id}
                      className="flex items-center justify-between gap-3 rounded-lg bg-muted/55 p-3 text-sm"
                    >
                      <span>
                        <span className="block font-medium">
                          {item.product_name_snapshot}
                        </span>
                        <span className="block text-xs text-muted-foreground">
                          {item.quantity} ordered
                        </span>
                      </span>
                      <span className="grid gap-1 text-xs text-muted-foreground">
                        Return qty
                        <Input
                          className="w-24 bg-background text-foreground"
                          type="number"
                          min="0"
                          max={item.quantity}
                          value={returnQuantities[item.id] ?? 0}
                          onChange={(event) =>
                            setReturnQuantities((current) => ({
                              ...current,
                              [item.id]: Number(event.target.value),
                            }))
                          }
                        />
                      </span>
                    </label>
                  ))}
                </div>
                <label className="grid gap-1.5 text-xs font-medium" htmlFor="return-reason">
                  Return reason
                  <Input
                    id="return-reason"
                    value={returnReason}
                    onChange={(event) => setReturnReason(event.target.value)}
                    placeholder="Why is the customer returning these items?"
                  />
                </label>
                <Button
                  className="justify-self-start"
                  disabled={
                    returnPending ||
                    !returnReason.trim() ||
                    !Object.values(returnQuantities).some((qty) => qty > 0)
                  }
                  onClick={submitReturn}
                >
                  Create return request
                </Button>
              </>
            ) : (
              <>
                <div className="rounded-lg bg-amber-50 p-3 text-sm text-amber-950">
                  Return {requestedReturn.id} is {requestedReturn.status}.
                  {requestedReturn.status !== "inspected" &&
                    " Inspect every item after receiving the parcel."}
                </div>
                {requestedReturn.status !== "inspected" &&
                  requestedReturn.items.map((item) => (
                    <label
                      key={item.id}
                      className="grid gap-2 text-sm sm:grid-cols-[1fr_auto] sm:items-center"
                    >
                      <span>
                        Return item {item.id.slice(0, 8)} · quantity {item.quantity}
                      </span>
                      <select
                        className="h-9 rounded-md border border-input bg-background px-3"
                        value={dispositions[item.id] ?? "sellable"}
                        onChange={(event) =>
                          setDispositions((current) => ({
                            ...current,
                            [item.id]: event.target.value as ReturnDisposition,
                          }))
                        }
                      >
                        <option value="sellable">Sellable — return to stock</option>
                        <option value="damaged">Damaged</option>
                        <option value="rejected">Rejected</option>
                      </select>
                    </label>
                  ))}
                {requestedReturn.status !== "inspected" && (
                  <Button
                    className="justify-self-start"
                    disabled={returnPending}
                    onClick={inspectReturn}
                  >
                    Complete inspection
                  </Button>
                )}
                <div className="grid gap-2 border-t pt-4 sm:grid-cols-[1fr_auto] sm:items-end">
                  <label className="grid gap-1.5 text-xs font-medium" htmlFor="replacement-order-id">
                    Replacement order ID
                    <Input
                      id="replacement-order-id"
                      value={
                        requestedReturn.replacement_order_id ?? replacementOrderId
                      }
                      onChange={(event) => setReplacementOrderId(event.target.value)}
                      placeholder="Paste the replacement order UUID"
                      disabled={Boolean(requestedReturn.replacement_order_id)}
                    />
                  </label>
                  <Button
                    variant="outline"
                    disabled={
                      returnPending ||
                      Boolean(requestedReturn.replacement_order_id) ||
                      !replacementOrderId
                    }
                    onClick={linkExchange}
                  >
                    {requestedReturn.replacement_order_id
                      ? "Exchange linked"
                      : "Link replacement order"}
                  </Button>
                </div>
              </>
            )}
          </CardContent>
        </Card>
      )}
    </div>
  )
}
