import { apiFetch } from "@/lib/api/client"
import type {
  Drop,
  DropDetail,
  DropProduct,
  DropStatus,
  DropVariant,
  PaymentRule,
} from "@/lib/domain/drops"

// --- Drops API ---

export type DropFilters = {
  status?: DropStatus
  search?: string
}

export type CreateDropInput = {
  code?: string
  name: string
  slug?: string
  theme?: string
  description?: string
  starts_at?: string | null
  closes_at?: string | null
  estimated_production_start?: string | null
  estimated_delivery_start?: string | null
  estimated_delivery_end?: string | null
  payment_rule?: PaymentRule
  advance_amount?: number | null
  minimum_order_threshold?: number | null
  social_post_url?: string
}

export type UpdateDropInput = {
  name?: string
  slug?: string
  theme?: string
  description?: string
  starts_at?: string | null
  closes_at?: string | null
  estimated_production_start?: string | null
  estimated_delivery_start?: string | null
  estimated_delivery_end?: string | null
  payment_rule?: PaymentRule
  advance_amount?: number | null
  minimum_order_threshold?: number | null
  social_post_url?: string
}

export async function listDrops(token: string, filters: DropFilters = {}) {
  return apiFetch<Drop[]>("/admin/drops", {
    token,
    query: {
      status: filters.status,
      search: filters.search,
    },
  })
}

export async function getDrop(token: string, id: string) {
  return apiFetch<DropDetail>(`/admin/drops/${id}`, { token })
}

export async function createDrop(token: string, input: CreateDropInput) {
  return apiFetch<Drop>("/admin/drops", {
    method: "POST",
    token,
    body: JSON.stringify(input),
  })
}

export async function updateDrop(
  token: string,
  id: string,
  input: UpdateDropInput,
) {
  return apiFetch<Drop>(`/admin/drops/${id}`, {
    method: "PUT",
    token,
    body: JSON.stringify(input),
  })
}

function dropCommand<T>(token: string, path: string, body?: unknown) {
  return apiFetch<T>(path, {
    method: "POST",
    token,
    headers: { "Idempotency-Key": crypto.randomUUID() },
    body: body === undefined ? undefined : JSON.stringify(body),
  })
}

export const scheduleDrop = (token: string, id: string) => dropCommand<Drop>(token, `/admin/drops/${id}/schedule`)
export const openDropNow = (token: string, id: string) => dropCommand<Drop>(token, `/admin/drops/${id}/open-now`)
export const closeDropEarly = (token: string, id: string, reason: string) => dropCommand<Drop>(token, `/admin/drops/${id}/close-early`, { reason })
export const cancelDrop = (token: string, id: string, reason: string, production = false) => dropCommand<Drop>(token, `/admin/drops/${id}/${production ? "cancel-production" : "cancel"}`, { reason })
export const archiveDrop = (token: string, id: string) => dropCommand<Drop>(token, `/admin/drops/${id}/archive`)
export const reviseDropTerms = (token: string, id: string, reason: string) => dropCommand<Drop>(token, `/admin/drops/${id}/revise-terms`, { reason })
export const extendDrop = (token: string, id: string, input: { closes_at: string; estimated_delivery_start: string; estimated_delivery_end: string; reason: string }) => dropCommand<Drop>(token, `/admin/drops/${id}/extend`, input)
export const reconcileLegacyDrop = (token: string, id: string, reason: string) => dropCommand<Drop>(token, `/admin/drops/${id}/reconcile-legacy`, { reason })
export const restoreDropProductReadyStock = (token: string, id: string, productId: string) => dropCommand<void>(token, `/admin/drops/${id}/products/${productId}/restore-ready-stock`)

export type ReconciliationProduct = { product_id: string; product_name: string; confirmed_quantity: number; production_minimum: number; decision: "met" | "below_minimum" | "approved_below_minimum" }
export type DropReconciliation = { drop_id: string; submitted_quantity: number; confirmed_quantity: number; unresolved_payment_attempts: number; open_correction_windows: number; pending_cancellations: number; products: ReconciliationProduct[]; can_finalize: boolean }
export type ProductionSubstitution = { id: string; production_allocation_id: string; replacement_variant_id?: string; decision: "pending" | "accepted" | "wait_replacement" | "cancelled"; contact_evidence?: string; reason?: string; quantity: number; price_adjustment: number; deadline: string; decided_at?: string }
export type ProductionAllocation = { id: string; order_item_id: string; committed_quantity: number; accepted_quantity: number; cancelled_quantity: number; priority_at: string; substitutions: ProductionSubstitution[] }
export type ProductionPlanItem = { id: string; drop_term_variant_id: string; variant_id: string; sku: string; quantity: number; minimum_decision: string; outstanding_quantity: number; shortages: Array<{ id: string; production_batch_item_id: string; quantity: number; resolved_quantity: number; status: string; created_at: string }>; allocations: ProductionAllocation[] }
export type ProductionPlan = { id: string; drop_id: string; version: number; status: string; created_at: string; items: ProductionPlanItem[] }
export type ProductionBatch = { id: string; batch_number: string; drop_id: string; production_plan_id: string; vendor_id: string; replaces_batch_id?: string; status: "draft" | "started" | "completed" | "failed"; started_at?: string; completed_at?: string; items: Array<{ id: string; production_plan_item_id: string; committed_quantity: number; accepted_quantity: number; rejected_quantity: number; surplus_quantity: number }> }
export type Vendor = { id: string; code: string; name: string; contact_name: string; phone: string; email: string; notes: string; active: boolean }

export const getDropReconciliation = (token: string, id: string) => apiFetch<DropReconciliation>(`/admin/drops/${id}/reconciliation`, { token })
export const finalizeDrop = (token: string, id: string, productIds: string[], reason: string) => dropCommand<ProductionPlan>(token, `/admin/drops/${id}/${productIds.length ? "finalize-with-minimum-override" : "finalize"}`, { approve_below_minimum_product_ids: productIds, reason })
export const getActiveProductionPlan = (token: string, dropId: string) => apiFetch<ProductionPlan>(`/admin/drops/${dropId}/production-plan`, { token })
export const listProductionBatches = (token: string, planId: string) => apiFetch<ProductionBatch[]>(`/admin/production-plans/${planId}/batches`, { token })
export const listVendors = (token: string) => apiFetch<Vendor[]>("/admin/vendors", { token })
export const createVendor = (token: string, input: Omit<Vendor, "id">) => apiFetch<Vendor>("/admin/vendors", { method: "POST", token, body: JSON.stringify(input) })
export const updateVendor = (token: string, id: string, input: Omit<Vendor, "id">) => apiFetch<Vendor>(`/admin/vendors/${id}`, { method: "PUT", token, body: JSON.stringify(input) })
export const reviseProductionPlan = (token: string, id: string, items: Array<{ production_plan_item_id: string; quantity: number }>, reason: string) => dropCommand<ProductionPlan>(token, `/admin/production-plans/${id}/revise`, { items, reason })
export const createProductionBatch = (token: string, planId: string, vendorId: string, items: Array<{ production_plan_item_id: string; quantity: number }>) => dropCommand<ProductionBatch>(token, `/admin/production-plans/${planId}/batches`, { vendor_id: vendorId, items })
export const replaceProductionBatch = (token: string, batchId: string, vendorId: string, items: Array<{ production_plan_item_id: string; quantity: number }>) => dropCommand<ProductionBatch>(token, `/admin/production-batches/${batchId}/replacement`, { vendor_id: vendorId, items })
export const adjustProductionBatch = (token: string, batchId: string, items: Array<{ production_plan_item_id: string; quantity: number }>, reason: string) => dropCommand<ProductionBatch>(token, `/admin/production-batches/${batchId}/adjust`, { items, reason })
export const startProductionBatch = (token: string, id: string) => dropCommand<ProductionBatch>(token, `/admin/production-batches/${id}/start`)
export const completeProductionBatch = (token: string, id: string, outcomes: Array<{ production_batch_item_id: string; accepted_quantity: number; rejected_quantity: number; surplus_quantity: number }>, reason: string) => dropCommand<ProductionBatch>(token, `/admin/production-batches/${id}/complete`, { outcomes, reason })
export const failProductionBatch = (token: string, id: string, reason: string) => dropCommand<ProductionBatch>(token, `/admin/production-batches/${id}/fail`, { reason })
export const cancelProductionShortage = (token: string, planItemId: string, quantity: number, reason: string) => dropCommand<ProductionPlan>(token, `/admin/production-plan-items/${planItemId}/cancel-shortage`, { quantity, reason })
export const createProductionSubstitution = (token: string, allocationId: string, input: { replacement_variant_id: string; quantity: number; contact_evidence: string; reason: string; deadline: string; price_adjustment: number }) => dropCommand<ProductionSubstitution>(token, `/admin/production-allocations/${allocationId}/substitutions`, input)
export const decideProductionSubstitution = (token: string, substitutionId: string, decision: "accepted" | "wait_replacement" | "cancelled", contactEvidence: string, reason: string) => dropCommand<ProductionSubstitution>(token, `/admin/production-substitutions/${substitutionId}/decision`, { decision, contact_evidence: contactEvidence, reason })

// --- Drop Products API ---

export type AddDropProductInput = {
  product_id: string
  sort_order?: number
  featured?: boolean
  drop_price?: number | null
  production_minimum?: number | null
}

export type UpdateDropProductInput = {
  sort_order?: number
  featured?: boolean
  drop_price?: number | null
  production_minimum?: number | null
}

export async function listDropProducts(token: string, dropId: string) {
  return apiFetch<DropProduct[]>(`/admin/drops/${dropId}/products`, { token })
}

export async function addDropProduct(
  token: string,
  dropId: string,
  input: AddDropProductInput,
) {
  return apiFetch<DropProduct>(`/admin/drops/${dropId}/products`, {
    method: "POST",
    token,
    body: JSON.stringify(input),
  })
}

export async function updateDropProduct(
  token: string,
  id: string,
  input: UpdateDropProductInput,
) {
  return apiFetch<DropProduct>(`/admin/drop-products/${id}`, {
    method: "PUT",
    token,
    body: JSON.stringify(input),
  })
}

export async function removeDropProduct(token: string, id: string) {
  return apiFetch<void>(`/admin/drop-products/${id}`, {
    method: "DELETE",
    token,
  })
}

// --- Drop Variants API ---

export type AddDropVariantInput = {
  variant_id: string
  preorder_price: number
  required_advance: number
}

export type UpdateDropVariantInput = {
  preorder_price?: number
  required_advance?: number
}

export async function addDropVariant(
  token: string,
  dropProductId: string,
  input: AddDropVariantInput,
) {
  return apiFetch<DropVariant>(`/admin/drop-products/${dropProductId}/variants`, {
    method: "POST",
    token,
    body: JSON.stringify(input),
  })
}

export async function updateDropVariant(
  token: string,
  id: string,
  input: UpdateDropVariantInput,
) {
  return apiFetch<DropVariant>(`/admin/drop-variants/${id}`, {
    method: "PUT",
    token,
    body: JSON.stringify(input),
  })
}

export async function removeDropVariant(token: string, id: string) {
  return apiFetch<void>(`/admin/drop-variants/${id}`, {
    method: "DELETE",
    token,
  })
}
