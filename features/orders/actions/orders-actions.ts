"use server"

import { revalidatePath } from "next/cache"
import { redirect } from "next/navigation"
import { z } from "zod"
import { requireAdminToken } from "@/lib/auth/session"
import { ApiError } from "@/lib/api/client"
import {
  createOrder,
  updateOrder,
  updateOrderStatus,
  updateOrderPaymentStatus,
  confirmReadyStockOrder,
  confirmPreorder,
  approvePreorder,
  cancelReadyStockOrder,
  dispatchReadyStockOrder,
  deliverReadyStockOrder,
  failDelivery,
  retryDelivery,
  recordOrderPayment,
  recordOrderRefund,
  recordCODCollection,
  recordCourierPayout,
  requestOrderReturn,
  inspectOrderReturn,
  linkExchangeOrder,
  verifyPaymentAttempt,
  rejectPaymentAttempt,
  isPaymentRejectionReason,
  createCoupon,
  updateCoupon,
  type Coupon,
  type PaymentRejectionReason,
  type ReturnDisposition,
} from "@/lib/api/orders"
import type { OrdersFormState } from "../orders-form-state"
import {
  ORDER_TYPES,
  PAYMENT_PLANS,
  type OrderType,
  type PaymentPlan,
  type OrderStatus,
  type PaymentStatus,
} from "@/lib/domain/orders"
import { takaToPoisha } from "@/lib/format/money"

function apiMessage(error: unknown, fallback: string) {
  if (error instanceof ApiError) {
    return error.message
  }
  return fallback
}

const orderItemSchema = z.object({
  product_id: z.string().uuid("Invalid product ID."),
  variant_id: z.string().uuid("Invalid variant ID."),
  drop_id: z.string().uuid("Invalid drop ID.").optional().nullable(),
  quantity: z.number().int().min(1, "Quantity must be at least 1."),
})

const createOrderSchema = z.object({
  customer_name: z.string().trim().min(1, "Customer name is required."),
  customer_phone_raw: z.string().trim().min(1, "Customer phone number is required."),
  customer_email: z.string().trim().email("Invalid email address.").optional().or(z.literal("")),
  delivery_address: z.string().trim().min(1, "Delivery address is required."),
  district: z.string().trim().min(1, "District is required."),
  area: z.string().trim().min(1, "Area/Thana is required."),
  delivery_zone: z.enum(["inside_dhaka", "outside_dhaka"], { message: "Select a valid delivery zone." }),
  order_type: z.enum(ORDER_TYPES as unknown as [string, ...string[]], { message: "Invalid order type." }),
  delivery_charge: z.preprocess(
    (val) => (val === "" || val === null || val === undefined ? 0 : Number(val)),
    z.number().int().min(0, "Delivery charge must be non-negative."),
  ),
  discount: z.preprocess(
    (val) => (val === "" || val === null || val === undefined ? 0 : Number(val)),
    z.number().int().min(0, "Discount must be non-negative."),
  ),
  payment_plan: z.enum(PAYMENT_PLANS as unknown as [string, ...string[]], { message: "Invalid payment plan." }),
  primary_payment_method: z.string().trim().optional(),
  remaining_payment_method: z.string().trim().optional(),
  notes_customer: z.string().trim().optional(),
  notes_admin: z.string().trim().optional(),
  items_json: z.string().min(1, "At least one product item must be added."),
})

const updateOrderSchema = z.object({
  customer_name: z.string().trim().min(1, "Customer name is required.").optional(),
  customer_phone_raw: z.string().trim().min(1, "Customer phone number is required.").optional(),
  customer_email: z.string().trim().email("Invalid email address.").optional().or(z.literal("")),
  delivery_address: z.string().trim().min(1, "Delivery address is required.").optional(),
  district: z.string().trim().min(1, "District is required.").optional(),
  area: z.string().trim().min(1, "Area/Thana is required.").optional(),
  delivery_charge: z.preprocess(
    (val) => (val === "" || val === null || val === undefined ? 0 : Number(val)),
    z.number().int().min(0, "Delivery charge must be non-negative.").optional(),
  ),
  discount: z.preprocess(
    (val) => (val === "" || val === null || val === undefined ? 0 : Number(val)),
    z.number().int().min(0, "Discount must be non-negative.").optional(),
  ),
  primary_payment_method: z.string().trim().optional(),
  remaining_payment_method: z.string().trim().optional(),
  notes_customer: z.string().trim().optional(),
  notes_admin: z.string().trim().optional(),
})

export async function createOrderAction(
  _state: OrdersFormState,
  formData: FormData,
): Promise<OrdersFormState> {
  const parsed = createOrderSchema.safeParse({
    customer_name: formData.get("customer_name"),
    customer_phone_raw: formData.get("customer_phone_raw"),
    customer_email: formData.get("customer_email"),
    delivery_address: formData.get("delivery_address"),
    district: formData.get("district"),
    area: formData.get("area"),
    delivery_zone: formData.get("delivery_zone"),
    order_type: formData.get("order_type"),
    delivery_charge: formData.get("delivery_charge"),
    discount: formData.get("discount"),
    payment_plan: formData.get("payment_plan"),
    primary_payment_method: formData.get("primary_payment_method") || undefined,
    remaining_payment_method: formData.get("remaining_payment_method") || undefined,
    notes_customer: formData.get("notes_customer"),
    notes_admin: formData.get("notes_admin"),
    items_json: formData.get("items_json"),
  })

  if (!parsed.success) {
    return {
      message: "Check the highlighted fields.",
      fieldErrors: parsed.error.flatten().fieldErrors as Record<string, string[]>,
    }
  }

  // Parse items list from JSON
  let itemsList: z.infer<typeof orderItemSchema>[] = []
  try {
    const rawItems = JSON.parse(parsed.data.items_json)
    if (!Array.isArray(rawItems) || rawItems.length === 0) {
      return {
        message: "You must add at least one line item.",
        fieldErrors: { items_json: ["Items list cannot be empty."] },
      }
    }

    const itemParsed = z.array(orderItemSchema).safeParse(rawItems)
    if (!itemParsed.success) {
      return {
        message: "One or more added items are invalid.",
        fieldErrors: { items_json: ["Invalid product details, size, or quantity select."] },
      }
    }
    itemsList = itemParsed.data
  } catch {
    return {
      message: "Could not parse order items data.",
      fieldErrors: { items_json: ["Invalid items list format."] },
    }
  }

  const token = await requireAdminToken()
  let orderId = ""

  try {
    const order = await createOrder(token, {
      customer_name: parsed.data.customer_name,
      customer_phone_raw: parsed.data.customer_phone_raw,
      customer_email: parsed.data.customer_email || undefined,
      delivery_address: parsed.data.delivery_address,
      delivery_zone: parsed.data.delivery_zone,
      district: parsed.data.district,
      area: parsed.data.area,
      order_type: parsed.data.order_type as OrderType,
      delivery_charge: takaToPoisha(parsed.data.delivery_charge),
      discount: takaToPoisha(parsed.data.discount),
      payment_plan: parsed.data.payment_plan as PaymentPlan,
      primary_payment_method: parsed.data.primary_payment_method,
      remaining_payment_method: parsed.data.remaining_payment_method,
      notes_customer: parsed.data.notes_customer,
      notes_admin: parsed.data.notes_admin,
      items: itemsList.map((item) => ({
        product_id: item.product_id,
        variant_id: item.variant_id,
        drop_id: item.drop_id || undefined,
        quantity: item.quantity,
      })),
    })
    orderId = order.id
  } catch (error) {
    return {
      message: apiMessage(error, "Could not create order."),
    }
  }

  revalidatePath("/admin/orders")
  redirect(`/admin/orders/${orderId}`)
}

export async function updateOrderAction(
  orderId: string,
  _state: OrdersFormState,
  formData: FormData,
): Promise<OrdersFormState> {
  const parsed = updateOrderSchema.safeParse({
    customer_name: formData.get("customer_name") || undefined,
    customer_phone_raw: formData.get("customer_phone_raw") || undefined,
    customer_email: formData.get("customer_email") || undefined,
    delivery_address: formData.get("delivery_address") || undefined,
    district: formData.get("district") || undefined,
    area: formData.get("area") || undefined,
    delivery_charge: formData.get("delivery_charge") || undefined,
    discount: formData.get("discount") || undefined,
    primary_payment_method: formData.get("primary_payment_method") || undefined,
    remaining_payment_method: formData.get("remaining_payment_method") || undefined,
    notes_customer: formData.get("notes_customer") || undefined,
    notes_admin: formData.get("notes_admin") || undefined,
  })

  if (!parsed.success) {
    return {
      message: "Check the highlighted fields.",
      fieldErrors: parsed.error.flatten().fieldErrors as Record<string, string[]>,
    }
  }

  const token = await requireAdminToken()

  try {
    await updateOrder(token, orderId, {
      ...parsed.data,
      customer_email: parsed.data.customer_email || undefined,
      delivery_charge: parsed.data.delivery_charge === undefined ? undefined : takaToPoisha(parsed.data.delivery_charge),
      discount: parsed.data.discount === undefined ? undefined : takaToPoisha(parsed.data.discount),
    })
  } catch (error) {
    return {
      message: apiMessage(error, "Could not update order information."),
    }
  }

  revalidatePath(`/admin/orders/${orderId}`)
  return {
    message: "Order updated successfully.",
  }
}

export async function updateOrderStatusAction(
  orderId: string,
  status: OrderStatus,
): Promise<{ ok: boolean; message: string }> {
  const token = await requireAdminToken()

  try {
    await updateOrderStatus(token, orderId, status)
    revalidatePath(`/admin/orders/${orderId}`)
    revalidatePath("/admin/orders")
    return { ok: true, message: "Order status transitioned successfully." }
  } catch (error) {
    return { ok: false, message: apiMessage(error, "Could not update order status.") }
  }
}

export async function updateOrderPaymentStatusAction(
  orderId: string,
  status: PaymentStatus,
): Promise<{ ok: boolean; message: string }> {
  const token = await requireAdminToken()

  try {
    await updateOrderPaymentStatus(token, orderId, status)
    revalidatePath(`/admin/orders/${orderId}`)
    revalidatePath("/admin/orders")
    return { ok: true, message: "Payment status transitioned successfully." }
  } catch (error) {
    return { ok: false, message: apiMessage(error, "Could not update payment status.") }
  }
}

export type OrderCommand = "confirm" | "cancel" | "dispatch" | "deliver" | "delivery_failed" | "delivery_retry"

export async function runOrderCommandAction(orderId: string, command: OrderCommand, reason?: string) {
  try {
    const token = await requireAdminToken()
    if (command === "confirm") await confirmReadyStockOrder(token, orderId)
    if (command === "cancel") await cancelReadyStockOrder(token, orderId, reason?.trim() || "customer_request")
    if (command === "dispatch") await dispatchReadyStockOrder(token, orderId)
    if (command === "deliver") await deliverReadyStockOrder(token, orderId)
    if (command === "delivery_failed") await failDelivery(token, orderId, reason?.trim() || "delivery_failed")
    if (command === "delivery_retry") await retryDelivery(token, orderId)
    revalidatePath(`/admin/orders/${orderId}`)
    revalidatePath("/admin/orders")
    return { ok: true as const, message: `Order ${command} command completed.` }
  } catch (error) {
    return { ok: false as const, message: apiMessage(error, `Could not ${command} order.`) }
  }
}

export async function confirmPreorderAction(orderId: string) {
  try {
    const token = await requireAdminToken()
    await confirmPreorder(token, orderId)
    revalidatePath(`/admin/orders/${orderId}`)
    revalidatePath("/admin/orders")
    revalidatePath("/admin/preorders")
    return { ok: true as const, message: "Preorder confirmed." }
  } catch (error) {
    return { ok: false as const, message: apiMessage(error, "Could not confirm preorder.") }
  }
}

export async function approvePreorderAction(orderId: string, reason: string) {
  if (!reason.trim()) return { ok: false as const, message: "An approval reason is required." }
  try {
    const token = await requireAdminToken()
    await approvePreorder(token, orderId, reason.trim())
    revalidatePath(`/admin/orders/${orderId}`)
    revalidatePath("/admin/orders")
    revalidatePath("/admin/preorders")
    return { ok: true as const, message: "Preorder approved for production." }
  } catch (error) {
    return { ok: false as const, message: apiMessage(error, "Could not approve preorder.") }
  }
}

export async function recordPaymentAction(orderId: string, input: unknown) {
  const parsed = z.object({ amount: z.coerce.number().int().positive(), method: z.string().trim().min(1), external_reference: z.string().trim().optional() }).safeParse(input)
  if (!parsed.success) return { ok: false as const, message: "Enter a valid payment." }
  try {
    const token = await requireAdminToken()
    await recordOrderPayment(token, orderId, { ...parsed.data, amount: takaToPoisha(parsed.data.amount) })
    revalidatePath(`/admin/orders/${orderId}`)
    revalidatePath("/admin/orders")
    return { ok: true as const, message: "Payment recorded." }
  } catch (error) {
    return { ok: false as const, message: apiMessage(error, "Could not record payment.") }
  }
}

export async function recordRefundAction(orderId: string, input: unknown) {
  const parsed = z.object({ amount: z.coerce.number().int().positive(), parent_payment_id: z.string().trim().optional(), reason: z.string().trim().min(1), policy: z.enum(["return", "cancellation", "correction"]).optional(), include_delivery_charge: z.boolean().optional(), delivery_charge_override_reason: z.string().trim().optional() }).safeParse(input)
  if (!parsed.success) return { ok: false as const, message: "Enter a valid refund and reason." }
  try {
    const token = await requireAdminToken()
    await recordOrderRefund(token, orderId, { ...parsed.data, amount: takaToPoisha(parsed.data.amount) })
    revalidatePath(`/admin/orders/${orderId}`)
    revalidatePath("/admin/orders")
    return { ok: true as const, message: "Refund recorded." }
  } catch (error) {
    return { ok: false as const, message: apiMessage(error, "Could not record refund.") }
  }
}

export async function recordCODCollectionAction(orderId: string, input: unknown) {
  const parsed = z.object({ amount: z.coerce.number().positive(), external_reference: z.string().trim().optional() }).safeParse(input)
  if (!parsed.success) return { ok: false as const, message: "Enter the COD amount collected." }
  try {
    const token = await requireAdminToken()
    await recordCODCollection(token, orderId, { ...parsed.data, amount: takaToPoisha(parsed.data.amount) })
    revalidatePath(`/admin/orders/${orderId}`)
    revalidatePath("/admin/orders")
    return { ok: true as const, message: "COD collection recorded and customer receipt issued." }
  } catch (error) {
    return { ok: false as const, message: apiMessage(error, "Could not record COD collection.") }
  }
}

export async function recordCourierPayoutAction(orderId: string, externalReference: string) {
  try {
    const token = await requireAdminToken()
    await recordCourierPayout(token, orderId, { external_reference: externalReference.trim() || undefined })
    revalidatePath(`/admin/orders/${orderId}`)
    revalidatePath("/admin/orders")
    return { ok: true as const, message: "Courier payout recorded." }
  } catch (error) {
    return { ok: false as const, message: apiMessage(error, "Could not record courier payout.") }
  }
}

export async function linkExchangeAction(returnId: string, replacementOrderId: string) {
  const parsed = z.string().uuid().safeParse(replacementOrderId)
  if (!parsed.success) return { ok: false as const, message: "Enter a valid replacement order ID." }
  try {
    const token = await requireAdminToken()
    const result = await linkExchangeOrder(token, returnId, parsed.data)
    revalidatePath("/admin/orders")
    return { ok: true as const, message: "Replacement order linked.", result }
  } catch (error) {
    return { ok: false as const, message: apiMessage(error, "Could not link replacement order.") }
  }
}

export async function requestReturnAction(orderId: string, input: unknown) {
  const parsed = z.object({ reason: z.string().trim().min(1), items: z.array(z.object({ order_item_id: z.string().uuid(), quantity: z.coerce.number().int().positive() })).min(1) }).safeParse(input)
  if (!parsed.success) return { ok: false as const, message: "Select at least one return quantity and add a reason." }
  try {
    const token = await requireAdminToken()
    const result = await requestOrderReturn(token, orderId, parsed.data)
    revalidatePath(`/admin/orders/${orderId}`)
    return { ok: true as const, message: "Return requested.", result }
  } catch (error) {
    return { ok: false as const, message: apiMessage(error, "Could not request return.") }
  }
}

export async function inspectReturnAction(returnId: string, input: unknown) {
  const parsed = z.object({ items: z.array(z.object({
    return_item_id: z.string().uuid(),
    disposition: z.enum(["sellable", "damaged", "rejected"]),
  })).min(1) }).safeParse(input)
  if (!parsed.success) return { ok: false as const, message: "Choose a disposition for every returned item." }
  try {
    const token = await requireAdminToken()
    const result = await inspectOrderReturn(token, returnId, { items: parsed.data.items as Array<{ return_item_id: string; disposition: ReturnDisposition }> })
    revalidatePath("/admin/orders")
    return { ok: true as const, message: "Return inspected and inventory updated.", result }
  } catch (error) {
    return { ok: false as const, message: apiMessage(error, "Could not inspect return.") }
  }
}

export async function verifyPaymentAttemptAction(attemptId: string) {
  try {
    const token = await requireAdminToken()
    const result = await verifyPaymentAttempt(token, attemptId, `payment-attempt:verify:${attemptId}`)
    revalidatePath("/admin/payments")
    revalidatePath("/admin/orders")
    return { ok: true as const, message: "Payment verified.", result }
  } catch (error) {
    return { ok: false as const, message: apiMessage(error, "Could not verify payment.") }
  }
}

export async function rejectPaymentAttemptAction(
  attemptId: string,
  reason: string,
  note: string,
) {
  const trimmedReason = reason.trim()
  const trimmedNote = note.trim()
  if (!trimmedReason) return { ok: false as const, message: "A rejection reason is required." }
  if (!isPaymentRejectionReason(trimmedReason)) {
    return { ok: false as const, message: "That rejection reason is not allowed." }
  }
  if (trimmedNote.length > 500) {
    return { ok: false as const, message: "Rejection note must be 500 characters or fewer." }
  }
  try {
    const token = await requireAdminToken()
    const result = await rejectPaymentAttempt(
      token,
      attemptId,
      trimmedReason as PaymentRejectionReason,
      trimmedNote,
      `payment-attempt:reject:${attemptId}`,
    )
    revalidatePath("/admin/payments")
    revalidatePath("/admin/orders")
    return { ok: true as const, message: "Payment rejected.", result }
  } catch (error) {
    return { ok: false as const, message: apiMessage(error, "Could not reject payment.") }
  }
}

export async function createCouponAction(input: Omit<Coupon, "id">) {
  try {
    const token = await requireAdminToken()
    const result = await createCoupon(token, input)
    revalidatePath("/admin/coupons")
    return { ok: true as const, message: "Coupon created.", result }
  } catch (error) {
    return { ok: false as const, message: apiMessage(error, "Could not create coupon.") }
  }
}

export async function updateCouponAction(id: string, input: Omit<Coupon, "id">) {
  try {
    const token = await requireAdminToken()
    const result = await updateCoupon(token, id, input)
    revalidatePath("/admin/coupons")
    return { ok: true as const, message: "Coupon updated.", result }
  } catch (error) {
    return { ok: false as const, message: apiMessage(error, "Could not update coupon.") }
  }
}
