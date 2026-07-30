export const DASHBOARD_RANGES = ["24h", "7d", "30d", "custom"] as const

export type DashboardRangeKey = (typeof DASHBOARD_RANGES)[number]

export type DashboardRange = {
  key: DashboardRangeKey
  current_start: string
  current_end: string
  comparison_start: string
  comparison_end: string
  bucket: "hour" | "day"
}
export type DashboardMetric = {
  current: number
  previous: number
  change_percent?: number
}

export type DashboardFinancialMetrics = {
  confirmed_order_value: DashboardMetric
  net_settled_receipts: DashboardMetric
  average_confirmed_order_value: DashboardMetric
  completed_refunds: DashboardMetric
  outstanding_refund_amount: number
}

export type DashboardTrendPoint = {
  bucket: string
  confirmed_orders: number
  confirmed_order_value?: number
  net_settled_receipts?: number
}

export type DashboardBreakdown = {
  key: string
  label: string
  count: number
  value?: number
}

export type DashboardRankedItem = {
  id: string
  label: string
  units: number
  value?: number
}

export type DashboardPerformance = {
  confirmed_orders: DashboardMetric
  financial?: DashboardFinancialMetrics
  trend: DashboardTrendPoint[]
  order_types: DashboardBreakdown[]
  delivery_zones: DashboardBreakdown[]
  order_sources: DashboardBreakdown[]
  payment_methods?: DashboardBreakdown[]
  top_products: DashboardRankedItem[]
  top_variants: DashboardRankedItem[]
  customers: {
    new_customers: number
    repeat_customers: number
    unlinked_order_count: number
  }
  fulfilment: {
    average_confirmation_to_dispatch_seconds: number
    resolved_delivery_attempts: number
    failed_delivery_attempts: number
    returned_units: number
    eligible_dispatched_units: number
  }
}

export type DashboardQueueItem = {
  key: string
  label: string
  count: number
  oldest_at?: string
  severity: "normal" | "attention" | "urgent"
  href: string
  permission: string
}

export type DashboardQueueGroup = {
  key: string
  label: string
  status: "available" | "unavailable"
  reason_code?: string
  items?: DashboardQueueItem[]
}

export type AdminDashboard = {
  snapshot_at: string
  timezone: "Asia/Dhaka"
  range: DashboardRange
  performance: DashboardPerformance
  queues: DashboardQueueGroup[]
}

export type DashboardQuery = {
  range: DashboardRangeKey
  start?: string
  end?: string
}

export function normalizeDashboardQuery(
  query: Record<string, string | string[] | undefined>
): DashboardQuery {
  const rawRange = typeof query.range === "string" ? query.range : "30d"
  const range = DASHBOARD_RANGES.includes(rawRange as DashboardRangeKey)
    ? (rawRange as DashboardRangeKey)
    : "30d"
  if (range !== "custom") {
    return { range }
  }
  const start = typeof query.start === "string" ? query.start : undefined
  const end = typeof query.end === "string" ? query.end : undefined
  if (!start || !end) {
    return { range: "30d" }
  }
  return { range, start, end }
}
