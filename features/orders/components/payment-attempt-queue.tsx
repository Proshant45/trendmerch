"use client"

import { useState, useTransition } from "react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import type { PaymentAttempt } from "@/lib/api/orders"
import { formatBDT } from "@/lib/format/money"
import { rejectPaymentAttemptAction, verifyPaymentAttemptAction } from "../actions/orders-actions"

export function PaymentAttemptQueue({ attempts }: { attempts: PaymentAttempt[] }) {
  const [pending, startTransition] = useTransition()
  const [rejectionReason, setRejectionReason] = useState<Record<string, string>>({})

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
      const result = await rejectPaymentAttemptAction(id, rejectionReason[id] ?? "")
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
        {attempts.map((attempt) => (
          <div key={attempt.id} className="grid gap-3 rounded-lg border p-4 md:grid-cols-[1fr_auto]">
            <div className="space-y-1 text-sm">
              <p className="font-semibold">{attempt.method} · {formatBDT(attempt.amount)}</p>
              <p className="text-xs text-muted-foreground">Order {attempt.order_id}</p>
              <p className="text-xs">Sender: {attempt.sender_phone || "—"} · TxID: {attempt.external_reference || "—"}</p>
              <p className="text-xs font-semibold uppercase text-amber-700">{attempt.status.replaceAll("_", " ")}</p>
            </div>
            <div className="flex flex-col gap-2 md:min-w-64">
              <Button size="sm" disabled={pending} onClick={() => verify(attempt.id)}>Verify payment</Button>
              <input value={rejectionReason[attempt.id] ?? ""} onChange={(event) => setRejectionReason((current) => ({ ...current, [attempt.id]: event.target.value }))} placeholder="Rejection reason" className="rounded border px-2 py-2 text-xs" />
              <Button size="sm" variant="outline" disabled={pending || !(rejectionReason[attempt.id] ?? "").trim()} onClick={() => reject(attempt.id)}>Reject payment</Button>
            </div>
          </div>
        ))}
      </CardContent>
    </Card>
  )
}
