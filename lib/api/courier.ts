import { apiFetch } from "@/lib/api/client"

export type CourierLocation = {
  id: number
  name: string
  home_delivery_available?: boolean
  pickup_available?: boolean
}

export type CourierDelivery = {
  id: string
  order_id: string
  status: string
  provider?: string
  consignment_id?: string
  booking_state: "unbooked" | "requesting" | "booked" | "unknown" | "failed"
  latest_provider_status?: string
  provider_store_id?: number
  provider_city_id?: number
  provider_zone_id?: number
  provider_area_id?: number
  delivery_type?: 12 | 48
  shipment_weight_grams?: number
  cod_amount?: number
  quoted_courier_fee?: number
  actual_courier_fee?: number
  special_instructions?: string
  booked_at?: string
  provider_updated_at?: string
  reconciliation_required: boolean
  reconciliation_reason?: string
  created_at: string
  updated_at: string
}

export type CourierEvent = {
  id: string
  event_name: string
  provider_status?: string
  provider_timestamp?: string
  collected_amount?: number
  delivery_fee?: number
  invoice_id?: string
  return_reference?: string
  return_type?: string
  reason?: string
  processing_state: "pending" | "applied" | "needs_review" | "unmatched"
  processing_error?: string
  created_at: string
}

export type CourierAdminDetail = {
  delivery?: CourierDelivery
  events: CourierEvent[]
  cod_settlement: {
    collection_recorded: boolean
    collection_payment_id?: string
    collection_reference?: string
    payout_recorded: boolean
    payout_reference?: string
  }
}

export type CourierAdminSummary = {
  delivery?: CourierDelivery
}

export type CourierAdminListItem = CourierDelivery & {
  order_number: string
  customer_name: string
  customer_phone: string
  order_status: string
  payment_status: string
  delivery_status: string
  payment_plan: string
}

export type CourierAdminList = {
  data: CourierAdminListItem[]
  total: number
  page: number
  limit: number
}

export type CourierSelection = {
  store_id: number
  city_id: number
  zone_id: number
  area_id: number
  delivery_type: 12 | 48
  special_instructions?: string
}

export function getOrderCourierDetail(token: string, orderId: string) {
  return apiFetch<CourierAdminSummary>(`/admin/orders/${orderId}/delivery`, { token })
}

export function getCourierDetail(token: string, deliveryId: string) {
  return apiFetch<CourierAdminDetail>(`/admin/deliveries/${deliveryId}`, { token })
}

export function listCourierDeliveries(token: string, filters: { search?: string; booking_state?: string; provider_status?: string; reconciliation_required?: string; page?: number; limit?: number } = {}) {
  return apiFetch<CourierAdminList>("/admin/deliveries", { token, query: {
    search: filters.search,
    booking_state: filters.booking_state,
    provider_status: filters.provider_status,
    reconciliation_required: filters.reconciliation_required,
    page: filters.page?.toString(),
    limit: filters.limit?.toString(),
  } })
}

export function getPathaoStores(token: string) {
  return apiFetch<CourierLocation[]>("/admin/couriers/pathao/stores", { token })
}

export function getPathaoCities(token: string) {
  return apiFetch<CourierLocation[]>("/admin/couriers/pathao/cities", { token })
}

export function getPathaoZones(token: string, cityId: number) {
  return apiFetch<CourierLocation[]>(`/admin/couriers/pathao/cities/${cityId}/zones`, { token })
}

export function getPathaoAreas(token: string, zoneId: number) {
  return apiFetch<CourierLocation[]>(`/admin/couriers/pathao/zones/${zoneId}/areas`, { token })
}

export function quotePathaoDelivery(token: string, orderId: string, selection: CourierSelection) {
  return apiFetch<{ courier_fee: number; weight_grams: number }>(`/admin/orders/${orderId}/delivery/quote`, {
    method: "POST",
    token,
    body: JSON.stringify(selection),
  })
}

export function bookPathaoDelivery(token: string, orderId: string, selection: CourierSelection, idempotencyKey: string) {
  return apiFetch<CourierDelivery>(`/admin/orders/${orderId}/delivery/book`, {
    method: "POST",
    token,
    headers: { "Idempotency-Key": idempotencyKey },
    body: JSON.stringify(selection),
  })
}

export function resyncPathaoDelivery(token: string, deliveryId: string, consignmentId?: string) {
  return apiFetch<CourierDelivery>(`/admin/deliveries/${deliveryId}/resync`, {
    method: "POST",
    token,
    body: JSON.stringify({ consignment_id: consignmentId || undefined }),
  })
}
