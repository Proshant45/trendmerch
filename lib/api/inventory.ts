import { apiFetch } from "@/lib/api/client"

export const INVENTORY_REASONS = [
  "initial_stock",
  "restock",
  "correction_increase",
  "correction_decrease",
  "damage",
  "loss",
] as const

export type InventoryReason = (typeof INVENTORY_REASONS)[number]

export type InventoryBalance = {
  variant_id: string
  location_id: string
  on_hand_quantity: number
  reserved_quantity: number
  updated_at: string
}

export type InventoryDiscrepancy = {
  variant_id: string
  location_id: string
  product_name: string
  sku: string
  combination: string
  cached_on_hand: number
  movement_on_hand: number
  cached_reserved: number
  active_reserved: number
}

export type InventoryVariant = {
  variant_id: string
  product_id: string
  product_name: string
  sku: string
  combination: string
  resolved_price: number
  price_override: number | null
  on_hand_quantity: number
  reserved_quantity: number
  available_quantity: number
  variant_active: boolean
  product_status: string
  has_movements: boolean
}

export type InventoryVariantPage = {
  data: InventoryVariant[]
  total: number
  page: number
  limit: number
}

export async function listInventoryVariants(
  token: string,
  filters: { search?: string; stock?: string; active?: string; product_id?: string; page?: number; limit?: number } = {},
) {
  return apiFetch<InventoryVariantPage>("/admin/inventory/variants", {
    token,
    query: {
      search: filters.search,
      stock: filters.stock,
      active: filters.active,
      product_id: filters.product_id,
      page: filters.page?.toString(),
      limit: filters.limit?.toString(),
    },
  })
}

export async function adjustInventory(
  token: string,
  input: {
    variant_id: string
    quantity_delta: number
    reason: InventoryReason
    note?: string
  },
  idempotencyKey: string,
) {
  return apiFetch<InventoryBalance>("/admin/inventory/adjustments", {
    method: "POST",
    token,
    headers: { "Idempotency-Key": idempotencyKey },
    body: JSON.stringify(input),
  })
}

export async function getInventoryReconciliation(token: string) {
  return apiFetch<{ discrepancies: InventoryDiscrepancy[] }>(
    "/admin/inventory/reconciliation",
    { token },
  )
}
