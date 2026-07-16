"use client"

import { useState, useTransition } from "react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import {
  PAYMENT_REJECTION_REASONS,
  type PaymentAttempt,
  type PaymentRejectionReason,
} from "@/lib/api/orders"
import { formatBDT } from "@/lib/format/money"
import { rejectPaymentAttemptAction, verifyPaymentAttemptAction } from "../actions/orders-actions"

const STATUS_SUBMITTED = "submitted"
const STATUS_AMOUNT_MISMATCH = "amount_mismatch"

const METHOD_LABELS: Record<string, string> = {
  bkash_manual: "bKash (manual)",
  nagad_manual: "Nagad (manual)",
}

const REASON_LABELS: Record<PaymentRejectionReason, string> = {
  wrong_amount: "Wrong amount",
  transaction_not_found: "Transaction not found",
  sender_phone_mismatch: "Sender phone mismatch",
  duplicate_payment: "Duplicate payment",
  suspected_fraud: "Suspected fraud",
  expired_window: "Expired confirmation window",
  other: "Other (add a note)",
}

function methodLabel(method: string) {
  return METHOD_LABELS[method] ?? method
}

export function PaymentAttemptQueue({ attempts }: { attempts: PaymentAttempt[] }) {
  const [pending, startTransition] = useTransition()
  const [rejectionReason, setRejectionReason] = useState<Record<string, string>>({})
  const [rejectionNote, setRejectionNote] = useState<Record<string, string>>({})

  function verify(id: string) {
    startTransition(async () => {
      const result = await verifyPaymentAttemptAction(id)
      if (result.ok) toast.success(result.message)
      else toast.error(result.message)
      if (result.ok) window.location.reload()
    })
  }

  function reject(id: string) {
    startTransition(async () => {
      const result = await rejectPaymentAttemptAction(
        id,
        rejectionReason[id] ?? "",
        rejectionNote[id] ?? "",
      )
      if (result.ok) toast.success(result.message)
      else toast.error(result.message)
      if (result.ok) window.location.reload()
    })
  }

  return (
    <Card>
      <CardHeader><CardTitle>Pending manual payments</CardTitle></CardHeader>
      <CardContent className="space-y-3">
        {attempts.length === 0 && <p className="text-sm text-muted-foreground">No payment attempts require review.</p>}
        {attempts.map((attempt) => {
          const canVerify = attempt.status === STATUS_SUBMITTED
          const mismatched = attempt.status === STATUS_AMOUNT_MISMATCH
          const reason = rejectionReason[attempt.id] ?? ""
          const note = rejectionNote[attempt.id] ?? ""
          const canReject = !!reason
          return (
            <div key={attempt.id} className="grid gap-3 rounded-lg border p-4 md:grid-cols-[1fr_auto]">
              <div className="space-y-1 text-sm">
                <p className="font-semibold">{methodLabel(attempt.method)} · {formatBDT(attempt.amount)}</p>
                <p className="text-xs text-muted-foreground">Order {attempt.order_id}</p>
                <p className="text-xs">Sender: {attempt.sender_phone || "—"} · TxID: {attempt.external_reference || "—"}</p>
                <p className="text-xs font-semibold uppercase text-amber-700">{attempt.status.replaceAll("_", " ")}</p>
                {attempt.replaces_attempt_id && <p className="text-xs text-muted-foreground">Correction for attempt {attempt.replaces_attempt_id}</p>}
                {attempt.correction_deadline && <p className="text-xs font-semibold text-amber-800">Correction deadline: {new Intl.DateTimeFormat("en-BD", { dateStyle: "medium", timeStyle: "short", timeZone: "Asia/Dhaka" }).format(new Date(attempt.correction_deadline))}</p>}
                {mismatched && (
                  <p className="text-xs text-destructive">
                    Submitted amount does not match the order total — open the order to confirm, then reject this attempt so the customer can resubmit.
                  </p>
                )}
              </div>
              <div className="flex flex-col gap-2 md:min-w-64">
                <Button size="sm" disabled={pending || !canVerify} onClick={() => verify(attempt.id)}>
                  {canVerify ? "Verify payment" : "Cannot verify"}
                </Button>
                <select
                  value={reason}
                  onChange={(event) => setRejectionReason((current) => ({ ...current, [attempt.id]: event.target.value }))}
                  disabled={pending}
                  className="rounded border px-2 py-2 text-xs"
                >
                  <option value="">Select rejection reason…</option>
                  {PAYMENT_REJECTION_REASONS.map((code) => (
                    <option key={code} value={code}>{REASON_LABELS[code]}</option>
                  ))}
                </select>
                <input
                  value={note}
                  onChange={(event) => setRejectionNote((current) => ({ ...current, [attempt.id]: event.target.value }))}
                  placeholder={reason === "other" ? "Required: explain why" : "Optional note (max 500 chars)"}
                  maxLength={500}
                  className="rounded border px-2 py-2 text-xs"
                />
                <Button size="sm" variant="outline" disabled={pending || !canReject} onClick={() => reject(attempt.id)}>
                  Reject payment
                </Button>
              </div>
            </div>
          )
        })}
      </CardContent>
    </Card>
  )
}
