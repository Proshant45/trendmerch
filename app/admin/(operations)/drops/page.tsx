import { EyeIcon, PlusIcon, RotateCcwIcon } from "lucide-react"
import Link from "next/link"

import { PageHeader } from "@/components/admin/page-header"
import { DropStatusBadge } from "@/components/admin/status-badge"
import { Button } from "@/components/ui/button"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { listDrops } from "@/lib/api/drops"
import { requireAdminToken } from "@/lib/auth/session"
import { DROP_STATUSES, dropStatusLabels, paymentRuleLabels, type DropStatus } from "@/lib/domain/drops"
import { formatDateTime } from "@/lib/format/date"

type DropsPageProps = {
  searchParams: Promise<Record<string, string | string[] | undefined>>
}

function firstParam(value: string | string[] | undefined) {
  return Array.isArray(value) ? value[0] : value
}

const selectClassName =
  "h-8 rounded-lg border border-input bg-background px-2.5 py-1 text-sm outline-none transition-colors focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50"

export default async function AdminDropsPage({
  searchParams,
}: DropsPageProps) {
  const params = await searchParams
  const statusParam = firstParam(params.status)
  const searchParam = firstParam(params.search)

  const token = await requireAdminToken()

  const drops = await listDrops(token, {
    status:
      statusParam && DROP_STATUSES.includes(statusParam as DropStatus)
        ? (statusParam as DropStatus)
        : undefined,
    search: searchParam || undefined,
  }).catch(() => [])

  return (
    <>
      <PageHeader
        title="Drops"
        description="Manage the TrendMerch preorder drops, status transitions, and drop campaign products."
        actions={
          <Button render={<Link href="/admin/drops/new" />}>
            <PlusIcon aria-hidden />
            New drop
          </Button>
        }
      />

      <div className="grid gap-4 p-4 sm:p-6">
        <form className="flex flex-wrap items-end gap-3" action="/admin/drops">
          <label className="grid gap-1 text-sm">
            <span className="font-medium">Status</span>
            <select
              name="status"
              defaultValue={statusParam ?? ""}
              className={selectClassName}
            >
              <option value="">All statuses</option>
              {DROP_STATUSES.map((option) => (
                <option key={option} value={option}>
                  {dropStatusLabels[option]}
                </option>
              ))}
            </select>
          </label>

          <label className="grid gap-1 text-sm">
            <span className="font-medium">Search</span>
            <input
              type="text"
              name="search"
              defaultValue={searchParam ?? ""}
              placeholder="Search code or name..."
              className="h-8 rounded-lg border border-input bg-background px-2.5 py-1 text-sm outline-none transition-colors focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50"
            />
          </label>

          <Button type="submit" variant="outline">
            Apply filters
          </Button>
          <Button variant="ghost" render={<Link href="/admin/drops" />}>
            <RotateCcwIcon aria-hidden />
            Reset
          </Button>
        </form>

        <div className="overflow-hidden rounded-xl border border-border/60 shadow-sm bg-card">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Code</TableHead>
                <TableHead>Drop Name</TableHead>
                <TableHead>Status</TableHead>
                <TableHead>Payment Rule</TableHead>
                <TableHead>Starts At</TableHead>
                <TableHead>Closes At</TableHead>
                <TableHead>Created At</TableHead>
                <TableHead className="text-right">Actions</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {drops.map((drop) => (
                <TableRow key={drop.id}>
                  <TableCell className="font-mono text-xs font-semibold">
                    {drop.code}
                  </TableCell>
                  <TableCell className="font-medium">{drop.name}</TableCell>
                  <TableCell>
                    <DropStatusBadge status={drop.status} />
                  </TableCell>
                  <TableCell className="text-sm">
                    {paymentRuleLabels[drop.payment_rule]}
                    {drop.advance_amount && ` (৳${drop.advance_amount})`}
                  </TableCell>
                  <TableCell className="text-sm">
                    {drop.starts_at ? formatDateTime(drop.starts_at) : "-"}
                  </TableCell>
                  <TableCell className="text-sm">
                    {drop.closes_at ? formatDateTime(drop.closes_at) : "-"}
                  </TableCell>
                  <TableCell className="text-sm">
                    {formatDateTime(drop.created_at)}
                  </TableCell>
                  <TableCell>
                    <div className="flex justify-end gap-2">
                      <Button
                        variant="outline"
                        size="sm"
                        render={<Link href={`/admin/drops/${drop.id}`} />}
                      >
                        <EyeIcon aria-hidden className="mr-1 size-3" />
                        View / Manage
                      </Button>
                    </div>
                  </TableCell>
                </TableRow>
              ))}

              {drops.length === 0 && (
                <TableRow>
                  <TableCell
                    colSpan={8}
                    className="h-24 text-center text-muted-foreground"
                  >
                    No drops found.
                  </TableCell>
                </TableRow>
              )}
            </TableBody>
          </Table>
        </div>
      </div>
    </>
  )
}
