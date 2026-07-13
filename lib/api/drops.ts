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

export async function updateDropStatus(
  token: string,
  id: string,
  status: string,
) {
  return apiFetch<Drop>(`/admin/drops/${id}/status`, {
    method: "PUT",
    token,
    body: JSON.stringify({ status }),
  })
}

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
