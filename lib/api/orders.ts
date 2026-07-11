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

function command<T>(token: string, path: string, body?: unknown) {
  return apiFetch<T>(path, {
    method: "POST",
    token,
    headers: { "Idempotency-Key": crypto.randomUUID() },
    body: body === undefined ? undefined : JSON.stringify(body),
  })
}

export const confirmReadyStockOrder = (token: string, id: string) =>
  command<Order>(token, `/admin/orders/${id}/confirm`)

export const cancelReadyStockOrder = (token: string, id: string, reason: string) =>
  command<Order>(token, `/admin/orders/${id}/cancel`, { reason })

export const dispatchReadyStockOrder = (token: string, id: string) =>
  command<Order>(token, `/admin/orders/${id}/dispatch`)

export const deliverReadyStockOrder = (token: string, id: string) =>
  command<Order>(token, `/admin/orders/${id}/deliver`)

export const recordOrderPayment = (
  token: string,
  id: string,
  input: { amount: number; method: string; external_reference?: string },
) => command<Order>(token, `/admin/orders/${id}/payments`, input)

export const recordOrderRefund = (
  token: string,
  id: string,
  input: { amount: number; parent_payment_id?: string; reason: string },
) => command<Order>(token, `/admin/orders/${id}/refunds`, input)

export type ReturnDisposition = "sellable" | "damaged" | "rejected"

export type ReturnRecord = {
  id: string
  status: string
  items: Array<{ id: string; order_item_id: string; quantity: number; disposition?: ReturnDisposition }>
}

type ReturnRecordWire = {
  id: string
  Status: string
  items?: Array<{ id: string; OrderItemID: string; Quantity: number; Disposition?: ReturnDisposition }>
}

function normalizeReturn(record: ReturnRecordWire): ReturnRecord {
  return {
    id: record.id,
    status: record.Status,
    items: (record.items ?? []).map((item) => ({ id: item.id, order_item_id: item.OrderItemID, quantity: item.Quantity, disposition: item.Disposition })),
  }
}

export const requestOrderReturn = (
  token: string,
  id: string,
  input: { reason: string; items: Array<{ order_item_id: string; quantity: number }> },
) => command<ReturnRecordWire>(token, `/admin/orders/${id}/returns`, input).then(normalizeReturn)

export const inspectOrderReturn = (
  token: string,
  returnId: string,
  input: { items: Array<{ return_item_id: string; disposition: ReturnDisposition }> },
) => command<ReturnRecordWire>(token, `/admin/returns/${returnId}/inspect`, input).then(normalizeReturn)
