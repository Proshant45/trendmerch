import { PageHeader } from "@/components/admin/page-header"
import { StatusBadge } from "@/components/admin/status-badge"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"
import { NoticeRetryButton } from "@/features/drops/components/notice-retry-button"
import { listCustomerNotices } from "@/lib/api/notices"
import { requireAdminToken } from "@/lib/auth/session"
import { formatDateTime } from "@/lib/format/date"

export default async function CustomerNoticesPage() {
  const notices = await listCustomerNotices(await requireAdminToken())
  return <><PageHeader title="Customer notices" description="Monitor durable lifecycle messages and retry exhausted delivery attempts." /><div className="p-4 sm:p-6"><div className="overflow-hidden rounded-xl border bg-card"><Table><TableHeader><TableRow><TableHead>Event</TableHead><TableHead>Channel</TableHead><TableHead>Destination</TableHead><TableHead>Status</TableHead><TableHead>Attempts</TableHead><TableHead>Next attempt</TableHead><TableHead>Error</TableHead><TableHead /></TableRow></TableHeader><TableBody>{notices.map((notice) => <TableRow key={notice.id}><TableCell className="font-mono text-xs font-semibold">{notice.event_type}</TableCell><TableCell>{notice.channel}</TableCell><TableCell>{notice.destination}</TableCell><TableCell><StatusBadge label={notice.status} tone={notice.status === "delivered" ? "green" : notice.status === "dead" ? "red" : "amber"} /></TableCell><TableCell>{notice.attempt_count}</TableCell><TableCell>{formatDateTime(notice.next_attempt_at)}</TableCell><TableCell className="max-w-64 truncate text-xs text-destructive">{notice.last_error || "—"}</TableCell><TableCell>{(notice.status === "failed" || notice.status === "dead") && <NoticeRetryButton id={notice.id} />}</TableCell></TableRow>)}{notices.length === 0 && <TableRow><TableCell colSpan={8} className="h-24 text-center text-muted-foreground">No customer notices yet.</TableCell></TableRow>}</TableBody></Table></div></div></>
}
