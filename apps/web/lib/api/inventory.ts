import { apiFetch } from "@/lib/api/client"

export const INVENTORY_REASONS = [
  "initial_stock",
  "restock",
  "correction_increase",
  "correction_decrease",
  "damage",
  "loss",
] as const

export const INVENTORY_MOVEMENT_REASONS = [
  ...INVENTORY_REASONS,
  "dispatch",
  "return_to_stock",
] as const

export type InventoryReason = (typeof INVENTORY_REASONS)[number]
export type InventoryMovementReason = (typeof INVENTORY_MOVEMENT_REASONS)[number]
export type InventoryReservationState = "active" | "released" | "consumed"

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
  shipping_weight_grams: number | null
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

export type InventoryMovement = {
  id: string
  variant_id: string
  product_id: string
  product_name: string
  sku: string
  combination: string
  location_id: string
  location_name: string
  quantity_delta: number
  resulting_on_hand_quantity?: number | null
  reason: InventoryMovementReason
  note?: string | null
  source_type?: string | null
  source_id?: string | null
  source_reference?: string | null
  actor_type: "customer" | "admin" | "system" | "courier"
  actor_id?: string | null
  actor_name?: string | null
  created_at: string
}

export type InventoryMovementPage = {
  data: InventoryMovement[]
  total: number
  page: number
  limit: number
}

export type InventoryReservation = {
  id: string
  order_item_id: string
  order_id: string
  order_number: string
  variant_id: string
  product_id: string
  product_name: string
  sku: string
  combination: string
  location_id: string
  location_name: string
  quantity: number
  state: InventoryReservationState
  created_at: string
  released_at?: string | null
  consumed_at?: string | null
}

export type InventoryReservationPage = {
  data: InventoryReservation[]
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

export async function listInventoryMovements(
  token: string,
  filters: { search?: string; reason?: string; direction?: string; page?: number; limit?: number } = {},
) {
  return apiFetch<InventoryMovementPage>("/admin/inventory/movements", {
    token,
    query: {
      search: filters.search,
      reason: filters.reason,
      direction: filters.direction,
      page: filters.page?.toString(),
      limit: filters.limit?.toString(),
    },
  })
}

export async function listInventoryReservations(
  token: string,
  filters: { search?: string; state?: string; page?: number; limit?: number } = {},
) {
  return apiFetch<InventoryReservationPage>("/admin/inventory/reservations", {
    token,
    query: {
      search: filters.search,
      state: filters.state,
      page: filters.page?.toString(),
      limit: filters.limit?.toString(),
    },
  })
}
