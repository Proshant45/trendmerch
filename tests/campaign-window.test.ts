import { describe, expect, it } from "vitest"

import { campaignPurchasability } from "@/lib/domain/campaign-window"

const now = new Date("2026-07-16T12:00:00Z")

describe("campaignPurchasability", () => {
  it.each([
    ["scheduled", "2026-07-16T11:00:00Z", "2026-07-17T12:00:00Z"],
    ["live", "2026-07-16T13:00:00Z", "2026-07-17T12:00:00Z"],
    ["closed", "2026-07-15T12:00:00Z", "2026-07-16T11:00:00Z"],
    ["cancelled", "2026-07-15T12:00:00Z", "2026-07-17T12:00:00Z"],
    ["archived", "2026-07-15T12:00:00Z", "2026-07-17T12:00:00Z"],
  ] as const)("rejects %s campaigns", (status, startsAt, closesAt) => {
    expect(campaignPurchasability({ status, startsAt, closesAt }, now).purchasable).toBe(false)
  })

  it("accepts a live campaign inside its half-open window", () => {
    expect(campaignPurchasability({ status: "live", startsAt: "2026-07-16T11:00:00Z", closesAt: "2026-07-16T13:00:00Z" }, now).purchasable).toBe(true)
  })

  it("rejects purchasing at the exact close instant", () => {
    expect(campaignPurchasability({ status: "live", closesAt: now.toISOString() }, now).purchasable).toBe(false)
  })
})
