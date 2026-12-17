import { act, renderHook } from "@testing-library/react"
import { afterEach, expect, it, vi } from "vitest"
import { useReadyStockQuote } from "@/app/checkout/use-ready-stock-quote"
import type { ReadyStockQuoteInput } from "@/lib/api/customer"

const quote = vi.hoisted(() => vi.fn())
vi.mock("@/features/customer/actions/customer-api", () => ({ quoteReadyStockAction: quote }))
afterEach(() => { vi.useRealTimers() })

it("invalidates old prices during zone, coupon and cart changes, failures and sale expiry", async () => {
  vi.useFakeTimers()
  const tick = (ms: number) => act(async () => { await vi.advanceTimersByTimeAsync(ms) })
  const inside = { delivery_zone: "inside_dhaka", items: [{ variant_id: "tee", quantity: 1 }] }
  const outside = { ...inside, delivery_zone: "outside_dhaka" }
  const sale = { total: 53000, expires_at: new Date(Date.now() + 2000).toISOString() }
  let finish!: (value: typeof sale) => void
  quote.mockResolvedValueOnce(sale)
    .mockImplementationOnce(() => new Promise((resolve) => { finish = resolve }))
    .mockRejectedValueOnce(new Error("Unavailable"))
    .mockResolvedValueOnce(sale)
    .mockResolvedValueOnce({ total: 68000, expires_at: new Date(Date.now() + 5000).toISOString() })
  const { result, rerender } = renderHook((input: ReadyStockQuoteInput) => useReadyStockQuote(input), { initialProps: inside as ReadyStockQuoteInput })
  expect(result.current.quote).toBeNull()
  await tick(250)
  expect(result.current.quote?.total).toBe(53000)
  rerender(outside)
  expect(result.current.quote).toBeNull()
  await tick(250)
  const coupon = { ...outside, coupon_code: "SAVE" }
  rerender(coupon)
  await tick(250)
  await act(async () => finish(sale))
  expect(result.current.failed).toBe(true)
  expect(result.current.quote).toBeNull()
  act(() => result.current.retry())
  await tick(250)
  expect(result.current.quote?.total).toBe(53000)
  await tick(1000)
  expect(result.current.quote).toBeNull()
  await tick(250)
  expect(result.current.quote?.total).toBe(68000)
  rerender({ ...coupon, items: [{ variant_id: "tee", quantity: 2 }] })
  expect(result.current.quote).toBeNull()
})
