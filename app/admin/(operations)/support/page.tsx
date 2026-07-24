import Link from "next/link"
import { ArrowRightIcon, LifeBuoyIcon, MessageSquareIcon } from "lucide-react"

import { FilterRow, type FilterField } from "@/components/admin/filter-row"
import { PageHeader } from "@/components/admin/page-header"
import { StatusBadge } from "@/components/admin/status-badge"
import { listSupportRequests, type SupportRequest } from "@/lib/api/site-operations"
import { requireAdminToken } from "@/lib/auth/session"
import { formatDateTime } from "@/lib/format/date"

type StatusToneMap = Record<string, "amber" | "blue" | "green" | "gray" | "red">

const statusTones: StatusToneMap = {
  open: "amber",
  in_progress: "blue",
  waiting_for_customer: "blue",
  resolved: "green",
  closed: "gray",
  rejected: "red",
}

const priorityTones: StatusToneMap = {
  urgent: "red",
  high: "amber",
  normal: "gray",
  low: "gray",
}

export default async function SupportRequestsPage({
  searchParams,
}: {
  searchParams: Promise<{ q?: string; status?: string }>
}) {
  const filters = await searchParams
  const token = await requireAdminToken()
  const rows = await listSupportRequests(token, filters)

  const filterFields: FilterField[] = [
    {
      type: "text",
      name: "q",
      placeholder: "Search reference, email, or phone...",
      defaultValue: filters.q ?? "",
    },
    {
      type: "select",
      name: "status",
      placeholder: "All statuses",
      defaultValue: filters.status ?? "",
      options: [
        { value: "open", label: "Open" },
        { value: "in_progress", label: "In progress" },
        { value: "waiting_for_customer", label: "Waiting for customer" },
        { value: "resolved", label: "Resolved" },
        { value: "closed", label: "Closed" },
        { value: "rejected", label: "Rejected" },
      ],
    },
  ]

  return (
    <>
      <PageHeader
        title="Support requests"
        description="Triage, assign, and follow up on customer support inquiries and issues."
      />
      <div className="grid gap-5 p-4 sm:p-6">
        <FilterRow
          action="/admin/support"
          fields={filterFields}
          resetUrl="/admin/support"
          submitLabel="Filter requests"
        />

        <div className="grid gap-3">
          {rows.map((row: SupportRequest) => (
            <Link
              key={row.id}
              href={`/admin/support/${row.id}`}
              className="group flex flex-col gap-3 rounded-xl border border-border/80 bg-card p-4 transition-colors hover:border-foreground/20 hover:bg-muted/30 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink"
            >
              <div className="flex flex-wrap items-center justify-between gap-2 border-b border-border/40 pb-3">
                <div className="flex items-center gap-2">
                  <LifeBuoyIcon aria-hidden className="size-4 text-muted-foreground" />
                  <span className="font-mono text-xs font-bold tracking-tight text-foreground sm:text-sm">
                    {row.reference_number}
                  </span>
                  <span className="text-xs text-muted-foreground">·</span>
                  <span className="text-xs font-medium text-muted-foreground capitalize">
                    {row.category}
                  </span>
                </div>
                <div className="flex items-center gap-2">
                  <StatusBadge
                    label={row.priority}
                    tone={priorityTones[row.priority] ?? "gray"}
                  />
                  <StatusBadge
                    label={row.status.replaceAll("_", " ")}
                    tone={statusTones[row.status] ?? "gray"}
                  />
                </div>
              </div>

              <div className="flex items-start justify-between gap-4">
                <div className="min-w-0 flex-1">
                  <h2 className="text-sm font-semibold text-foreground">
                    {row.name}
                  </h2>
                  <p className="mt-1 line-clamp-2 text-xs leading-relaxed text-muted-foreground">
                    {row.message}
                  </p>
                </div>
                <ArrowRightIcon
                  aria-hidden
                  className="size-4 shrink-0 text-muted-foreground transition-transform group-hover:translate-x-0.5 group-hover:text-foreground"
                />
              </div>

              <div className="flex flex-wrap items-center justify-between gap-2 pt-1 text-[11px] text-muted-foreground">
                <span className="font-mono">{row.email || row.phone_raw}</span>
                <span>Created {formatDateTime(row.created_at)}</span>
              </div>
            </Link>
          ))}

          {rows.length === 0 && (
            <div className="flex flex-col items-center justify-center rounded-xl border border-dashed border-border py-12 text-center">
              <MessageSquareIcon aria-hidden className="size-8 text-muted-foreground/60" />
              <h3 className="mt-3 text-sm font-semibold text-foreground">No support requests found</h3>
              <p className="mt-1 text-xs text-muted-foreground">
                No tickets match your filter criteria or search query.
              </p>
            </div>
          )}
        </div>
      </div>
    </>
  )
}
