"use client"

import { useState, useTransition } from "react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import type { CustomerOrderDetail, CustomerPaymentAttempt, CustomerSubstitution } from "@/lib/api/customer"
import {
  cancelCustomerOrderAction,
  decideCustomerSubstitutionAction,
  submitCustomerPaymentAction,
} from "../actions/customer-order-actions"

export function CustomerOrderActions({
  order,
  paymentAttempts = [],
  substitutions = [],
}: {
  order: CustomerOrderDetail
  paymentAttempts?: CustomerPaymentAttempt[] | null
  substitutions?: CustomerSubstitution[] | null
}) {
  const [method, setMethod] = useState<"bkash_manual" | "nagad_manual">(
    order.primary_payment_method === "nagad_manual"
      ? "nagad_manual"
      : "bkash_manual",
  )
  const [senderPhone, setSenderPhone] = useState("")
  const [externalReference, setExternalReference] = useState("")
  const [pending, startTransition] = useTransition()
  const [mountedAt] = useState(() => Date.now())

  const safePaymentAttempts = paymentAttempts ?? []
  const safeSubstitutions = substitutions ?? []

  const correctionAttempt = [...safePaymentAttempts]
    .reverse()
    .find(
      (attempt) =>
        attempt.status === "rejected" &&
        attempt.correction_deadline &&
        new Date(attempt.correction_deadline).getTime() > mountedAt,
    )

  if (order.cancellation_pending) return <p role="status">Cancellation requested. Awaiting payment verification.</p>

  const canSubmitPayment =
    order.order_status === "pending_confirmation" &&
    ["unpaid", "rejected"].includes(order.payment_status) &&
    order.payment_plan !== "cod_only"
  const canCancel =
    order.order_status === "pending_confirmation" &&
    ["unpaid", "pending_verification", "rejected"].includes(
      order.payment_status,
    )

  const pendingSubstitutions = safeSubstitutions.filter(
    (substitution) => substitution.decision === "pending",
  )
  if (!canSubmitPayment && !canCancel && pendingSubstitutions.length === 0) return null

  function submitPayment() {
    startTransition(async () => {
      const result = await submitCustomerPaymentAction({
        orderId: order.id,
        method,
        senderPhone,
        externalReference,
        replacesAttemptId: correctionAttempt?.id,
      })
      if (result.ok) {
        setSenderPhone("")
        setExternalReference("")
        toast.success(result.message)
      } else {
        toast.error(result.message)
      }
    })
  }

  function cancelOrder() {
    startTransition(async () => {
      const result = await cancelCustomerOrderAction(order.id)
      if (result.ok) toast.success(result.message)
      else toast.error(result.message)
    })
  }

  return (
    <section aria-labelledby="order-actions-heading" className="border-t pt-5">
      <h2 id="order-actions-heading" className="text-base font-semibold">
        Next action
      </h2>
      {canSubmitPayment ? (
        <div className="mt-3 grid gap-3 sm:grid-cols-2">
          <label className="grid gap-1.5 text-sm font-medium">
            Payment method
            <select
              value={method}
              onChange={(event) => setMethod(event.target.value as typeof method)}
              className="h-10 rounded-md border border-border bg-background px-3"
            >
              <option value="bkash_manual">bKash</option>
              <option value="nagad_manual">Nagad</option>
            </select>
          </label>
          <label className="grid gap-1.5 text-sm font-medium">
            Sender number
            <input
              value={senderPhone}
              onChange={(event) => setSenderPhone(event.target.value)}
              className="h-10 rounded-md border border-border bg-background px-3"
              placeholder="01XXXXXXXXX"
            />
          </label>
          <label className="grid gap-1.5 text-sm font-medium sm:col-span-2">
            Transaction ID
            <input
              value={externalReference}
              onChange={(event) => setExternalReference(event.target.value)}
              className="h-10 rounded-md border border-border bg-background px-3 font-mono"
              placeholder="Enter the bKash or Nagad transaction ID"
            />
          </label>
          <Button
            type="button"
            disabled={pending}
            onClick={submitPayment}
            className="sm:col-span-2 sm:w-fit"
          >
            Submit payment for verification
          </Button>
          {correctionAttempt?.correction_deadline && <p className="text-xs font-semibold text-amber-800 sm:col-span-2">Submit the corrected payment before {new Intl.DateTimeFormat("en-BD", { dateStyle: "medium", timeStyle: "short", timeZone: "Asia/Dhaka" }).format(new Date(correctionAttempt.correction_deadline))}.</p>}
        </div>
      ) : null}
      {canCancel ? (
        <Button
          type="button"
          variant="outline"
          disabled={pending}
          onClick={cancelOrder}
          className="mt-3"
        >
          Cancel pending order
        </Button>
      ) : null}
      {pendingSubstitutions.map((substitution) => <div key={substitution.id} className="mt-4 rounded-lg border border-amber-200 bg-amber-50 p-4"><p className="font-semibold">Production substitution requested</p><p className="mt-1 text-sm text-amber-900">{substitution.quantity} unit(s){substitution.price_adjustment < 0 ? " include a price credit" : ""}. Reply before {new Intl.DateTimeFormat("en-BD", { dateStyle: "medium", timeStyle: "short", timeZone: "Asia/Dhaka" }).format(new Date(substitution.deadline))}.</p><div className="mt-3 flex flex-wrap gap-2">{(["accepted", "wait_replacement", "cancelled"] as const).map((decision) => <Button key={decision} size="sm" variant={decision === "accepted" ? "default" : "outline"} disabled={pending} onClick={() => startTransition(async () => { const result = await decideCustomerSubstitutionAction(substitution.id, decision); if (result.ok) toast.success(result.message); else toast.error(result.message) })}>{decision.replaceAll("_", " ")}</Button>)}</div></div>)}
    </section>
  )
}
