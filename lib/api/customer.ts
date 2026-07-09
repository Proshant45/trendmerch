import { apiFetch } from "@/lib/api/client"
import type { CustomerUser } from "@/lib/auth/customer-session"
import type { Order } from "@/lib/domain/orders"

export type CustomerAuthResponse = {
  token: string
  customer: CustomerUser
}

export type UpdateProfileInput = {
  name?: string
  email?: string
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
  items: { variant_id: string; quantity: number }[]
}

export type CustomerCheckoutResponse = {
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
  items: {
    product_name: string
    variant_label?: string
    tshirt_type?: string
    size?: string
    color?: string
    unit_price: number
    quantity: number
    line_total: number
  }[]
  message: string
}

export async function checkoutReadyStock(token: string, input: CustomerCheckoutInput) {
  return apiFetch<CustomerCheckoutResponse>("/checkout/ready-stock", {
    method: "POST",
    token,
    body: JSON.stringify(input),
  })
}
