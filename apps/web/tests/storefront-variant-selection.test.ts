import { describe, expect, it } from "vitest"

import type {
  StorefrontOptionValue,
  StorefrontVariant,
} from "@/lib/api/public-catalog"
import {
  initialStorefrontVariantId,
  storefrontOptionValueAvailable,
  storefrontVariantForOptionValue,
} from "@/lib/storefront/variant-selection"

const small: StorefrontOptionValue = {
  id: "small",
  optionId: "size",
  name: "Size",
  label: "S",
  presentation: "text",
}
const large: StorefrontOptionValue = {
  ...small,
  id: "large",
  label: "L",
}
const red: StorefrontOptionValue = {
  id: "red",
  optionId: "color",
  name: "Color",
  label: "Red",
  presentation: "color",
}
const blue: StorefrontOptionValue = {
  ...red,
  id: "blue",
  label: "Blue",
}

function variant(
  id: string,
  options: StorefrontOptionValue[],
  availableStock = 1,
): StorefrontVariant {
  return {
    id,
    label: options.map((option) => option.label).join(" / "),
    options,
    price: 500,
    onSale: false,
    availableStock,
  }
}

describe("storefront variant selection", () => {
  it("falls back from an unavailable requested variant to an available one", () => {
    const variants = [
      variant("sold-out", [small, red], 0),
      variant("available", [large, blue], 2),
    ]

    expect(initialStorefrontVariantId(variants, "ready_stock", "sold-out")).toBe("available")
  })

  it("allows a sparse option combination to replace conflicting selections", () => {
    const selected = variant("small-red", [small, red])
    const largeBlue = variant("large-blue", [large, blue])
    const variants = [selected, largeBlue]

    expect(storefrontOptionValueAvailable(variants, "ready_stock", large)).toBe(true)
    expect(
      storefrontVariantForOptionValue(variants, "ready_stock", selected, large),
    ).toBe(largeBlue)
  })

  it("preserves as many compatible selections as possible", () => {
    const selected = variant("small-red", [small, red])
    const largeRed = variant("large-red", [large, red])
    const largeBlue = variant("large-blue", [large, blue])

    expect(
      storefrontVariantForOptionValue(
        [selected, largeBlue, largeRed],
        "ready_stock",
        selected,
        large,
      ),
    ).toBe(largeRed)
  })

  it("keeps option values disabled when every matching variant is unavailable", () => {
    expect(
      storefrontOptionValueAvailable(
        [variant("sold-out", [large, blue], 0)],
        "ready_stock",
        large,
      ),
    ).toBe(false)
  })

  it("treats variants committed to a preorder campaign as available without ready stock", () => {
    const committed = variant("preorder", [large, blue], 0)

    expect(initialStorefrontVariantId([committed], "preorder")).toBe("preorder")
    expect(storefrontOptionValueAvailable([committed], "preorder", large)).toBe(true)
  })
})
