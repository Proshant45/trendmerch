import { apiEndpoint, apiFetch, parseApiResponse } from "@/lib/api/client"
import type { CustomerUser } from "@/lib/auth/customer-session"
import type { Order } from "@/lib/domain/orders"
import type {
  DeliveryStatus,
  OrderStatus,
  OrderType,
  PaymentPlan,
  PaymentStatus,
} from "@/lib/domain/orders"
import type { SelectedProductOption } from "@/lib/domain/catalog"

export type CustomerAuthResponse = {
  token: string
  expires_at: string
  customer: CustomerUser
}

export type AuthChallengeResponse = {
  challenge_id: string
  expires_at: string
  resend_available_at: string
}

export type CustomerAuthCapabilities = {
  email_password_enabled: boolean
  phone_otp_enabled: boolean
}

export async function getCustomerAuthCapabilities() {
  return apiFetch<CustomerAuthCapabilities>("/auth/customer/capabilities", {
    cache: "no-store",
  })
}

export type ResetRequestResponse = {
  message: string
  expires_at: string
  resend_available_at: string
}

function responseCookie(response: Response, name: string) {
  const headers = response.headers as Headers & { getSetCookie?: () => string[] }
  const values = headers.getSetCookie?.() ?? [response.headers.get("set-cookie") ?? ""]
  for (const value of values) {
    const match = value.match(new RegExp(`(?:^|,\\s*)${name}=([^;]*)`))
    if (match) return decodeURIComponent(match[1])
  }
  return null
}

async function authFetchWithCookie<T>(
  path: string,
  body: unknown,
  cookieName: string
) {
  const response = await fetch(apiEndpoint(path), {
    method: "POST",
    cache: "no-store",
    headers: { Accept: "application/json", "Content-Type": "application/json" },
    body: JSON.stringify(body),
  })
  const cookie = responseCookie(response, cookieName)
  const data = await parseApiResponse<T>(response)
  return { data, cookie }
}

export type UpdateProfileInput = {
  name?: string
  default_district?: string
  default_area?: string
  default_address?: string
}

export type MyOrdersResponse = {
  total: number
  page: number
  limit: number
  data: Order[]
}

export async function requestOTP(phone: string) {
  return apiFetch<{ message: string }>("/auth/customer/request-otp", {
    method: "POST",
    body: JSON.stringify({ phone }),
  })
}

export async function verifyOTP(phone: string, otp: string) {
  return apiFetch<CustomerAuthResponse>("/auth/customer/verify-otp", {
    method: "POST",
    body: JSON.stringify({ phone, otp }),
  })
}

export async function registerCustomer(input: {
  name: string
  email: string
  phone: string
  password: string
}) {
  return apiFetch<AuthChallengeResponse>("/auth/customer/register", {
    method: "POST",
    body: JSON.stringify(input),
  })
}

export async function verifyCustomerRegistration(challengeId: string, otp: string) {
  return apiFetch<CustomerAuthResponse>("/auth/customer/register/verify", {
    method: "POST",
    body: JSON.stringify({ challenge_id: challengeId, otp }),
  })
}

export async function resendCustomerRegistration(challengeId: string) {
  return apiFetch<AuthChallengeResponse>("/auth/customer/register/resend", {
    method: "POST",
    body: JSON.stringify({ challenge_id: challengeId }),
  })
}

export async function loginCustomer(input: {
  email: string
  password: string
  remember_me: boolean
}) {
  return apiFetch<CustomerAuthResponse>("/auth/customer/login", {
    method: "POST",
    body: JSON.stringify(input),
  })
}

export async function requestCustomerPasswordReset(email: string) {
  return authFetchWithCookie<ResetRequestResponse>(
    "/auth/customer/password-reset/request",
    { email },
    "trendmerch_reset_challenge"
  )
}

export async function verifyCustomerPasswordReset(challengeId: string, otp: string) {
  return authFetchWithCookie<{ expires_at: string }>(
    "/auth/customer/password-reset/verify",
    { challenge_id: challengeId, otp },
    "trendmerch_reset_token"
  )
}

export async function completeCustomerPasswordReset(resetToken: string, password: string) {
  return apiFetch<CustomerAuthResponse>("/auth/customer/password-reset/complete", {
    method: "POST",
    body: JSON.stringify({ reset_token: resetToken, password }),
  })
}

export async function updateCustomerProfile(token: string, input: UpdateProfileInput) {
  return apiFetch<CustomerUser>("/customer/me", {
    method: "PUT",
    token,
    body: JSON.stringify(input),
  })
}

export async function getMyOrders(token: string, page = 1, limit = 20) {
  return apiFetch<MyOrdersResponse>("/customer/me/orders", {
    token,
    query: {
      page: page.toString(),
      limit: limit.toString(),
    },
  })
}

export type CustomerCheckoutInput = {
  customer_name: string
  customer_phone_raw: string
  customer_email?: string
  delivery_address: string
  district: string
  area?: string
  delivery_zone: string
  source_platform?: string
  source_ref?: string
  utm_source?: string
  utm_medium?: string
  utm_campaign?: string
  notes_customer?: string
  coupon_code?: string
  payment?: {
    method: "bkash_manual" | "nagad_manual"
    amount: number
    sender_phone: string
    external_reference: string
    replaces_attempt_id?: string
  }
  items: { variant_id: string; quantity: number }[]
}

export type CustomerCheckoutResponse = {
  order_id: string
  order_number: string
  order_status: string
  payment_status: string
  delivery_status: string
  total: number
  amount_due: number
  customer_phone: string
  delivery_address: string
  district: string
  area?: string
  delivery_zone: string
  delivery_charge: number
  subtotal: number
  discount: number
  coupon_code?: string
  coupon_type?: string
  coupon_discount: number
  coupon_shipping_discount: number
  view_token?: string
  items: {
    product_name: string
    variant_label?: string
    option_values?: SelectedProductOption[]
    /** Legacy checkout fields retained until the backend response migration lands. */
    tshirt_type?: string
    size?: string
    color?: string
    unit_price: number
    quantity: number
    line_total: number
  }[]
  message: string
}

export async function checkoutReadyStock(token?: string | null, input?: CustomerCheckoutInput, idempotencyKey?: string) {
  if (!input) throw new Error("Checkout input is required")
  return apiFetch<CustomerCheckoutResponse>("/checkout/ready-stock", {
    method: "POST",
    token: token ?? undefined,
    headers: idempotencyKey ? { "Idempotency-Key": idempotencyKey } : undefined,
    body: JSON.stringify(input),
  })
}

export type CustomerPreorderCheckoutInput = {
  customer_phone_raw?: string
  customer_name: string
  customer_email?: string
  delivery_address: string
  district: string
  area?: string
  delivery_zone: string
  primary_payment_method: "bkash_manual" | "nagad_manual"
  notes_customer?: string
  coupon_code?: string
  items: Array<{
    product_id: string
    variant_id: string
    drop_id: string
    quantity: number
  }>
}

export async function checkoutPreorder(
  token: string,
  input: CustomerPreorderCheckoutInput,
  idempotencyKey: string,
) {
  return apiFetch<Order>("/checkout/preorder", {
    method: "POST",
    token,
    headers: { "Idempotency-Key": idempotencyKey },
    body: JSON.stringify(input),
  })
}

export type PreorderQuoteResponse = {
  items: Array<{
    product_id?: string
    variant_id?: string
    product_name_snapshot: string
    variant_label_snapshot?: string
    unit_price: number
    quantity: number
    line_total: number
    required_advance_snapshot: number
  }>
  subtotal: number
  delivery_charge: number
  discount: number
  coupon_code?: string
  coupon_type?: string
  coupon_discount: number
  coupon_shipping_discount: number
  rounding_adjustment: number
  total: number
  required_advance: number
  amount_due_now: number
  payment_rule: "full_payment" | "advance_required" | "cod_remaining_allowed"
  drop_id: string
  drop_code: string
  drop_name: string
  drop_slug: string
  closes_at?: string
  estimated_production_start?: string
  estimated_delivery_start?: string
  estimated_delivery_end?: string
  expires_at: string
}

export function quotePreorder(token: string, input: CustomerPreorderCheckoutInput) {
  return apiFetch<PreorderQuoteResponse>("/checkout/preorder/quote", {
    method: "POST",
    token,
    body: JSON.stringify(input),
  })
}

export type ReadyStockQuoteInput = {
  delivery_zone: string
  coupon_code?: string
  items: { variant_id: string; quantity: number }[]
}

export type ReadyStockQuoteResponse = {
  items: Array<{
    variant_id: string
    product_id: string
    product_name: string
    variant_label?: string
    unit_price: number
    quantity: number
    line_total: number
    available_stock: number
  }>
  subtotal: number
  delivery_charge: number
  discount: number
  coupon_code?: string
  coupon_type?: string
  coupon_discount: number
  coupon_shipping_discount: number
  rounding_adjustment: number
  total: number
  amount_due: number
  expires_at: string
}

export async function quoteReadyStock(token?: string | null, input?: ReadyStockQuoteInput) {
  if (!input) throw new Error("Quote input is required")
  return apiFetch<ReadyStockQuoteResponse>("/checkout/ready-stock/quote", {
    method: "POST",
    token: token ?? undefined,
    body: JSON.stringify(input),
  })
}

export async function getMyOrder(token: string, id: string) {
  return apiFetch<CustomerOrderDetail>(`/customer/me/orders/${id}`, { token })
}

export type PublicOrderTrackingItem = {
  product_name: string
  variant_label?: string
  unit_price: number
  quantity: number
  line_total: number
}

export type PublicOrderTrackingTimeline = {
  status: string
  label: string
  description: string
  timestamp?: string
  completed: boolean
  current: boolean
}

export type PublicOrderTrackingResponse = {
  order_number: string
  order_type: OrderType
  order_status: OrderStatus
  payment_status: PaymentStatus
  delivery_status: DeliveryStatus
  created_at: string
  updated_at: string
  subtotal: number
  delivery_charge: number
  discount: number
  total: number
  amount_due: number
  advance_required: number
  payment_plan: PaymentPlan
  primary_payment_method?: string
  delivery_zone: string
  district?: string
  area?: string
  delivery_address: string
  customer_name?: string
  customer_phone_masked?: string
  items: PublicOrderTrackingItem[]
  timeline: PublicOrderTrackingTimeline[]
}

export async function trackOrderPublic(orderNumber: string, phone: string) {
  return apiFetch<PublicOrderTrackingResponse>("/orders/track", {
    query: {
      order_number: orderNumber.trim(),
      phone: phone.trim(),
    },
  })
}

export async function getGuestOrderDetails(orderId: string, viewToken: string) {
  return apiFetch<CustomerOrderDetail>(`/orders/view/${orderId}`, {
    token: viewToken,
  })
}

export type CustomerPaymentAttempt = { id: string; order_id: string; method: string; amount: number; status: string; external_reference?: string; rejection_reason?: string; rejection_note?: string; replaces_attempt_id?: string; correction_deadline?: string; created_at: string }
export async function listMyPaymentAttempts(token: string, orderId: string) {
  const response = await apiFetch<{ data: CustomerPaymentAttempt[] }>(`/customer/me/orders/${orderId}/payment-attempts`, { token })
  return response.data
}
export type CustomerSubstitution = { id: string; production_allocation_id: string; replacement_variant_id?: string; decision: "pending" | "accepted" | "wait_replacement" | "cancelled"; reason?: string; quantity: number; price_adjustment: number; deadline: string; decided_at?: string }
export async function listMyProductionSubstitutions(token: string, orderId: string) {
  const response = await apiFetch<{ data: CustomerSubstitution[] }>(`/customer/me/orders/${orderId}/production-substitutions`, { token })
  return response.data
}
export async function decideMyProductionSubstitution(token: string, id: string, decision: "accepted" | "wait_replacement" | "cancelled", reason: string) {
  return apiFetch<CustomerSubstitution>(`/customer/me/production-substitutions/${id}/decision`, { method: "POST", token, headers: { "Idempotency-Key": crypto.randomUUID() }, body: JSON.stringify({ decision, reason }) })
}

export type CustomerOrderDetail = {
  cancellation_pending?: boolean
  id: string
  order_number: string
  order_type: OrderType
  subtotal: number
  delivery_charge: number
  discount: number
  coupon_code?: string
  coupon_type?: string
  coupon_discount: number
  coupon_shipping_discount: number
  rounding_adjustment: number
  total: number
  advance_required: number
  amount_due: number
  payment_plan: PaymentPlan
  primary_payment_method?: string
  remaining_payment_method?: string
  payment_status: PaymentStatus
  order_status: OrderStatus
  delivery_status: DeliveryStatus
  delivery_address: string
  district?: string
  area?: string
  delivery_zone: string
  created_at: string
  updated_at: string
  items: Array<{
    product_name: string
    variant_label?: string
    tshirt_type?: string
    size?: string
    color?: string
    unit_price: number
    quantity: number
    line_total: number
  }>
}

export async function submitPaymentAttempt(token: string, orderId: string, input: CustomerCheckoutInput["payment"], idempotencyKey: string) {
  return apiFetch<{ id: string; order_id: string; method: string; amount: number; status: string; external_reference?: string; rejection_reason?: string }>(`/customer/me/orders/${orderId}/payment-attempts`, {
    method: "POST",
    token,
    headers: { "Idempotency-Key": idempotencyKey },
    body: JSON.stringify(input),
  })
}

export async function cancelMyOrder(token: string, orderId: string, reason: string, idempotencyKey: string) {
  return apiFetch<CustomerOrderDetail>(`/customer/me/orders/${orderId}/cancel`, {
    method: "POST",
    token,
    headers: { "Idempotency-Key": idempotencyKey },
    body: JSON.stringify({ reason }),
  })
}
