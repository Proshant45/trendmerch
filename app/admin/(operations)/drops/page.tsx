import { EyeIcon, PlusIcon } from "lucide-react"
import Link from "next/link"

import { PageHeader } from "@/components/admin/page-header"
import { DropStatusBadge } from "@/components/admin/status-badge"
import { FilterRow, type FilterField } from "@/components/admin/filter-row"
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
import {
  DROP_STATUSES,
  dropNextActionLabels,
  dropStatusLabels,
  paymentRuleLabels,
  type DropStatus,
} from "@/lib/domain/drops"
import { formatDateTime } from "@/lib/format/date"
import { formatBDT } from "@/lib/format/money"

type DropsPageProps = {
  searchParams: Promise<Record<string, string | string[] | undefined>>
}

function firstParam(value: string | string[] | undefined) {
  return Array.isArray(value) ? value[0] : value
}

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

  const filterFields: FilterField[] = [
    {
      type: "select",
      name: "status",
      label: "Status",
      placeholder: "All statuses",
      options: DROP_STATUSES.map((status) => ({
        value: status,
        label: dropStatusLabels[status],
      })),
      defaultValue: statusParam,
    },
    {
      type: "text",
      name: "search",
      label: "Search",
      placeholder: "Search code or name...",
      defaultValue: searchParam,
    },
  ]

  return (
    <>
      <PageHeader
        title="Drops"
        description="Configure the campaigns, assortment, payment terms, and delivery promises that power preorders."
        actions={
          <Button size="sm" className="font-semibold gap-1.5" render={<Link href="/admin/drops/new" />}>
            <PlusIcon className="size-4" /> New Drop
          </Button>
        }
      />

      <div className="grid gap-4 p-4 sm:p-6">
        <FilterRow
          action="/admin/drops"
          fields={filterFields}
          resetUrl="/admin/drops"
        />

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
                <TableHead>Next action</TableHead>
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
                    {drop.advance_amount ? ` (${formatBDT(drop.advance_amount)})` : ""}
                  </TableCell>
                  <TableCell className="text-sm">
                    {drop.starts_at ? formatDateTime(drop.starts_at) : "-"}
                  </TableCell>
                  <TableCell className="text-sm">
                    {drop.closes_at ? formatDateTime(drop.closes_at) : "-"}
                  </TableCell>
                  <TableCell className="max-w-56 text-sm font-medium">
                    {dropNextActionLabels[drop.status]}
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
