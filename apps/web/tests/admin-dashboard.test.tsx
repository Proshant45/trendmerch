import { render, screen } from "@testing-library/react"
import { describe, expect, it } from "vitest"

import { OperationsPanel } from "@/features/dashboard/components/operations-panel"
import {
  formatAge,
  formatCompactBDT,
  formatDuration,
  formatPercent,
} from "@/features/dashboard/dashboard-format"
import { normalizeDashboardQuery } from "@/lib/domain/dashboard"

describe("admin dashboard query contract", () => {
  it("defaults unknown and incomplete ranges to 30 days", () => {
    expect(normalizeDashboardQuery({})).toEqual({ range: "30d" })
    expect(normalizeDashboardQuery({ range: "lifetime" })).toEqual({
      range: "30d",
    })
    expect(normalizeDashboardQuery({ range: "custom", start: "2026-07-01" })).toEqual({
      range: "30d",
    })
  })

  it("preserves a complete custom range", () => {
    expect(
      normalizeDashboardQuery({
        range: "custom",
        start: "2026-07-01",
        end: "2026-07-30",
      })
    ).toEqual({
      range: "custom",
      start: "2026-07-01",
      end: "2026-07-30",
    })
  })
})

describe("admin dashboard formatting", () => {
  it("formats poisha, durations, rates, and age without implying missing values", () => {
    expect(formatCompactBDT(125000)).toContain("1.3")
    expect(formatDuration(5400)).toBe("1.5h")
    expect(formatDuration(0)).toBe("—")
    expect(formatPercent(1, 4)).toBe("25.0%")
    expect(formatPercent(0, 0)).toBe("—")
    expect(formatAge("2026-07-30T08:00:00Z", Date.parse("2026-07-30T10:00:00Z"))).toBe(
      "2h"
    )
  })
})

describe("Operational Queues", () => {
  it("distinguishes active, clear, and unavailable groups", () => {
    render(
      <OperationsPanel
        groups={[
          {
            key: "orders",
            label: "Orders and payments",
            status: "available",
            items: [
              {
                key: "pending",
                label: "Pending confirmations",
                count: 3,
                severity: "attention",
                href: "/admin/orders",
                permission: "orders.manage",
              },
              {
                key: "refunds",
                label: "Refund obligations",
                count: 0,
                severity: "urgent",
                href: "/admin/refunds",
                permission: "refunds.manage",
              },
            ],
          },
          {
            key: "inventory",
            label: "Inventory and catalog",
            status: "available",
            items: [],
          },
          {
            key: "delivery",
            label: "Fulfilment and delivery",
            status: "unavailable",
            reason_code: "query_failed",
          },
        ]}
      />
    )

    expect(screen.getByText("Pending confirmations")).toBeTruthy()
    expect(screen.queryByText("Refund obligations")).toBeNull()
    expect(screen.getByText("Clear")).toBeTruthy()
    expect(screen.getByText("Queue temporarily unavailable")).toBeTruthy()
    expect(screen.getByText("1 unavailable")).toBeTruthy()
  })
})
