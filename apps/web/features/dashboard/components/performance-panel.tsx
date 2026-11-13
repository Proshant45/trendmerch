import Link from "next/link"
import {
  ArrowDownRightIcon,
  ArrowRightIcon,
  ArrowUpRightIcon,
  MinusIcon,
} from "lucide-react"

import type {
  DashboardBreakdown,
  DashboardMetric,
  DashboardPerformance,
  DashboardRankedItem,
  DashboardRange,
} from "@/lib/domain/dashboard"
import { cn } from "@/lib/utils"

import {
  formatCompactBDT,
  formatCount,
  formatDuration,
  formatPercent,
} from "../dashboard-format"
import { TrendChart } from "./trend-chart"

type MetricCell = {
  label: string
  value: string
  metric?: DashboardMetric
  detail: string
  href: string
  adverseWhenHigher?: boolean
}

export function PerformancePanel({
  performance,
  range,
}: {
  performance: DashboardPerformance
  range: DashboardRange
}) {
  const financial = performance.financial
  const metrics: MetricCell[] = financial
    ? [
        {
          label: "Confirmed Order Value",
          value: formatCompactBDT(financial.confirmed_order_value.current),
          metric: financial.confirmed_order_value,
          detail: "Accepted commerce",
          href: "/admin/orders",
        },
        {
          label: "Net Settled Receipts",
          value: formatCompactBDT(financial.net_settled_receipts.current),
          metric: financial.net_settled_receipts,
          detail: "Cash settled, less refunds",
          href: "/admin/payments",
        },
        {
          label: "Confirmed orders",
          value: formatCount(performance.confirmed_orders.current),
          metric: performance.confirmed_orders,
          detail: "Accepted in this range",
          href: "/admin/orders",
        },
        {
          label: "Average confirmed order",
          value: formatCompactBDT(
            financial.average_confirmed_order_value.current
          ),
          metric: financial.average_confirmed_order_value,
          detail: "Per accepted order",
          href: "/admin/orders",
        },
        {
          label: "Completed refunds",
          value: formatCompactBDT(financial.completed_refunds.current),
          metric: financial.completed_refunds,
          detail: "Settled in this range",
          href: "/admin/refunds",
          adverseWhenHigher: true,
        },
        {
          label: "Refund obligations",
          value: formatCompactBDT(financial.outstanding_refund_amount),
          detail: "Live outstanding amount",
          href: "/admin/refunds",
          adverseWhenHigher: true,
        },
      ]
    : [
        {
          label: "Confirmed orders",
          value: formatCount(performance.confirmed_orders.current),
          metric: performance.confirmed_orders,
          detail: "Accepted in this range",
          href: "/admin/orders",
        },
        {
          label: "New customers",
          value: formatCount(performance.customers.new_customers),
          detail: "First confirmed purchase",
          href: "/admin/customers",
        },
        {
          label: "Repeat customers",
          value: formatCount(performance.customers.repeat_customers),
          detail: "Purchased before",
          href: "/admin/customers",
        },
        {
          label: "Dispatch time",
          value: formatDuration(
            performance.fulfilment.average_confirmation_to_dispatch_seconds
          ),
          detail: "Average confirmation to dispatch",
          href: "/admin/deliveries",
          adverseWhenHigher: true,
        },
      ]

  return (
    <section aria-labelledby="performance-heading">
      <div className="mb-3">
        <h2 id="performance-heading" className="text-base font-semibold">
          Business performance
        </h2>
        <p className="mt-1 text-sm text-muted-foreground">
          Transactional facts compared with the equivalent preceding period.
        </p>
      </div>

      <dl className="grid overflow-hidden rounded-xl bg-card ring-1 ring-foreground/10 sm:grid-cols-2 xl:grid-cols-3">
        {metrics.map((item, index) => (
          <MetricLink
            key={item.label}
            item={item}
            className={cn(
              index > 0 && "border-t sm:border-t-0",
              index >= 2 && "sm:border-t",
              index >= 3 && "xl:border-t",
              index % 2 === 1 && "sm:border-l",
              index % 3 !== 0 && "xl:border-l",
              index % 3 === 0 && "xl:border-l-0"
            )}
          />
        ))}
      </dl>

      <div className="mt-4">
        <TrendChart
          points={performance.trend}
          hourly={range.bucket === "hour"}
          financial={Boolean(financial)}
        />
      </div>

      <div className="mt-4 grid gap-4 lg:grid-cols-2">
        <BreakdownPanel
          title="Commerce mix"
          description="Confirmed orders by fulfilment route."
          rows={performance.order_types}
          href="/admin/orders"
          financial={Boolean(financial)}
        />
        <RankingPanel
          title="Product momentum"
          description="Products leading confirmed unit demand."
          rows={performance.top_products}
          financial={Boolean(financial)}
        />
      </div>

      <div className="mt-4 grid gap-4 lg:grid-cols-2">
        <RankingPanel
          title="Variant momentum"
          description="Specific purchasable combinations leading unit demand."
          rows={performance.top_variants}
          financial={Boolean(financial)}
        />
        <DimensionPanel performance={performance} />
      </div>

      <div className="mt-4 grid gap-4 lg:grid-cols-2">
        <CustomerPanel performance={performance} />
        <FulfilmentPanel performance={performance} />
      </div>
    </section>
  )
}

function MetricLink({
  item,
  className,
}: {
  item: MetricCell
  className?: string
}) {
  return (
    <Link
      href={item.href}
      className={cn(
        "group min-h-32 px-4 py-4 transition-colors hover:bg-muted/55 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-brand-accent-ink sm:px-5",
        className
      )}
    >
      <dt className="text-xs font-semibold text-muted-foreground">{item.label}</dt>
      <dd className="mt-2 flex items-end justify-between gap-3">
        <span className="text-2xl font-semibold tracking-tight tabular-nums">
          {item.value}
        </span>
        {item.metric ? (
          <MetricDelta
            metric={item.metric}
            adverseWhenHigher={item.adverseWhenHigher}
          />
        ) : null}
      </dd>
      <span className="mt-2 flex items-center justify-between gap-2 text-xs text-muted-foreground">
        {item.detail}
        <ArrowRightIcon
          className="size-3.5 transition-transform group-hover:translate-x-0.5"
          aria-hidden
        />
      </span>
    </Link>
  )
}

function MetricDelta({
  metric,
  adverseWhenHigher = false,
}: {
  metric: DashboardMetric
  adverseWhenHigher?: boolean
}) {
  const change = metric.change_percent
  if (change === undefined || change === 0) {
    return (
      <span className="inline-flex items-center gap-1 text-xs font-medium text-muted-foreground">
        <MinusIcon className="size-3" aria-hidden />
        {change === 0 ? "0%" : "New"}
      </span>
    )
  }
  const rising = change > 0
  const favorable = adverseWhenHigher ? !rising : rising
  const Icon = rising ? ArrowUpRightIcon : ArrowDownRightIcon
  return (
    <span
      className={cn(
        "inline-flex items-center gap-0.5 text-xs font-semibold tabular-nums",
        favorable ? "text-success" : "text-destructive"
      )}
      aria-label={`${Math.abs(change).toFixed(1)} percent ${
        rising ? "increase" : "decrease"
      } from the preceding period`}
    >
      <Icon className="size-3.5" aria-hidden />
      {Math.abs(change).toFixed(1)}%
    </span>
  )
}

function BreakdownPanel({
  title,
  description,
  rows,
  href,
  financial,
}: {
  title: string
  description: string
  rows: DashboardBreakdown[]
  href: string
  financial: boolean
}) {
  const max = Math.max(...rows.map((row) => row.count), 1)
  return (
    <section className="rounded-xl bg-card px-4 py-4 ring-1 ring-foreground/10 sm:px-5">
      <div className="flex items-start justify-between gap-3">
        <div>
          <h3 className="text-sm font-semibold">{title}</h3>
          <p className="mt-0.5 text-xs text-muted-foreground">{description}</p>
        </div>
        <Link
          href={href}
          className="text-xs font-semibold text-brand-accent-ink hover:underline"
        >
          View orders
        </Link>
      </div>
      {rows.length === 0 ? (
        <p className="py-8 text-center text-xs text-muted-foreground">
          No confirmed orders in this range.
        </p>
      ) : (
        <ul className="mt-4 space-y-3">
          {rows.slice(0, 5).map((row) => (
            <li key={row.key}>
              <div className="flex items-baseline justify-between gap-3 text-xs">
                <span className="truncate font-medium">{row.label}</span>
                <span className="shrink-0 font-mono text-muted-foreground">
                  {formatCount(row.count)}
                  {financial && row.value !== undefined
                    ? ` · ${formatCompactBDT(row.value)}`
                    : ""}
                </span>
              </div>
              <div className="mt-1.5 h-1.5 overflow-hidden rounded-full bg-muted">
                <div
                  className="h-full rounded-full bg-foreground/55"
                  style={{ width: `${Math.max(4, (row.count / max) * 100)}%` }}
                />
              </div>
            </li>
          ))}
        </ul>
      )}
    </section>
  )
}

function RankingPanel({
  title,
  description,
  rows,
  financial,
}: {
  title: string
  description: string
  rows: DashboardRankedItem[]
  financial: boolean
}) {
  return (
    <section className="rounded-xl bg-card px-4 py-4 ring-1 ring-foreground/10 sm:px-5">
      <div className="flex items-start justify-between gap-3">
        <div>
          <h3 className="text-sm font-semibold">{title}</h3>
          <p className="mt-0.5 text-xs text-muted-foreground">{description}</p>
        </div>
        <Link
          href="/admin/products"
          className="text-xs font-semibold text-brand-accent-ink hover:underline"
        >
          Catalog
        </Link>
      </div>
      {rows.length === 0 ? (
        <p className="py-8 text-center text-xs text-muted-foreground">
          Product rankings will appear after confirmations.
        </p>
      ) : (
        <ol className="mt-3 divide-y">
          {rows.slice(0, 5).map((row, index) => (
            <li key={row.id} className="flex items-center gap-3 py-2.5">
              <span className="w-4 font-mono text-xs text-muted-foreground">
                {index + 1}
              </span>
              <span className="min-w-0 flex-1 truncate text-sm font-medium">
                {row.label}
              </span>
              <span className="text-right text-xs text-muted-foreground">
                <strong className="font-mono text-foreground">
                  {formatCount(row.units)}
                </strong>{" "}
                units
                {financial && row.value !== undefined ? (
                  <span className="block">{formatCompactBDT(row.value)}</span>
                ) : null}
              </span>
            </li>
          ))}
        </ol>
      )}
    </section>
  )
}

function DimensionPanel({
  performance,
}: {
  performance: DashboardPerformance
}) {
  const dimensions = [
    {
      label: "Order attribution",
      rows: performance.order_sources,
      href: "/admin/orders",
    },
    {
      label: "Delivery zones",
      rows: performance.delivery_zones,
      href: "/admin/deliveries",
    },
    ...(performance.payment_methods
      ? [
          {
            label: "Settled payment mix",
            rows: performance.payment_methods,
            href: "/admin/payments",
          },
        ]
      : []),
  ]

  return (
    <section className="rounded-xl bg-card px-4 py-4 ring-1 ring-foreground/10 sm:px-5">
      <div>
        <h3 className="text-sm font-semibold">Business composition</h3>
        <p className="mt-0.5 text-xs text-muted-foreground">
          Where confirmed demand and settlement are coming from.
        </p>
      </div>
      <div className="mt-4 divide-y">
        {dimensions.map((dimension) => (
          <div
            key={dimension.label}
            className="grid gap-2 py-3 first:pt-0 last:pb-0 sm:grid-cols-[9rem_1fr_auto] sm:items-start"
          >
            <p className="text-xs font-semibold">{dimension.label}</p>
            <p className="text-xs leading-relaxed text-muted-foreground">
              {dimension.rows.length > 0
                ? dimension.rows
                    .slice(0, 3)
                    .map((row) => `${row.label} ${formatCount(row.count)}`)
                    .join(" · ")
                : "No activity in this range"}
            </p>
            <Link
              href={dimension.href}
              className="text-xs font-semibold text-brand-accent-ink hover:underline"
            >
              View
            </Link>
          </div>
        ))}
      </div>
    </section>
  )
}

function CustomerPanel({
  performance,
}: {
  performance: DashboardPerformance
}) {
  const customers = performance.customers
  return (
    <section className="rounded-xl bg-card px-4 py-4 ring-1 ring-foreground/10 sm:px-5">
      <div className="flex items-start justify-between gap-3">
        <div>
          <h3 className="text-sm font-semibold">Customer health</h3>
          <p className="mt-0.5 text-xs text-muted-foreground">
            Purchasing customers in this range.
          </p>
        </div>
        <Link
          href="/admin/customers"
          className="text-xs font-semibold text-brand-accent-ink hover:underline"
        >
          Customers
        </Link>
      </div>
      <dl className="mt-4 grid grid-cols-3 divide-x">
        <MiniMetric label="New" value={formatCount(customers.new_customers)} />
        <MiniMetric label="Repeat" value={formatCount(customers.repeat_customers)} />
        <MiniMetric
          label="Unlinked"
          value={formatCount(customers.unlinked_order_count)}
        />
      </dl>
    </section>
  )
}

function FulfilmentPanel({
  performance,
}: {
  performance: DashboardPerformance
}) {
  const fulfilment = performance.fulfilment
  return (
    <section className="rounded-xl bg-card px-4 py-4 ring-1 ring-foreground/10 sm:px-5">
      <div className="flex items-start justify-between gap-3">
        <div>
          <h3 className="text-sm font-semibold">Fulfilment health</h3>
          <p className="mt-0.5 text-xs text-muted-foreground">
            Resolved operational outcomes.
          </p>
        </div>
        <Link
          href="/admin/deliveries"
          className="text-xs font-semibold text-brand-accent-ink hover:underline"
        >
          Deliveries
        </Link>
      </div>
      <dl className="mt-4 grid grid-cols-3 divide-x">
        <MiniMetric
          label="Dispatch"
          value={formatDuration(
            fulfilment.average_confirmation_to_dispatch_seconds
          )}
        />
        <MiniMetric
          label="Delivery failure"
          value={formatPercent(
            fulfilment.failed_delivery_attempts,
            fulfilment.resolved_delivery_attempts
          )}
        />
        <MiniMetric
          label="Return rate"
          value={formatPercent(
            fulfilment.returned_units,
            fulfilment.eligible_dispatched_units
          )}
        />
      </dl>
    </section>
  )
}

function MiniMetric({ label, value }: { label: string; value: string }) {
  return (
    <div className="px-3 first:pl-0 last:pr-0">
      <dt className="text-xs font-medium text-muted-foreground">{label}</dt>
      <dd className="mt-1 font-mono text-base font-semibold tabular-nums">
        {value}
      </dd>
    </div>
  )
}
