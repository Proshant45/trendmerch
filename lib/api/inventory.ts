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
  VariantID: string
  LocationID: string
  CachedOnHand: number
  MovementOnHand: number
  CachedReserved: number
  ActiveReserved: number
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
