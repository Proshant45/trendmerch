import { describe, expect, it, vi, beforeEach } from "vitest"
import { checkoutReadyStock, quoteReadyStock, trackOrderPublic, getGuestOrderDetails } from "@/lib/api/customer"
import * as client from "@/lib/api/client"

describe("guest checkout and public order tracking API contracts", () => {
  beforeEach(() => {
    vi.restoreAllMocks()
  })

  it("calls checkout ready-stock with no Authorization header when token is undefined (guest checkout)", async () => {
    const apiFetchSpy = vi.spyOn(client, "apiFetch").mockResolvedValue({
      order_id: "ord-guest-1",
      order_number: "TM-ORD-2026-0001",
      order_status: "pending_confirmation",
      payment_status: "unpaid",
      delivery_status: "not_ready",
      total: 100000,
      amount_due: 100000,
      customer_phone: "01711223344",
      delivery_address: "House 1, Road 2, Dhanmondi",
      district: "Dhaka",
      delivery_zone: "inside_dhaka",
      delivery_charge: 8000,
      subtotal: 92000,
      discount: 0,
      coupon_discount: 0,
      coupon_shipping_discount: 0,
      view_token: "mock-guest-view-token-123",
      items: [],
      message: "Order placed successfully",
    })

    const guestInput = {
      customer_name: "Guest User",
      customer_phone_raw: "01711223344",
      customer_email: "guest@example.com",
      delivery_address: "House 1, Road 2, Dhanmondi",
      district: "Dhaka",
      delivery_zone: "inside_dhaka",
      items: [{ variant_id: "var-1", quantity: 2 }],
    }

    const result = await checkoutReadyStock(undefined, guestInput, "idemp-guest-key-1")

    expect(apiFetchSpy).toHaveBeenCalledWith("/checkout/ready-stock", {
      method: "POST",
      token: undefined,
      headers: { "Idempotency-Key": "idemp-guest-key-1" },
      body: JSON.stringify(guestInput),
    })
    expect(result.order_number).toBe("TM-ORD-2026-0001")
    expect(result.view_token).toBe("mock-guest-view-token-123")
  })

  it("calls ready-stock quote endpoint without token for unauthenticated guest visitors", async () => {
    const apiFetchSpy = vi.spyOn(client, "apiFetch").mockResolvedValue({
      items: [],
      subtotal: 120000,
      delivery_charge: 8000,
      discount: 0,
      coupon_discount: 0,
      coupon_shipping_discount: 0,
      rounding_adjustment: 0,
      total: 128000,
      amount_due: 128000,
      expires_at: new Date(Date.now() + 60000).toISOString(),
    })

    const quoteInput = {
      delivery_zone: "inside_dhaka",
      items: [{ variant_id: "var-1", quantity: 1 }],
    }

    const quote = await quoteReadyStock(null, quoteInput)

    expect(apiFetchSpy).toHaveBeenCalledWith("/checkout/ready-stock/quote", {
      method: "POST",
      token: undefined,
      body: JSON.stringify(quoteInput),
    })
    expect(quote.total).toBe(128000)
  })

  it("requests public order tracking with query parameters order_number and phone", async () => {
    const apiFetchSpy = vi.spyOn(client, "apiFetch").mockResolvedValue({
      order_number: "TM-ORD-2026-0001",
      order_type: "ready_stock",
      order_status: "pending_confirmation",
      payment_status: "unpaid",
      delivery_status: "not_ready",
      created_at: new Date().toISOString(),
      updated_at: new Date().toISOString(),
      subtotal: 92000,
      delivery_charge: 8000,
      discount: 0,
      total: 100000,
      amount_due: 100000,
      advance_required: 0,
      payment_plan: "cod_only",
      delivery_zone: "inside_dhaka",
      delivery_address: "House 1, Road 2, Dhanmondi",
      items: [],
      timeline: [
        {
          status: "pending_confirmation",
          label: "Order Placed",
          description: "Order is pending stock confirmation",
          completed: true,
          current: true,
        },
      ],
    })

    const tracking = await trackOrderPublic(" TM-ORD-2026-0001 ", " 01711223344 ")

    expect(apiFetchSpy).toHaveBeenCalledWith("/orders/track", {
      query: {
        order_number: "TM-ORD-2026-0001",
        phone: "01711223344",
      },
    })
    expect(tracking.order_number).toBe("TM-ORD-2026-0001")
    expect(tracking.timeline).toHaveLength(1)
  })

  it("fetches guest order details by id and optional view token", async () => {
    const apiFetchSpy = vi.spyOn(client, "apiFetch").mockResolvedValue({
      id: "ord-guest-1",
      order_number: "TM-ORD-2026-0001",
      order_type: "ready_stock",
      subtotal: 92000,
      delivery_charge: 8000,
      discount: 0,
      coupon_discount: 0,
      coupon_shipping_discount: 0,
      rounding_adjustment: 0,
      total: 100000,
      advance_required: 0,
      amount_due: 100000,
      payment_plan: "cod_only",
      payment_status: "unpaid",
      order_status: "pending_confirmation",
      delivery_status: "not_ready",
      delivery_address: "House 1, Road 2",
      delivery_zone: "inside_dhaka",
      created_at: new Date().toISOString(),
      updated_at: new Date().toISOString(),
      items: [],
    })

    const details = await getGuestOrderDetails("ord-guest-1", "token-xyz")

    expect(apiFetchSpy).toHaveBeenCalledWith("/orders/view/ord-guest-1", {
      query: { token: "token-xyz" },
    })
    expect(details.id).toBe("ord-guest-1")
  })
})

describe("phone format and validation helpers", () => {
  it("validates valid Bangladeshi mobile numbers across formats", async () => {
    const { isValidBangladeshiPhone } = await import("@/lib/format/phone")
    expect(isValidBangladeshiPhone("01711223344")).toBe(true)
    expect(isValidBangladeshiPhone("+8801711223344")).toBe(true)
    expect(isValidBangladeshiPhone("8801711223344")).toBe(true)
    expect(isValidBangladeshiPhone("01812345678")).toBe(true)
    expect(isValidBangladeshiPhone("01912345678")).toBe(true)
    expect(isValidBangladeshiPhone("01312345678")).toBe(true)
    expect(isValidBangladeshiPhone("01412345678")).toBe(true)

    expect(isValidBangladeshiPhone("01112345678")).toBe(false) // invalid operator prefix 011
    expect(isValidBangladeshiPhone("017112233")).toBe(false) // too short
    expect(isValidBangladeshiPhone("0171122334455")).toBe(false) // too long
    expect(isValidBangladeshiPhone("")).toBe(false)
  })

  it("normalizes phone numbers to canonical E.164 +8801... format", async () => {
    const { normalizeBangladeshiPhone } = await import("@/lib/format/phone")
    expect(normalizeBangladeshiPhone("01711223344")).toBe("+8801711223344")
    expect(normalizeBangladeshiPhone("+8801711223344")).toBe("+8801711223344")
    expect(normalizeBangladeshiPhone("8801711223344")).toBe("+8801711223344")
  })

  it("masks phone numbers for privacy displays", async () => {
    const { maskPhoneNumber } = await import("@/lib/format/phone")
    expect(maskPhoneNumber("01711223344")).toBe("017****3344")
    expect(maskPhoneNumber("+8801711223344")).toBe("+88017****3344")
  })
})
