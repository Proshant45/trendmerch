"use server"

import { getCustomerToken, requireCustomerToken } from "@/lib/auth/customer-session"
import {
  cancelMyOrder, checkoutPreorder, checkoutReadyStock, getMyOrders,
  quotePreorder, quoteReadyStock, submitPaymentAttempt, updateCustomerProfile,
  trackOrderPublic, getGuestOrderDetails,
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
  return checkoutReadyStock(token, input, idempotencyKey)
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
export async function cancelMyOrderAction(orderId: string, reason: string, idempotencyKey: string) {
  return cancelMyOrder(await requireCustomerToken(), orderId, reason, idempotencyKey)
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
export async function getGuestOrderDetailsAction(orderId: string, viewToken?: string) {
  return getGuestOrderDetails(orderId, viewToken)
}
