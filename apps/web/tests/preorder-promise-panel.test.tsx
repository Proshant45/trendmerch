import { fireEvent, render, screen } from "@testing-library/react"
import { describe, expect, it, vi } from "vitest"

import { PreorderPromisePanel } from "@/components/storefront/preorder-promise-panel"
import type { PreorderQuoteResponse } from "@/lib/api/customer"

const quote: PreorderQuoteResponse = {
  items: [], subtotal: 100_000, delivery_charge: 8_000, discount: 0,
  coupon_discount: 0, coupon_shipping_discount: 0, rounding_adjustment: 0,
  total: 108_000, required_advance: 40_000, amount_due_now: 40_000,
  payment_rule: "advance_required", drop_id: "drop-1", drop_code: "DROP-1",
  drop_name: "Dhaka Run", drop_slug: "dhaka-run",
  closes_at: "2026-07-20T18:00:00Z", estimated_production_start: "2026-07-22T03:00:00Z",
  estimated_delivery_start: "2026-07-28T03:00:00Z", estimated_delivery_end: "2026-07-31T03:00:00Z",
  expires_at: "2026-07-16T12:05:00Z",
}

describe("PreorderPromisePanel", () => {
  it("shows the current campaign promise returned by the quote", () => {
    render(<PreorderPromisePanel quote={quote} error="" onRemoveStaleItems={() => {}} />)
    for (const text of ["Dhaka Run · DROP-1", "Preorders close", "Estimated production", "Estimated delivery", "Advance, then manual balance"]) {
      expect(screen.getByText(text)).toBeDefined()
    }
  })

  it("keeps stale carts recoverable without offering payment terms", () => {
    const remove = vi.fn()
    render(<PreorderPromisePanel quote={null} error="Drop closed" recoveryDropSlug="dhaka-run" onRemoveStaleItems={remove} />)
    expect(screen.getByRole("alert").textContent).toContain("Drop closed")
    expect(screen.getByRole("link", { name: "Return to this drop" }).getAttribute("href")).toBe("/drops/dhaka-run")
    fireEvent.click(screen.getByRole("button", { name: "Remove stale preorder items" }))
    expect(remove).toHaveBeenCalledOnce()
  })
})
