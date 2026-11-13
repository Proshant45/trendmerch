import { act, renderHook } from "@testing-library/react"
import type { PropsWithChildren } from "react"
import { describe, expect, it, vi } from "vitest"

import {
  CartProvider,
  cartItemVariantLabel,
  cartKey,
  useCart,
} from "@/components/storefront/cart-context"
import { poishaToTaka, takaToPoisha } from "@/lib/format/money"
import {
  clearCheckoutIdempotencyKey,
  getCheckoutIdempotencyKey,
} from "@/lib/idempotency"
import { preorderLine, readyStockLine } from "./fixtures/checkout"

vi.mock("sonner", () => ({
  toast: { error: vi.fn(), info: vi.fn(), success: vi.fn() },
}))

function wrapper({ children }: PropsWithChildren) {
  return <CartProvider>{children}</CartProvider>
}

describe("checkout cart contracts", () => {
  it("uses the backend variant UUID as canonical line identity", () => {
    expect(cartKey(readyStockLine)).toBe("variant-ready-m-black")
    expect(cartKey({ ...readyStockLine, variantId: undefined })).toBe(
      "product-ready::M / Black",
    )
    expect(cartItemVariantLabel(readyStockLine)).toBe("M / Black")
  })

  it("keeps ready stock and preorder items in separate checkouts", () => {
    const { result } = renderHook(() => useCart(), { wrapper })
    act(() => result.current.addToCart(readyStockLine))
    act(() => result.current.addToCart(preorderLine))
    expect(result.current.cart).toEqual([readyStockLine])
  })

  it("rejects preorder lines from a second drop", () => {
    const { result } = renderHook(() => useCart(), { wrapper })
    act(() => result.current.addToCart(preorderLine))
    act(() =>
      result.current.addToCart({
        ...preorderLine,
        id: "product-two",
        productId: "product-two",
        variantId: "variant-two",
        dropId: "drop-two",
      }),
    )
    expect(result.current.cart).toEqual([preorderLine])
  })

  it("retains the authoritative preorder campaign identifiers and terms", () => {
    const { result } = renderHook(() => useCart(), { wrapper })
    act(() => result.current.addToCart(preorderLine))
    expect(result.current.cart[0]).toMatchObject({
      productId: preorderLine.productId,
      variantId: preorderLine.variantId,
      dropId: preorderLine.dropId,
      paymentRule: preorderLine.paymentRule,
      requiredAdvance: preorderLine.requiredAdvance,
    })
  })

  it("does not increase a ready-stock line beyond known availability", () => {
    const { result } = renderHook(() => useCart(), { wrapper })
    act(() => result.current.addToCart(readyStockLine, 2))
    act(() => result.current.addToCart(readyStockLine, 2))
    expect(result.current.cart[0].quantity).toBe(3)
    act(() => result.current.updateQuantity(cartKey(readyStockLine), 4))
    expect(result.current.cart[0].quantity).toBe(3)
  })
})

describe("checkout money and retry contracts", () => {
  it("rounds poisha to customer-facing whole taka and converts back", () => {
    expect(poishaToTaka(49)).toBe(0)
    expect(poishaToTaka(50)).toBe(1)
    expect(poishaToTaka(149)).toBe(1)
    expect(poishaToTaka(150)).toBe(2)
    expect(takaToPoisha(550)).toBe(55_000)
  })

  it("reuses a key for the same fingerprint and rotates for changed input", () => {
    vi.spyOn(crypto, "randomUUID")
      .mockReturnValueOnce("00000000-0000-4000-8000-000000000001")
      .mockReturnValueOnce("00000000-0000-4000-8000-000000000002")
    const storageKey = "checkout-test"
    const request = { operation: "checkout.create", items: [{ variant_id: "v1", quantity: 1 }] }

    const first = getCheckoutIdempotencyKey(storageKey, request)
    expect(getCheckoutIdempotencyKey(storageKey, request)).toBe(first)
    expect(getCheckoutIdempotencyKey(storageKey, { ...request, items: [{ variant_id: "v1", quantity: 2 }] })).not.toBe(first)

    clearCheckoutIdempotencyKey(storageKey)
    expect(sessionStorage.getItem(storageKey)).toBeNull()
  })
})
