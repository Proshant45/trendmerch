import { describe, expect, it } from "vitest"

import { canPublishReadyStock, sellingModeGuidance } from "@/lib/domain/selling-mode"

describe("selling mode policy", () => {
  it("publishes only active, stocked, unavailable products", () => {
    expect(canPublishReadyStock({ mode: "unavailable", status: "active", availableStock: 1 })).toBe(true)
    expect(canPublishReadyStock({ mode: "preorder", status: "active", availableStock: 5 })).toBe(false)
    expect(canPublishReadyStock({ mode: "unavailable", status: "paused", availableStock: 5 })).toBe(false)
    expect(canPublishReadyStock({ mode: "unavailable", status: "active", availableStock: 0 })).toBe(false)
  })

  it("explains that preorder is campaign controlled", () => {
    expect(sellingModeGuidance("preorder")).toContain("live drop")
  })
})
