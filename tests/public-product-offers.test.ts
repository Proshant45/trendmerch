import { describe, expect, it } from "vitest"

import { toStorefrontProduct, toStorefrontVariant, type PublicProduct } from "@/lib/api/public-catalog"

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

describe("canonical public variant contract", () => {
  it("uses ordered option values and available stock without legacy wire fields", () => {
    const variant = toStorefrontVariant({
      id: "variant-1",
      sku: "TEE-BLACK-M",
      combination_key: "color:black|size:m",
      resolved_price: 50_000,
      offer: { price: 50_000, on_sale: false, discount_amount: 0, discount_percentage: 0 },
      available_stock: 7,
      option_values: [
        { id: "medium", product_option_id: "size", label: "M", option_name: "Size", sort_order: 2 },
        { id: "black", product_option_id: "color", label: "Black", option_name: "Color", swatch_hex: "#000000", sort_order: 1 },
      ],
    })

    expect(variant.label).toBe("Black / M")
    expect(variant.options.map((option) => option.name)).toEqual(["Color", "Size"])
    expect(variant.availableStock).toBe(7)
  })
})
