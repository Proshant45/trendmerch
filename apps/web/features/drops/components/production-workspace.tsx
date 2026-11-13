"use client"

import { useMemo, useState, useTransition } from "react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { adjustBatchAction, cancelShortageAction, completeBatchAction, createBatchAction, createSubstitutionAction, createVendorAction, decideSubstitutionAction, failBatchAction, replaceBatchAction, revisePlanAction, startBatchAction, updateVendorAction } from "@/features/drops/actions/production-actions"
import type { ProductionAllocation, ProductionBatch, ProductionPlan, ProductionPlanItem, Vendor } from "@/lib/api/drops"

export function ProductionWorkspace({ dropId, plan, batches, vendors }: { dropId: string; plan: ProductionPlan; batches: ProductionBatch[]; vendors: Vendor[] }) {
  const [pending, startTransition] = useTransition()
  const [vendorId, setVendorId] = useState(vendors.find((vendor) => vendor.active)?.id ?? "")
  const [vendorCode, setVendorCode] = useState("")
  const [vendorName, setVendorName] = useState("")
  const [revisionReason, setRevisionReason] = useState("")
  const [planQuantities, setPlanQuantities] = useState<Record<string, number>>(() => Object.fromEntries(plan.items.map((item) => [item.id, item.quantity])))
  const quantities = useMemo(() => plan.items.filter((item) => item.outstanding_quantity > 0).map((item) => ({ production_plan_item_id: item.id, quantity: item.outstanding_quantity })), [plan.items])

  function notify(work: () => Promise<{ ok: boolean; message: string }>) {
    startTransition(async () => {
      const result = await work()
      if (result.ok) toast.success(result.message)
      else toast.error(result.message)
    })
  }

  return (
    <div className="grid gap-6">
      <div className="flex flex-wrap items-center justify-between gap-3"><div><p className="font-semibold">Production plan v{plan.version}</p><p className="text-xs text-muted-foreground">Locked quantities, allocation, shortages, and batch progress.</p></div><a className="text-sm font-semibold text-brand-accent-ink" href={`/api/production/plan/${plan.id}`}>Export CSV</a></div>
      <div className="overflow-hidden rounded-lg border"><table className="w-full text-sm"><thead className="bg-muted/60 text-left text-xs"><tr><th className="p-3">SKU</th><th className="p-3">Planned</th><th className="p-3">Outstanding</th><th className="p-3">Allocated</th><th className="p-3">Shortages</th></tr></thead><tbody>{plan.items.map((item) => <tr key={item.id} className="border-t"><td className="p-3 font-mono text-xs font-semibold">{item.sku}</td><td className="p-3"><Input className="w-24" type="number" min={0} value={planQuantities[item.id]} onChange={(event) => setPlanQuantities((current) => ({ ...current, [item.id]: Number(event.target.value) }))} aria-label={`Revised quantity for ${item.sku}`} /></td><td className="p-3">{item.outstanding_quantity}</td><td className="p-3">{item.allocations.reduce((sum, allocation) => sum + allocation.accepted_quantity, 0)}</td><td className="p-3">{item.shortages.reduce((sum, shortage) => sum + shortage.quantity - shortage.resolved_quantity, 0)}</td></tr>)}</tbody></table></div>
      <div className="flex flex-wrap gap-2"><Input className="min-w-64 flex-1" value={revisionReason} onChange={(event) => setRevisionReason(event.target.value)} placeholder="Required reason for plan revision" /><Button variant="outline" disabled={pending || !revisionReason.trim()} onClick={() => notify(() => revisePlanAction(dropId, plan.id, plan.items.map((item) => ({ production_plan_item_id: item.id, quantity: planQuantities[item.id] })), revisionReason))}>Publish plan revision</Button></div>
      {plan.items.some((item) => item.shortages.some((shortage) => shortage.status !== "resolved")) && <div className="grid gap-3"><p className="text-sm font-semibold">Shortages and customer decisions</p>{plan.items.map((item) => <ExceptionCard key={item.id} dropId={dropId} item={item} pending={pending} notify={notify} />)}</div>}

      <div className="grid gap-3 rounded-lg border p-4 sm:grid-cols-[1fr_1fr_auto]"><Input value={vendorCode} onChange={(event) => setVendorCode(event.target.value)} placeholder="Vendor code" /><Input value={vendorName} onChange={(event) => setVendorName(event.target.value)} placeholder="Vendor name" /><Button variant="outline" disabled={pending || !vendorCode.trim() || !vendorName.trim()} onClick={() => notify(() => createVendorAction(dropId, { code: vendorCode, name: vendorName }))}>Add vendor</Button></div>
      <div className="flex flex-wrap gap-2">{vendors.map((vendor) => <Button key={vendor.id} size="sm" variant="ghost" disabled={pending} onClick={() => notify(() => updateVendorAction(dropId, vendor, !vendor.active))}>{vendor.code}: {vendor.active ? "Deactivate" : "Activate"}</Button>)}</div>
      <div className="flex flex-wrap gap-2"><select className="h-9 rounded-md border bg-background px-3 text-sm" value={vendorId} onChange={(event) => setVendorId(event.target.value)}><option value="">Select vendor</option>{vendors.filter((vendor) => vendor.active).map((vendor) => <option key={vendor.id} value={vendor.id}>{vendor.code} · {vendor.name}</option>)}</select><Button disabled={pending || !vendorId || quantities.length === 0} onClick={() => notify(() => createBatchAction(dropId, plan.id, vendorId, quantities))}>Create batch for outstanding units</Button></div>

      <div className="grid gap-3">{batches.map((batch) => <BatchCard key={batch.id} dropId={dropId} batch={batch} vendors={vendors} pending={pending} notify={notify} />)}{batches.length === 0 && <p className="rounded-lg bg-muted/55 p-4 text-sm text-muted-foreground">No production batches yet.</p>}</div>
    </div>
  )
}

function ExceptionCard({ dropId, item, pending, notify }: { dropId: string; item: ProductionPlanItem; pending: boolean; notify: (work: () => Promise<{ ok: boolean; message: string }>) => void }) {
  const unresolved = item.shortages.reduce((sum, shortage) => sum + Math.max(0, shortage.quantity - shortage.resolved_quantity), 0)
  const [reason, setReason] = useState("")
  if (unresolved === 0) return null
  return <div className="rounded-lg border border-amber-200 bg-amber-50/50 p-4"><div className="flex flex-wrap items-center justify-between gap-3"><div><p className="font-mono text-xs font-semibold">{item.sku}</p><p className="text-xs text-amber-900">{unresolved} unresolved unit(s)</p></div><Button size="sm" variant="destructive" disabled={pending || !reason.trim()} onClick={() => notify(() => cancelShortageAction(dropId, item.id, unresolved, reason))}>Cancel and refund shortage</Button></div><Input className="mt-3" value={reason} onChange={(event) => setReason(event.target.value)} placeholder="Required shortage resolution reason" />{item.allocations.filter((allocation) => allocation.committed_quantity > allocation.accepted_quantity + allocation.cancelled_quantity).map((allocation) => <SubstitutionForm key={allocation.id} dropId={dropId} allocation={allocation} pending={pending} notify={notify} />)}</div>
}

function SubstitutionForm({ dropId, allocation, pending, notify }: { dropId: string; allocation: ProductionAllocation; pending: boolean; notify: (work: () => Promise<{ ok: boolean; message: string }>) => void }) {
  const [replacement, setReplacement] = useState("")
  const [evidence, setEvidence] = useState("")
  const [reason, setReason] = useState("")
  const [deadline] = useState(() => new Date(Date.now() + 48 * 60 * 60 * 1000).toISOString())
  const remaining = allocation.committed_quantity - allocation.accepted_quantity - allocation.cancelled_quantity
  return <div className="mt-4 grid gap-2 border-t border-amber-200 pt-3"><p className="text-xs font-semibold">Allocation {allocation.order_item_id} · {remaining} unit(s)</p>{allocation.substitutions.map((substitution) => <div key={substitution.id} className="flex flex-wrap items-center gap-2 text-xs"><span>{substitution.decision.replaceAll("_", " ")} · {substitution.quantity} unit(s)</span>{substitution.decision === "pending" && <>{(["accepted", "wait_replacement", "cancelled"] as const).map((decision) => <Button key={decision} size="xs" variant="outline" disabled={pending} onClick={() => notify(() => decideSubstitutionAction(dropId, substitution.id, decision, evidence || "staff recorded customer contact", reason || decision))}>{decision.replaceAll("_", " ")}</Button>)}</>}</div>)}<div className="grid gap-2 sm:grid-cols-3"><Input value={replacement} onChange={(event) => setReplacement(event.target.value)} placeholder="Replacement variant UUID" /><Input value={evidence} onChange={(event) => setEvidence(event.target.value)} placeholder="Contact evidence" /><Input value={reason} onChange={(event) => setReason(event.target.value)} placeholder="Reason" /></div><Button size="sm" variant="outline" className="w-fit" disabled={pending || !replacement || !evidence || !reason} onClick={() => notify(() => createSubstitutionAction(dropId, allocation.id, { replacement_variant_id: replacement, quantity: remaining, contact_evidence: evidence, reason, deadline, price_adjustment: 0 }))}>Request substitution</Button></div>
}

function BatchCard({ dropId, batch, vendors, pending, notify }: { dropId: string; batch: ProductionBatch; vendors: Vendor[]; pending: boolean; notify: (work: () => Promise<{ ok: boolean; message: string }>) => void }) {
  const [reason, setReason] = useState("")
  const [replacementVendor, setReplacementVendor] = useState(vendors.find((vendor) => vendor.active)?.id ?? "")
  const [quantities, setQuantities] = useState<Record<string, number>>(() => Object.fromEntries(batch.items.map((item) => [item.id, item.committed_quantity])))
  const outcomes = batch.items.map((item) => ({ production_batch_item_id: item.id, accepted_quantity: item.committed_quantity, rejected_quantity: 0, surplus_quantity: 0 }))
  const commandItems = batch.items.map((item) => ({ production_plan_item_id: item.production_plan_item_id, quantity: quantities[item.id] }))
  return <div className="rounded-lg border p-4"><div className="flex flex-wrap items-center justify-between gap-3"><div><p className="font-mono text-sm font-semibold">{batch.batch_number}</p><p className="text-xs text-muted-foreground">{batch.status.replaceAll("_", " ")} · {batch.items.reduce((sum, item) => sum + item.committed_quantity, 0)} units</p></div><div className="flex flex-wrap gap-2"><a className="self-center text-xs font-semibold text-brand-accent-ink" href={`/api/production/batch/${batch.id}`}>CSV</a>{batch.status === "draft" && <Button size="sm" variant="outline" disabled={pending || !reason.trim()} onClick={() => notify(() => adjustBatchAction(dropId, batch.id, commandItems, reason))}>Adjust</Button>}{batch.status === "draft" && <Button size="sm" disabled={pending} onClick={() => notify(() => startBatchAction(dropId, batch.id))}>Start batch</Button>}{batch.status === "started" && <Button size="sm" disabled={pending} onClick={() => notify(() => completeBatchAction(dropId, batch.id, outcomes, reason || "Production received"))}>Complete as accepted</Button>}{(batch.status === "draft" || batch.status === "started") && <Button size="sm" variant="destructive" disabled={pending || !reason.trim()} onClick={() => notify(() => failBatchAction(dropId, batch.id, reason))}>Fail batch</Button>}</div></div>{batch.status === "draft" && <div className="mt-3 flex flex-wrap gap-2">{batch.items.map((item) => <Input key={item.id} className="w-28" type="number" min={1} value={quantities[item.id]} onChange={(event) => setQuantities((current) => ({ ...current, [item.id]: Number(event.target.value) }))} aria-label={`Batch quantity for ${item.production_plan_item_id}`} />)}</div>}{(batch.status === "draft" || batch.status === "started") && <Input className="mt-3" value={reason} onChange={(event) => setReason(event.target.value)} placeholder="Required reason for adjustment/failure; optional receiving note" />}{batch.status === "failed" && <div className="mt-3 flex gap-2"><select className="h-9 rounded-md border bg-background px-3 text-sm" value={replacementVendor} onChange={(event) => setReplacementVendor(event.target.value)}>{vendors.filter((vendor) => vendor.active).map((vendor) => <option key={vendor.id} value={vendor.id}>{vendor.code}</option>)}</select><Button size="sm" disabled={pending || !replacementVendor} onClick={() => notify(() => replaceBatchAction(dropId, batch.id, replacementVendor, commandItems))}>Create replacement</Button></div>}</div>
}
