import Link from "next/link"

import { PageHeader } from "@/components/admin/page-header"
import { StatusBadge } from "@/components/admin/status-badge"
import { Button } from "@/components/ui/button"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"
import { getActiveProductionPlan, listDrops, listProductionBatches } from "@/lib/api/drops"
import { requireAdminToken } from "@/lib/auth/session"

export default async function ProductionBatchesPage() {
  const token = await requireAdminToken()
  const drops = (await listDrops(token).catch(() => [])).filter((drop) => ["production_pending", "in_production", "production_complete"].includes(drop.status))
  const groups = await Promise.all(drops.map(async (drop) => {
    const plan = await getActiveProductionPlan(token, drop.id).catch(() => null)
    return { drop, batches: plan ? await listProductionBatches(token, plan.id).catch(() => []) : [] }
  }))
  const rows = groups.flatMap(({ drop, batches }) => batches.map((batch) => ({ drop, batch })))
  return <><PageHeader title="Production batches" description="Track vendor commitments and receiving outcomes across active Drops." /><div className="p-4 sm:p-6"><div className="overflow-hidden rounded-xl border bg-card"><Table><TableHeader><TableRow><TableHead>Batch</TableHead><TableHead>Drop</TableHead><TableHead>Status</TableHead><TableHead>Committed</TableHead><TableHead>Accepted</TableHead><TableHead /></TableRow></TableHeader><TableBody>{rows.map(({ drop, batch }) => <TableRow key={batch.id}><TableCell className="font-mono text-xs font-semibold">{batch.batch_number}</TableCell><TableCell>{drop.name}</TableCell><TableCell><StatusBadge label={batch.status} tone={batch.status === "completed" ? "green" : batch.status === "failed" ? "red" : "amber"} /></TableCell><TableCell>{batch.items.reduce((sum, item) => sum + item.committed_quantity, 0)}</TableCell><TableCell>{batch.items.reduce((sum, item) => sum + item.accepted_quantity, 0)}</TableCell><TableCell><Button size="sm" variant="outline" render={<Link href={`/admin/drops/${drop.id}`} />}>Manage</Button></TableCell></TableRow>)}{rows.length === 0 && <TableRow><TableCell colSpan={6} className="h-24 text-center text-muted-foreground">No active production batches.</TableCell></TableRow>}</TableBody></Table></div></div></>
}
