import { apiFetch } from "@/lib/api/client"
import type {
  Order,
  OrderStatus,
  PaymentStatus,
  OrderType,
  PaymentPlan,
} from "@/lib/domain/orders"

export type OrderFilters = {
  order_status?: OrderStatus
  payment_status?: PaymentStatus
  order_type?: OrderType
  search?: string
  page?: number
  limit?: number
}

export type OrderItemInput = {
  product_id: string
  variant_id: string
  drop_id?: string
  quantity: number
}

export type CreateOrderInput = {
  customer_name: string
  customer_phone_raw: string
  customer_email?: string
  delivery_address: string
  delivery_zone: string
  district?: string
  area?: string
  source_platform?: string
  source_ref?: string
  utm_source?: string
  utm_medium?: string
  utm_campaign?: string
  order_type: OrderType
  delivery_charge?: number
  discount?: number
  payment_plan: PaymentPlan
  primary_payment_method?: string
  remaining_payment_method?: string
  notes_customer?: string
  notes_admin?: string
  items: OrderItemInput[]
}

export type UpdateOrderInput = {
  customer_name?: string
  customer_phone_raw?: string
  customer_email?: string
  delivery_address?: string
  district?: string
  area?: string
  delivery_charge?: number
  discount?: number
  primary_payment_method?: string
  remaining_payment_method?: string
  notes_customer?: string
  notes_admin?: string
}

export type PaginatedOrders = {
  orders: Order[]
  total: number
  page: number
  limit: number
}

export async function listOrders(token: string, filters: OrderFilters = {}) {
  // apiFetch automatically parses `{ orders: [...], total: ... }` if returned,
  // but let's check what the backend returns. The backend handler returns:
  // `c.JSON(200, gin.H{"data": orders, "total": total, "page": page, "limit": limit})`
  // Ah! The backend returns the array inside "data"! Let's map it safely.
  const res = await apiFetch<{ data: Order[]; total: number; page: number; limit: number }>(
    "/admin/orders",
    {
      token,
      query: {
        order_status: filters.order_status,
        payment_status: filters.payment_status,
        order_type: filters.order_type,
        search: filters.search,
        page: filters.page?.toString(),
        limit: filters.limit?.toString(),
      },
    },
  )

  return {
    orders: res.data || [],
    total: res.total || 0,
    page: res.page || 1,
    limit: res.limit || 10,
  }
}

export async function getOrder(token: string, id: string) {
  // The backend handler returns `c.JSON(200, order)`
  return apiFetch<Order>(`/admin/orders/${id}`, { token })
}

export async function createOrder(token: string, input: CreateOrderInput) {
  return apiFetch<Order>("/admin/orders", {
    method: "POST",
    token,
    body: JSON.stringify(input),
  })
}

export async function updateOrder(token: string, id: string, input: UpdateOrderInput) {
  return apiFetch<Order>(`/admin/orders/${id}`, {
    method: "PUT",
    token,
    body: JSON.stringify(input),
  })
}

export async function updateOrderStatus(token: string, id: string, status: OrderStatus) {
  return apiFetch<Order>(`/admin/orders/${id}/status`, {
    method: "PUT",
    token,
    body: JSON.stringify({ status }),
  })
}

export async function updateOrderPaymentStatus(token: string, id: string, status: PaymentStatus) {
  return apiFetch<Order>(`/admin/orders/${id}/payment-status`, {
    method: "PUT",
    token,
    body: JSON.stringify({ status }),
  })
}

function command<T>(token: string, path: string, body?: unknown, idempotencyKey = crypto.randomUUID()) {
  return apiFetch<T>(path, {
    method: "POST",
    token,
    headers: { "Idempotency-Key": idempotencyKey },
    body: body === undefined ? undefined : JSON.stringify(body),
  })
}

export const confirmReadyStockOrder = (token: string, id: string) =>
  command<Order>(token, `/admin/orders/${id}/confirm`)

export const confirmPreorder = (token: string, id: string) =>
  command<Order>(token, `/admin/orders/${id}/confirm-preorder`)

export const approvePreorder = (token: string, id: string, reason: string) =>
  command<Order>(token, `/admin/orders/${id}/approve-preorder`, { reason })

export const cancelReadyStockOrder = (token: string, id: string, reason: string) =>
  command<Order>(token, `/admin/orders/${id}/cancel`, { reason })

export const dispatchReadyStockOrder = (token: string, id: string) =>
  command<Order>(token, `/admin/orders/${id}/dispatch`)

export const deliverReadyStockOrder = (token: string, id: string) =>
  command<Order>(token, `/admin/orders/${id}/deliver`)

export const failDelivery = (token: string, id: string, reason: string) =>
  command<Order>(token, `/admin/orders/${id}/delivery-failed`, { reason })

export const retryDelivery = (token: string, id: string) =>
  command<Order>(token, `/admin/orders/${id}/retry-delivery`)

export const recordOrderPayment = (
  token: string,
  id: string,
  input: { amount: number; method: string; external_reference?: string },
) => command<Order>(token, `/admin/orders/${id}/payments`, input)

export const recordOrderRefund = (
  token: string,
  id: string,
  input: { amount: number; parent_payment_id?: string; reason: string; policy?: "return" | "cancellation" | "correction"; include_delivery_charge?: boolean; delivery_charge_override_reason?: string },
) => command<Order>(token, `/admin/orders/${id}/refunds`, input)

export const recordCODCollection = (
  token: string,
  id: string,
  input: { amount: number; external_reference?: string },
) => command<Order>(token, `/admin/orders/${id}/cod-collections`, input)

export const recordCourierPayout = (
  token: string,
  id: string,
  input: { collection_payment_id?: string; external_reference?: string },
) => command<Order>(token, `/admin/orders/${id}/courier-payouts`, input)

export type ReturnDisposition = "sellable" | "damaged" | "rejected"

export type ReturnRecord = {
  id: string
  status: string
  replacement_order_id?: string
  items: Array<{ id: string; order_item_id: string; quantity: number; disposition?: ReturnDisposition }>
}

export const linkExchangeOrder = (token: string, returnId: string, replacementOrderId: string) =>
  command<ReturnRecord>(token, `/admin/returns/${returnId}/exchange`, { replacement_order_id: replacementOrderId })

export const requestOrderReturn = (
  token: string,
  id: string,
  input: { reason: string; items: Array<{ order_item_id: string; quantity: number }> },
) => command<ReturnRecord>(token, `/admin/orders/${id}/returns`, input)

export const inspectOrderReturn = (
  token: string,
  returnId: string,
  input: { items: Array<{ return_item_id: string; disposition: ReturnDisposition }> },
) => command<ReturnRecord>(token, `/admin/returns/${returnId}/inspect`, input)

export type PaymentAttempt = {
  id: string
  order_id: string
  method: string
  amount: number
  sender_phone?: string
  status: string
  external_reference?: string
  rejection_reason?: string
  rejection_note?: string
  replaces_attempt_id?: string
  correction_deadline?: string
  created_at: string
}

export const PAYMENT_REJECTION_REASONS = [
  "wrong_amount",
  "transaction_not_found",
  "sender_phone_mismatch",
  "duplicate_payment",
  "suspected_fraud",
  "expired_window",
  "other",
] as const

export type PaymentRejectionReason = (typeof PAYMENT_REJECTION_REASONS)[number]

export function isPaymentRejectionReason(value: string): value is PaymentRejectionReason {
  return (PAYMENT_REJECTION_REASONS as readonly string[]).includes(value)
}

export async function listPendingPaymentAttempts(token: string) {
  const response = await apiFetch<{ data: PaymentAttempt[] }>("/admin/payment-attempts", { token })
  return response.data
}

export const verifyPaymentAttempt = (token: string, id: string, idempotencyKey?: string) =>
  command<PaymentAttempt>(token, `/admin/payment-attempts/${id}/verify`, undefined, idempotencyKey)

export const rejectPaymentAttempt = (
  token: string,
  id: string,
  reason: PaymentRejectionReason,
  note: string,
  idempotencyKey?: string,
) =>
  command<PaymentAttempt>(
    token,
    `/admin/payment-attempts/${id}/reject`,
    { reason, note },
    idempotencyKey,
  )

export type Coupon = {
  id: string
  code: string
  discount_type: "percentage" | "fixed" | "free_shipping"
  value: number
  max_discount?: number | null
  minimum_subtotal: number
  starts_at?: string | null
  ends_at?: string | null
  usage_limit?: number | null
  per_customer_limit?: number | null
  active: boolean
  eligible_order_types: Array<"ready_stock" | "preorder">
  drop_ids: string[]
  product_ids: string[]
  reduces_required_advance: boolean
}

export async function listCoupons(token: string, includeInactive = true) {
  const response = await apiFetch<{ data: Coupon[] }>("/admin/coupons", { token, query: { include_inactive: String(includeInactive) } })
  return response.data
}

export async function createCoupon(token: string, input: Omit<Coupon, "id">) {
  return apiFetch<Coupon>("/admin/coupons", { method: "POST", token, body: JSON.stringify(input) })
}

export async function updateCoupon(token: string, id: string, input: Omit<Coupon, "id">) {
  return apiFetch<Coupon>(`/admin/coupons/${id}`, { method: "PUT", token, body: JSON.stringify(input) })
}

export type RefundObligation = { id: string; order_id: string; order_number: string; source_type: string; amount: number; settled_amount: number; status: "due" | "partially_settled" | "settled" | "waived"; reason: string; created_at: string }
export async function listRefundObligations(token: string, status?: string) {
  const response = await apiFetch<{ data: RefundObligation[] }>("/admin/refund-obligations", { token, query: { status } })
  return response.data
}
