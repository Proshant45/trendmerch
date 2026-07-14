"use client"

import { useState, useTransition } from "react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import type { CustomerOrderDetail } from "@/lib/api/customer"
import {
  cancelCustomerOrderAction,
  submitCustomerPaymentAction,
} from "../actions/customer-order-actions"

export function CustomerOrderActions({ order }: { order: CustomerOrderDetail }) {
  const [method, setMethod] = useState<"bkash_manual" | "nagad_manual">(
    order.primary_payment_method === "nagad_manual"
      ? "nagad_manual"
      : "bkash_manual",
  )
  const [senderPhone, setSenderPhone] = useState("")
  const [externalReference, setExternalReference] = useState("")
  const [pending, startTransition] = useTransition()

  const canSubmitPayment =
    order.order_status === "pending_confirmation" &&
    ["unpaid", "rejected"].includes(order.payment_status) &&
    order.payment_plan !== "cod_only"
  const canCancel =
    order.order_status === "pending_confirmation" &&
    ["unpaid", "pending_verification", "rejected"].includes(
      order.payment_status,
    )

  if (!canSubmitPayment && !canCancel) return null

  function submitPayment() {
    startTransition(async () => {
      const result = await submitCustomerPaymentAction({
        orderId: order.id,
        method,
        senderPhone,
        externalReference,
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
    </section>
  )
}
