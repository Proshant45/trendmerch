import type { ProductStatus, SellingMode } from "@/lib/domain/catalog"

export function sellingModeGuidance(mode: SellingMode | undefined) {
  if (mode === "ready_stock") return "Visible in the ready-stock shop while an active variant has available inventory."
  if (mode === "preorder") return "Controlled by a live drop. Close or cancel the campaign before changing availability."
  return "Not currently offered. Publish available inventory or add the product to a drop."
}

export function canPublishReadyStock(input: {
  mode?: SellingMode
  status: ProductStatus
  availableStock: number
}) {
  return input.mode !== "preorder" && input.mode !== "ready_stock" && input.status === "active" && input.availableStock > 0
}
