import Link from "next/link"
import { PageHeader } from "@/components/admin/page-header"
import { listSupportRequests } from "@/lib/api/site-operations"
import { requireAdminToken } from "@/lib/auth/session"

export default async function Page({ searchParams }: { searchParams: Promise<{ q?: string; status?: string }> }) {
  const filters = await searchParams
  const rows = await listSupportRequests(await requireAdminToken(), filters)
  return <><PageHeader title="Support requests" description="Triage, assign, and follow up on customer support work." /><div className="grid gap-5 p-4 sm:p-6"><form className="flex flex-wrap gap-2"><input className="min-h-10 flex-1 rounded-md border bg-background px-3 text-sm" name="q" defaultValue={filters.q} placeholder="Search reference, email, or phone" /><select className="min-h-10 rounded-md border bg-background px-3 text-sm" name="status" defaultValue={filters.status}><option value="">All statuses</option>{["open", "in_progress", "waiting_for_customer", "resolved", "closed", "rejected"].map((value) => <option key={value}>{value.replaceAll("_", " ")}</option>)}</select><button className="rounded-md bg-primary px-4 text-sm font-semibold text-primary-foreground">Filter</button></form><div className="grid gap-3">{rows.map((row) => <Link href={`/admin/support/${row.id}`} key={row.id} className="grid gap-1 rounded-xl border p-4 hover:bg-muted/40"><div className="flex justify-between gap-4"><span className="font-mono text-sm font-semibold">{row.reference_number}</span><span className="text-xs capitalize">{row.priority} · {row.status.replaceAll("_", " ")}</span></div><p className="font-medium">{row.category}: {row.name}</p><p className="line-clamp-2 text-sm text-muted-foreground">{row.message}</p></Link>)}</div></div></>
}
