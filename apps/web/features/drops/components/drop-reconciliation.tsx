"use client"

import { useState, useTransition } from "react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { finalizeDropAction } from "@/features/drops/actions/production-actions"
import type { DropReconciliation } from "@/lib/api/drops"

export function DropReconciliationPanel({ dropId, reconciliation }: { dropId: string; reconciliation: DropReconciliation }) {
  const [pending, startTransition] = useTransition()
  const [reason, setReason] = useState("")
  const [overrides, setOverrides] = useState<string[]>([])
  const blockers = reconciliation.unresolved_payment_attempts + reconciliation.open_correction_windows + reconciliation.pending_cancellations

  function finalize() {
    startTransition(async () => {
      const result = await finalizeDropAction(dropId, overrides, reason.trim())
      if (result.ok) toast.success(result.message)
      else toast.error(result.message)
    })
  }

  return (
    <div className="grid gap-5">
      <div className="grid gap-3 sm:grid-cols-3">
        <Metric label="Submitted demand" value={reconciliation.submitted_quantity} />
        <Metric label="Confirmed demand" value={reconciliation.confirmed_quantity} />
        <Metric label="Open blockers" value={blockers} danger={blockers > 0} />
      </div>
      <div className="overflow-hidden rounded-lg border">
        <table className="w-full text-sm">
          <thead className="bg-muted/60 text-left text-xs"><tr><th className="p-3">Product</th><th className="p-3">Confirmed / minimum</th><th className="p-3">Decision</th></tr></thead>
          <tbody>{reconciliation.products.map((product) => {
            const below = product.decision === "below_minimum"
            return <tr key={product.product_id} className="border-t"><td className="p-3 font-medium">{product.product_name}</td><td className="p-3 tabular-nums">{product.confirmed_quantity} / {product.production_minimum}</td><td className="p-3">{below ? <label className="flex items-center gap-2"><input type="checkbox" checked={overrides.includes(product.product_id)} onChange={(event) => setOverrides((current) => event.target.checked ? [...current, product.product_id] : current.filter((id) => id !== product.product_id))} />Approve below minimum</label> : "Minimum met"}</td></tr>
          })}</tbody>
        </table>
      </div>
      <div className="grid gap-2 sm:grid-cols-[1fr_auto]">
        <Input value={reason} onChange={(event) => setReason(event.target.value)} placeholder="Finalization or minimum-override reason" />
        <Button disabled={pending || blockers > 0 || !reconciliation.can_finalize || !reason.trim()} onClick={finalize}>{pending ? "Finalizing…" : "Finalize production plan"}</Button>
      </div>
      {blockers > 0 && <p className="text-xs text-destructive">Resolve {reconciliation.unresolved_payment_attempts} payment attempt(s), {reconciliation.open_correction_windows} correction window(s), and {reconciliation.pending_cancellations} cancellation request(s) before finalizing.</p>}
    </div>
  )
}

function Metric({ label, value, danger = false }: { label: string; value: number; danger?: boolean }) {
  return <div className="rounded-lg bg-muted/55 p-4"><p className="text-xs text-muted-foreground">{label}</p><p className={danger ? "mt-1 text-2xl font-semibold text-destructive" : "mt-1 text-2xl font-semibold"}>{value}</p></div>
}
