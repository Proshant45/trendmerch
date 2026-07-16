import { describe, expect, it } from "vitest"

import { toStorefrontProduct, type PublicProduct } from "@/lib/api/public-catalog"

function product(sellingMode: PublicProduct["selling_mode"]): PublicProduct {
  return {
    name: "Product",
    slug: "product",
    base_price: 50_000,
    is_featured: false,
    selling_mode: sellingMode,
    availability: { available: true, available_stock_total: 1, variant_count: 1, available_variant_count: 1 },
    variants: [],
  }
}

describe("public product offer classification", () => {
  it("creates ready-stock controls only for ready-stock mode", () => {
    expect(toStorefrontProduct(product("ready_stock")).offerKind).toBe("ready_stock")
  })

  it("requires campaign context for direct preorder URLs", () => {
    expect(toStorefrontProduct(product("preorder")).offerKind).toBe("preorder_context_required")
  })

  it("keeps unavailable products presentation-only", () => {
    expect(toStorefrontProduct(product("unavailable")).offerKind).toBe("unavailable")
  })
})
