"use client"

import { useCallback, useEffect, useState, useTransition } from "react"
import { useRouter } from "next/navigation"
import { RefreshCwIcon } from "lucide-react"

import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import type {
  DashboardQuery,
  DashboardRangeKey,
} from "@/lib/domain/dashboard"
import { cn } from "@/lib/utils"

import { formatAge, formatDashboardDateTime } from "../dashboard-format"

const presets: Array<{ key: Exclude<DashboardRangeKey, "custom">; label: string }> = [
  { key: "24h", label: "24H" },
  { key: "7d", label: "7 days" },
  { key: "30d", label: "30 days" },
]

function dashboardURL(query: DashboardQuery) {
  const params = new URLSearchParams()
  params.set("range", query.range)
  if (query.range === "custom" && query.start && query.end) {
    params.set("start", query.start)
    params.set("end", query.end)
  }
  return `/admin?${params.toString()}`
}

export function DashboardToolbar({
  query,
  snapshotAt,
}: {
  query: DashboardQuery
  snapshotAt: string
}) {
  const router = useRouter()
  const [isPending, startTransition] = useTransition()
  const [start, setStart] = useState(query.start ?? "")
  const [end, setEnd] = useState(query.end ?? "")
  const [customOpen, setCustomOpen] = useState(query.range === "custom")
  const [clock, setClock] = useState(() => Date.now())

  const refresh = useCallback(() => {
    startTransition(() => router.refresh())
  }, [router])

  useEffect(() => {
    const clockID = window.setInterval(() => setClock(Date.now()), 30000)
    const refreshID = window.setInterval(() => {
      if (document.visibilityState === "visible" && navigator.onLine) {
        refresh()
      }
    }, 60000)
    return () => {
      window.clearInterval(clockID)
      window.clearInterval(refreshID)
    }
  }, [refresh])

  function selectRange(range: Exclude<DashboardRangeKey, "custom">) {
    setCustomOpen(false)
    startTransition(() => router.push(dashboardURL({ range }), { scroll: false }))
  }

  function applyCustomRange() {
    if (!start || !end) return
    startTransition(() =>
      router.push(dashboardURL({ range: "custom", start, end }), {
        scroll: false,
      })
    )
  }

  return (
    <div className="flex flex-col gap-3 border-b border-border/70 bg-card px-4 py-3 sm:px-6 lg:flex-row lg:items-center lg:justify-between">
      <div
        className="inline-flex w-fit rounded-lg bg-muted p-0.5"
        aria-label="Dashboard reporting range"
      >
        {presets.map((preset) => (
          <button
            key={preset.key}
            type="button"
            onClick={() => selectRange(preset.key)}
            aria-pressed={query.range === preset.key}
            disabled={isPending}
            className={cn(
              "h-7 rounded-md px-2.5 text-xs font-semibold text-muted-foreground transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink disabled:opacity-60",
              query.range === preset.key &&
                "bg-background text-foreground ring-1 ring-foreground/10"
            )}
          >
            {preset.label}
          </button>
        ))}
        <button
          type="button"
          onClick={() => setCustomOpen(true)}
          aria-pressed={query.range === "custom"}
          className={cn(
            "h-7 rounded-md px-2.5 text-xs font-semibold text-muted-foreground transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink",
            query.range === "custom" &&
              "bg-background text-foreground ring-1 ring-foreground/10"
          )}
        >
          Custom
        </button>
      </div>

      <div className="flex flex-wrap items-end gap-2">
        {customOpen ? (
          <>
            <label className="grid gap-1 text-xs font-semibold text-muted-foreground">
              Start
              <Input
                type="date"
                value={start}
                max={end || undefined}
                onChange={(event) => setStart(event.target.value)}
                className="w-36"
              />
            </label>
            <label className="grid gap-1 text-xs font-semibold text-muted-foreground">
              End
              <Input
                type="date"
                value={end}
                min={start || undefined}
                onChange={(event) => setEnd(event.target.value)}
                className="w-36"
              />
            </label>
            <Button
              variant="outline"
              size="sm"
              onClick={applyCustomRange}
              disabled={!start || !end || isPending}
            >
              Apply
            </Button>
          </>
        ) : null}
        <p
          className="self-center text-xs text-muted-foreground"
          title={`Snapshot ${formatDashboardDateTime(snapshotAt)}`}
          aria-live="polite"
        >
          Updated {formatAge(snapshotAt, clock)} ago
        </p>
        <Button
          variant="outline"
          size="icon-sm"
          onClick={refresh}
          disabled={isPending}
          aria-label="Refresh dashboard"
          title="Refresh dashboard"
        >
          <RefreshCwIcon className={cn(isPending && "animate-spin")} aria-hidden />
        </Button>
      </div>
    </div>
  )
}
