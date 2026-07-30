import type { DashboardTrendPoint } from "@/lib/domain/dashboard"

import { formatCompactBDT, formatCount } from "../dashboard-format"

const WIDTH = 600
const HEIGHT = 220
const PADDING_X = 24
const PADDING_Y = 22

function pathFor(values: number[], min: number, max: number) {
  const span = Math.max(1, max - min)
  const drawableWidth = WIDTH - PADDING_X * 2
  const drawableHeight = HEIGHT - PADDING_Y * 2
  return values
    .map((value, index) => {
      const x =
        values.length === 1
          ? WIDTH / 2
          : PADDING_X + (index / (values.length - 1)) * drawableWidth
      const y = PADDING_Y + ((max - value) / span) * drawableHeight
      return `${index === 0 ? "M" : "L"}${x.toFixed(2)},${y.toFixed(2)}`
    })
    .join(" ")
}

function compactDate(value: string, hourly: boolean) {
  return new Intl.DateTimeFormat("en-BD", {
    timeZone: "Asia/Dhaka",
    ...(hourly
      ? { hour: "numeric", minute: "2-digit" }
      : { month: "short", day: "numeric" }),
  }).format(new Date(value))
}

export function TrendChart({
  points,
  hourly,
  financial,
}: {
  points: DashboardTrendPoint[]
  hourly: boolean
  financial: boolean
}) {
  const orderValues = points.map((point) => point.confirmed_order_value ?? 0)
  const receiptValues = points.map((point) => point.net_settled_receipts ?? 0)
  const countValues = points.map((point) => point.confirmed_orders)
  const values = financial
    ? [...orderValues, ...receiptValues, 0]
    : [...countValues, 0]
  const min = Math.min(...values)
  const max = Math.max(...values)
  const empty = points.length === 0 || max === 0

  return (
    <div className="rounded-xl bg-card ring-1 ring-foreground/10">
      <div className="flex flex-wrap items-start justify-between gap-3 border-b px-4 py-3.5 sm:px-5">
        <div>
          <h3 className="text-sm font-semibold">Commerce trajectory</h3>
          <p className="mt-0.5 text-xs text-muted-foreground">
            {financial
              ? "Accepted order value and cash settled to TrendMerch."
              : "Confirmed order volume across the selected range."}
          </p>
        </div>
        <div className="flex flex-wrap gap-x-4 gap-y-1 text-xs text-muted-foreground">
          {financial ? (
            <>
              <span className="inline-flex items-center gap-1.5">
                <span className="size-2 rounded-full bg-brand-accent" aria-hidden />
                Confirmed value
              </span>
              <span className="inline-flex items-center gap-1.5">
                <span className="size-2 rounded-full bg-foreground/55" aria-hidden />
                Net receipts
              </span>
            </>
          ) : (
            <span className="inline-flex items-center gap-1.5">
              <span className="size-2 rounded-full bg-brand-accent" aria-hidden />
              Confirmed orders
            </span>
          )}
        </div>
      </div>

      {empty ? (
        <div className="flex min-h-56 items-center justify-center px-5 text-center">
          <div>
            <p className="text-sm font-semibold">No confirmed activity</p>
            <p className="mt-1 text-xs text-muted-foreground">
              Try a longer reporting range when commerce begins.
            </p>
          </div>
        </div>
      ) : (
        <div className="px-3 pb-3 pt-4 sm:px-5">
          <svg
            viewBox={`0 0 ${WIDTH} ${HEIGHT}`}
            className="h-auto w-full overflow-visible"
            role="img"
            aria-labelledby="dashboard-trend-title dashboard-trend-description"
          >
            <title id="dashboard-trend-title">Dashboard commerce trend</title>
            <desc id="dashboard-trend-description">
              {financial
                ? "Confirmed Order Value and Net Settled Receipts over time."
                : "Confirmed order count over time."}
            </desc>
            {[0, 1, 2, 3].map((line) => {
              const y = PADDING_Y + (line / 3) * (HEIGHT - PADDING_Y * 2)
              return (
                <line
                  key={line}
                  x1={PADDING_X}
                  x2={WIDTH - PADDING_X}
                  y1={y}
                  y2={y}
                  stroke="currentColor"
                  className="text-border"
                  strokeWidth="1"
                  vectorEffect="non-scaling-stroke"
                />
              )
            })}
            {financial ? (
              <>
                <path
                  d={pathFor(orderValues, min, max)}
                  fill="none"
                  stroke="var(--brand-accent)"
                  strokeWidth="2.5"
                  strokeLinecap="round"
                  strokeLinejoin="round"
                  vectorEffect="non-scaling-stroke"
                />
                <path
                  d={pathFor(receiptValues, min, max)}
                  fill="none"
                  stroke="currentColor"
                  className="text-foreground/55"
                  strokeWidth="2"
                  strokeDasharray="5 5"
                  strokeLinecap="round"
                  strokeLinejoin="round"
                  vectorEffect="non-scaling-stroke"
                />
              </>
            ) : (
              <path
                d={pathFor(countValues, min, max)}
                fill="none"
                stroke="var(--brand-accent)"
                strokeWidth="2.5"
                strokeLinecap="round"
                strokeLinejoin="round"
                vectorEffect="non-scaling-stroke"
              />
            )}
          </svg>
          <div className="mt-1 flex justify-between text-xs font-medium text-muted-foreground">
            <span>{compactDate(points[0].bucket, hourly)}</span>
            <span>{compactDate(points.at(-1)?.bucket ?? points[0].bucket, hourly)}</span>
          </div>

          <table className="sr-only">
            <caption>Commerce trend data</caption>
            <thead>
              <tr>
                <th>Period</th>
                <th>Confirmed orders</th>
                {financial ? <th>Confirmed Order Value</th> : null}
                {financial ? <th>Net Settled Receipts</th> : null}
              </tr>
            </thead>
            <tbody>
              {points.map((point) => (
                <tr key={point.bucket}>
                  <td>{compactDate(point.bucket, hourly)}</td>
                  <td>{formatCount(point.confirmed_orders)}</td>
                  {financial ? (
                    <td>{formatCompactBDT(point.confirmed_order_value ?? 0)}</td>
                  ) : null}
                  {financial ? (
                    <td>{formatCompactBDT(point.net_settled_receipts ?? 0)}</td>
                  ) : null}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  )
}
