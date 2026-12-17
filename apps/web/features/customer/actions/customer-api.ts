"use server"

import { getCustomerToken, requireCustomerToken, setAuthFlowCookie } from "@/lib/auth/customer-session"
import {
  checkoutPreorder, checkoutReadyStock, getMyOrders,
  quotePreorder, quoteReadyStock, submitPaymentAttempt, updateCustomerProfile,
  trackOrderPublic,
  type CustomerCheckoutInput, type CustomerPreorderCheckoutInput,
  type ReadyStockQuoteInput, type UpdateProfileInput,
} from "@/lib/api/customer"
import { submitProductReview, submitServiceReview, type CreateReviewInput } from "@/lib/api/reviews"

export async function updateCustomerProfileAction(input: UpdateProfileInput) {
  return updateCustomerProfile(await requireCustomerToken(), input)
}
export async function getMyOrdersAction(page = 1, limit = 20) {
  return getMyOrders(await requireCustomerToken(), page, limit)
}
export async function quoteReadyStockAction(input: ReadyStockQuoteInput) {
  const token = await getCustomerToken()
  return quoteReadyStock(token, input)
}
export async function checkoutReadyStockAction(input: CustomerCheckoutInput, idempotencyKey: string) {
  const token = await getCustomerToken()
  const { view_token, ...order } = await checkoutReadyStock(token, input, idempotencyKey)
  if (!token && view_token) {
    await setAuthFlowCookie(`tm_guest_${order.order_id}`, view_token, 3600)
  }
  return order
}
export async function quotePreorderAction(input: CustomerPreorderCheckoutInput) {
  return quotePreorder(await requireCustomerToken(), input)
}
export async function checkoutPreorderAction(input: CustomerPreorderCheckoutInput, idempotencyKey: string) {
  return checkoutPreorder(await requireCustomerToken(), input, idempotencyKey)
}
export async function submitPaymentAttemptAction(orderId: string, input: CustomerCheckoutInput["payment"], idempotencyKey: string) {
  return submitPaymentAttempt(await requireCustomerToken(), orderId, input, idempotencyKey)
}
export async function submitServiceReviewAction(input: CreateReviewInput) {
  return submitServiceReview(await requireCustomerToken(), input)
}
export async function submitProductReviewAction(productId: string, input: CreateReviewInput) {
  return submitProductReview(await requireCustomerToken(), productId, input)
}
export async function trackOrderPublicAction(orderNumber: string, phone: string) {
  return trackOrderPublic(orderNumber, phone)
}
