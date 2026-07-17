"use server"

import { requireCustomerToken } from "@/lib/auth/customer-session"
import {
  cancelMyOrder, checkoutPreorder, checkoutReadyStock, getMyOrders,
  quotePreorder, quoteReadyStock, submitPaymentAttempt, updateCustomerProfile,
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
  return quoteReadyStock(await requireCustomerToken(), input)
}
export async function checkoutReadyStockAction(input: CustomerCheckoutInput, idempotencyKey: string) {
  return checkoutReadyStock(await requireCustomerToken(), input, idempotencyKey)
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
