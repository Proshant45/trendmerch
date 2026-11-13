"use client"

import { useState, useTransition } from "react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { approvePreorderAction, confirmPreorderAction } from "@/features/orders/actions/orders-actions"
import { preorderCapabilities, type Order } from "@/lib/domain/orders"

export function PreorderOperations({ order }: { order: Order }) {
  const [pending, startTransition] = useTransition()
  const [reason, setReason] = useState("")
  const { canConfirm, canApprove, canCancel } = preorderCapabilities(order)

  if (!canConfirm && !canApprove && !canCancel) {
    return (
      <Card>
        <CardHeader className="border-b"><CardTitle>Preorder workflow</CardTitle></CardHeader>
        <CardContent><p className="text-sm text-muted-foreground">This preorder has no pending confirmation action.</p></CardContent>
      </Card>
    )
  }

  return (
    <Card>
      <CardHeader className="border-b">
        <CardTitle>Preorder workflow</CardTitle>
        <p className="text-xs leading-relaxed text-muted-foreground">
          Verified advance payments can be confirmed. Use approval only for an audited exception.
        </p>
      </CardHeader>
      <CardContent className="grid gap-4">
        <div className="flex flex-wrap gap-2">
          <Button
            disabled={!canConfirm || pending}
            onClick={() => startTransition(async () => {
              const result = await confirmPreorderAction(order.id)
              if (result.ok) toast.success(result.message)
              else toast.error(result.message)
            })}
          >
            {pending && canConfirm ? "Confirming…" : "Confirm paid preorder"}
          </Button>
          <Button
            variant="outline"
            disabled={!canApprove || pending || !reason.trim()}
            onClick={() => startTransition(async () => {
              const result = await approvePreorderAction(order.id, reason)
              if (result.ok) toast.success(result.message)
              else toast.error(result.message)
            })}
          >
            Approve exception
          </Button>
        </div>
        {canApprove && (
          <label className="grid gap-1.5 text-xs font-medium" htmlFor="preorder-approval-reason">
            Approval reason
            <Input
              id="preorder-approval-reason"
              value={reason}
              onChange={(event) => setReason(event.target.value)}
              placeholder="Required for an unpaid or exceptional preorder"
              maxLength={500}
            />
          </label>
        )}
        {canConfirm && <p className="text-xs text-muted-foreground">Payment verification has satisfied the required preorder advance.</p>}
      </CardContent>
    </Card>
  )
}
