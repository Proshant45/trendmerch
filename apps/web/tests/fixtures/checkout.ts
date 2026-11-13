import type { CartItem } from "@/components/storefront/cart-context"

export const readyStockLine: CartItem = {
  id: "product-ready",
  productId: "product-ready",
  variantId: "variant-ready-m-black",
  name: "Ready product",
  price: 550,
  variantLabel: "M / Black",
  options: [
    { name: "Size", value: "M" },
    { name: "Color", value: "Black" },
  ],
  image: "/ready.png",
  type: "ready_stock",
  availableStock: 3,
  quantity: 1,
}

export const preorderLine: CartItem = {
  id: "product-preorder",
  productId: "product-preorder",
  variantId: "variant-preorder-l",
  dropId: "drop-one",
  paymentRule: "advance_required",
  requiredAdvance: 300,
  name: "Preorder product",
  price: 700,
  variantLabel: "L",
  image: "/preorder.png",
  type: "preorder",
  quantity: 1,
}
