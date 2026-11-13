import Link from "next/link"

import { PageHeader } from "@/components/admin/page-header"
import { StatusBadge } from "@/components/admin/status-badge"
import { Button } from "@/components/ui/button"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"
import { listRefundObligations } from "@/lib/api/orders"
import { requireAdminToken } from "@/lib/auth/session"
import { formatDateTime } from "@/lib/format/date"
import { formatBDT } from "@/lib/format/money"

export default async function RefundsPage() {
  const obligations = await listRefundObligations(await requireAdminToken()).catch(() => [])
  return <><PageHeader title="Refund obligations" description="Settle money owed after preorder cancellations, shortages, and substitution credits." /><div className="p-4 sm:p-6"><div className="overflow-hidden rounded-xl border bg-card"><Table><TableHeader><TableRow><TableHead>Order</TableHead><TableHead>Reason</TableHead><TableHead>Amount</TableHead><TableHead>Settled</TableHead><TableHead>Status</TableHead><TableHead>Created</TableHead><TableHead /></TableRow></TableHeader><TableBody>{obligations.map((item) => <TableRow key={item.id}><TableCell className="font-mono text-xs font-semibold">{item.order_number}</TableCell><TableCell>{item.reason}</TableCell><TableCell>{formatBDT(item.amount)}</TableCell><TableCell>{formatBDT(item.settled_amount)}</TableCell><TableCell><StatusBadge label={item.status.replaceAll("_", " ")} tone={item.status === "settled" ? "green" : "amber"} /></TableCell><TableCell>{formatDateTime(item.created_at)}</TableCell><TableCell><Button size="sm" variant="outline" render={<Link href={`/admin/orders/${item.order_id}`} />}>Open order</Button></TableCell></TableRow>)}{obligations.length === 0 && <TableRow><TableCell colSpan={7} className="h-24 text-center text-muted-foreground">No refund obligations.</TableCell></TableRow>}</TableBody></Table></div></div></>
}
