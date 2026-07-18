import { PageHeader } from "@/components/admin/page-header"
import { SubscriberList } from "@/features/site-operations/subscriber-list"
import { listSubscriptions } from "@/lib/api/site-operations"
import { requireAdminToken } from "@/lib/auth/session"

export default async function Page({ searchParams }: { searchParams: Promise<{ q?: string; status?: string }> }) {
  const filters = await searchParams
  const rows = await listSubscriptions(await requireAdminToken(), filters)
  const query = new URLSearchParams(Object.entries(filters).filter((entry): entry is [string, string] => Boolean(entry[1]))).toString()
  return <><PageHeader title="Email subscriptions" description="Consent-backed subscribers for future drop email campaigns." /><div className="grid gap-5 p-4 sm:p-6"><form className="flex flex-wrap gap-2"><input className="min-h-10 flex-1 rounded-md border bg-background px-3 text-sm" name="q" defaultValue={filters.q} placeholder="Search email" /><select className="min-h-10 rounded-md border bg-background px-3 text-sm" name="status" defaultValue={filters.status}><option value="">All statuses</option><option value="active">Active</option><option value="unsubscribed">Unsubscribed</option></select><button className="rounded-md bg-primary px-4 text-sm font-semibold text-primary-foreground">Filter</button></form><SubscriberList rows={rows} exportQuery={query ? `?${query}` : ""} /></div></>
}
