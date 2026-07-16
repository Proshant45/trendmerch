"use client"

import { useState, useTransition } from "react"
import { Loader2Icon } from "lucide-react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { dropLifecycleAction, extendDropAction } from "@/features/drops/actions/drops-actions"
import type { DropStatus } from "@/lib/domain/drops"

type Operation = "schedule" | "open_now" | "close_early" | "cancel" | "cancel_production" | "archive" | "revise_terms" | "reconcile_legacy"

type Choice = { operation: Operation; label: string; permission: string; reason?: boolean; destructive?: boolean }

const operations: Partial<Record<DropStatus, Choice[]>> = {
  draft: [
    { operation: "schedule", label: "Schedule", permission: "drops.manage" },
    { operation: "open_now", label: "Open now", permission: "drops.activate" },
    { operation: "cancel", label: "Cancel drop", permission: "drops.cancel", reason: true, destructive: true },
  ],
  scheduled: [
    { operation: "open_now", label: "Open now", permission: "drops.activate" },
    { operation: "revise_terms", label: "Publish revised terms", permission: "drops.promise.change", reason: true },
    { operation: "cancel", label: "Cancel drop", permission: "drops.cancel", reason: true, destructive: true },
  ],
  live: [
    { operation: "close_early", label: "Close early", permission: "drops.promise.change", reason: true },
    { operation: "cancel", label: "Cancel drop", permission: "drops.cancel", reason: true, destructive: true },
  ],
  production_pending: [
    { operation: "cancel_production", label: "Cancel production", permission: "drops.cancel", reason: true, destructive: true },
  ],
  production_complete: [{ operation: "archive", label: "Archive drop", permission: "drops.production.manage" }],
}

export function DropStatusManager({ dropId, currentStatus, permissions, legacyLifecycle = false }: { dropId: string; currentStatus: DropStatus; permissions: string[]; legacyLifecycle?: boolean }) {
  const [pending, startTransition] = useTransition()
  const [reason, setReason] = useState("")
  const [closeAt, setCloseAt] = useState("")
  const [deliveryStart, setDeliveryStart] = useState("")
  const [deliveryEnd, setDeliveryEnd] = useState("")
  const allowed = new Set(permissions)
  const choices = (operations[currentStatus] ?? []).filter((choice) => allowed.has(choice.permission))
  if (legacyLifecycle && allowed.has("drops.manage")) choices.unshift({ operation: "reconcile_legacy", label: "Reconcile legacy lifecycle", permission: "drops.manage", reason: true })

  function run(choice: (typeof choices)[number]) {
    if (choice.reason && !reason.trim()) {
      toast.error("Enter an audit reason first.")
      return
    }
    if (choice.destructive && !window.confirm(`${choice.label}? This action cannot be reversed.`)) return
    startTransition(async () => {
      const result = await dropLifecycleAction(dropId, choice.operation, reason.trim())
      if (result.ok) toast.success(result.message)
      else toast.error(result.message)
    })
  }

  function extendPromise() {
    if (!reason.trim() || !closeAt || !deliveryStart || !deliveryEnd) {
      toast.error("Enter the new dates and an audit reason.")
      return
    }
    startTransition(async () => {
      const result = await extendDropAction(dropId, { closes_at: closeAt, estimated_delivery_start: deliveryStart, estimated_delivery_end: deliveryEnd, reason: reason.trim() })
      if (result.ok) toast.success(result.message)
      else toast.error(result.message)
    })
  }

  return (
    <div className="grid gap-3 border-t pt-4">
      <div>
        <p className="text-sm font-semibold">Available lifecycle commands</p>
        <p className="mt-0.5 text-xs text-muted-foreground">Commands are audited and revalidated by the backend.</p>
      </div>
      {choices.some((choice) => choice.reason) && (
        <Input value={reason} onChange={(event) => setReason(event.target.value)} placeholder="Audit reason for promise changes or cancellation" maxLength={500} />
      )}
      {currentStatus === "live" && allowed.has("drops.promise.change") && (
        <div className="grid gap-2 rounded-md border p-3 sm:grid-cols-3">
          <Input type="datetime-local" value={closeAt} onChange={(event) => setCloseAt(event.target.value)} aria-label="New close time" />
          <Input type="datetime-local" value={deliveryStart} onChange={(event) => setDeliveryStart(event.target.value)} aria-label="New delivery start" />
          <Input type="datetime-local" value={deliveryEnd} onChange={(event) => setDeliveryEnd(event.target.value)} aria-label="New delivery end" />
          <Button className="sm:col-span-3" size="sm" variant="outline" disabled={pending} onClick={extendPromise}>Extend customer promise</Button>
        </div>
      )}
      <div className="flex flex-wrap gap-2">
        {choices.map((choice) => (
          <Button key={choice.operation} size="sm" variant={choice.destructive ? "destructive" : "outline"} disabled={pending} onClick={() => run(choice)}>
            {pending && <Loader2Icon className="size-4 animate-spin" aria-hidden />}
            {choice.label}
          </Button>
        ))}
        {choices.length === 0 && <p className="text-xs text-muted-foreground">No direct lifecycle command is available in this phase.</p>}
      </div>
    </div>
  )
}
