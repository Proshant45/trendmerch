import Link from "next/link"
import {
  AlertCircleIcon,
  ArrowRightIcon,
  CheckCircle2Icon,
} from "lucide-react"

import { StatusBadge } from "@/components/admin/status-badge"
import type { DashboardQueueGroup } from "@/lib/domain/dashboard"
import { cn } from "@/lib/utils"

import { formatAge, formatCount } from "../dashboard-format"

const severityClasses = {
  normal: "bg-muted-foreground/55",
  attention: "bg-amber-500",
  urgent: "bg-destructive",
}
export function OperationsPanel({
  groups,
}: {
  groups: DashboardQueueGroup[]
}) {
  const activeCount = groups.reduce(
    (total, group) =>
      total +
      (group.items ?? []).reduce((sum, item) => sum + item.count, 0),
    0
  )
  const unavailableCount = groups.filter(
    (group) => group.status === "unavailable"
  ).length

  return (
    <section aria-labelledby="operations-heading">
      <div className="mb-3 flex items-start justify-between gap-4">
        <div>
          <h2 id="operations-heading" className="text-base font-semibold">
            Live action center
          </h2>
          <p className="mt-1 text-sm text-muted-foreground">
            Team-wide work ordered by risk, deadline, and age.
          </p>
        </div>
        {unavailableCount > 0 ? (
          <StatusBadge label={`${unavailableCount} unavailable`} tone="red" />
        ) : activeCount > 0 ? (
          <StatusBadge label={`${formatCount(activeCount)} active`} tone="amber" />
        ) : (
          <StatusBadge label="Queues clear" tone="green" />
        )}
      </div>

      <div className="overflow-hidden rounded-xl bg-card ring-1 ring-foreground/10">
        {groups.length === 0 ? (
          <div className="flex min-h-40 flex-col items-center justify-center px-5 text-center">
            <CheckCircle2Icon className="size-5 text-success" aria-hidden />
            <p className="mt-2 text-sm font-semibold">No operational queues assigned</p>
            <p className="mt-1 max-w-sm text-xs leading-relaxed text-muted-foreground">
              This dashboard only shows work covered by your current permissions.
            </p>
          </div>
        ) : (
          groups.map((group, index) => (
            <QueueGroupSection
              key={group.key}
              group={group}
              divided={index > 0}
            />
          ))
        )}
      </div>
    </section>
  )
}

function QueueGroupSection({
  group,
  divided,
}: {
  group: DashboardQueueGroup
  divided: boolean
}) {
  const activeItems = (group.items ?? []).filter((item) => item.count > 0)

  return (
    <section className={cn("px-4 py-4 sm:px-5", divided && "border-t")}>
      <div className="flex items-center justify-between gap-3">
        <h3 className="text-sm font-semibold">{group.label}</h3>
        {group.status === "available" && activeItems.length === 0 ? (
          <span className="inline-flex items-center gap-1.5 text-xs font-medium text-success">
            <CheckCircle2Icon className="size-3.5" aria-hidden />
            Clear
          </span>
        ) : null}
      </div>

      {group.status === "unavailable" ? (
        <div
          className="mt-3 flex gap-3 rounded-lg bg-destructive/7 px-3 py-2.5 text-destructive ring-1 ring-destructive/20"
          role="status"
        >
          <AlertCircleIcon className="mt-0.5 size-4 shrink-0" aria-hidden />
          <div>
            <p className="text-xs font-semibold">Queue temporarily unavailable</p>
            <p className="mt-0.5 text-xs text-destructive/80">
              The last verified dashboard data remains intact. Refresh to retry.
            </p>
          </div>
        </div>
      ) : activeItems.length > 0 ? (
        <ul className="mt-2 -mx-2">
          {activeItems.map((item) => (
            <li key={item.key}>
              <Link
                href={item.href}
                className="group flex items-center gap-3 rounded-lg px-2 py-2.5 transition-colors hover:bg-muted/70 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink"
              >
                <span
                  className={cn(
                    "size-2 shrink-0 rounded-full",
                    severityClasses[item.severity]
                  )}
                  aria-hidden
                />
                <span className="min-w-0 flex-1">
                  <span className="block truncate text-sm font-medium">
                    {item.label}
                  </span>
                  {item.oldest_at ? (
                    <span className="mt-0.5 block text-xs text-muted-foreground">
                      Oldest waiting {formatAge(item.oldest_at)}
                    </span>
                  ) : null}
                </span>
                <span className="font-mono text-sm font-semibold tabular-nums">
                  {formatCount(item.count)}
                </span>
                <ArrowRightIcon
                  className="size-4 text-muted-foreground transition-transform group-hover:translate-x-0.5 group-hover:text-foreground"
                  aria-hidden
                />
              </Link>
            </li>
          ))}
        </ul>
      ) : (
        <p className="mt-2 text-xs text-muted-foreground">
          No records currently need action.
        </p>
      )}
    </section>
  )
}
