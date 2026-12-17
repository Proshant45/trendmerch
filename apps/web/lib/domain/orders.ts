import type { SelectedProductOption } from "@/lib/domain/catalog"

export const ORDER_TYPES = ["ready_stock", "preorder", "custom", "bulk", "manual"] as const
export type OrderType = (typeof ORDER_TYPES)[number]

export const PAYMENT_PLANS = [
  "cod_only",
  "full_prepaid",
  "advance_then_cod",
  "advance_then_manual",
  "manual_full",
] as const
export type PaymentPlan = (typeof PAYMENT_PLANS)[number]

export const ORDER_STATUSES = [
  "pending_confirmation",
  "confirmed",
  "processing",
  "production_pending",
  "in_production",
  "ready_to_ship",
  "shipped",
  "delivered",
  "completed",
  "cancelled",
  "returned",
  "partially_returned",
  "refunded",
] as const
export type OrderStatus = (typeof ORDER_STATUSES)[number]

export const PAYMENT_STATUSES = [
  "unpaid",
  "pending_verification",
  "advance_paid",
  "partially_paid",
  "paid",
  "cod_pending",
  "cod_collected",
  "cod_payout_pending",
  "cod_received",
  "rejected",
  "refunded",
  "partially_refunded",
] as const
export type PaymentStatus = (typeof PAYMENT_STATUSES)[number]

export const DELIVERY_STATUSES = [
  "not_ready",
  "ready_for_shipment",
  "shipped",
  "delivered",
  "delivery_failed",
  "returned",
] as const
export type DeliveryStatus = (typeof DELIVERY_STATUSES)[number]

export type CustomerProfile = {
  id: string
  name?: string
  phone_normalized: string
  email?: string
  default_district?: string
  default_area?: string
  default_address?: string
  failed_delivery_count: number
  successful_order_count: number
  notes?: string
  created_at: string
}

export type OrderItem = {
  id: string
  order_id: string
  product_id?: string
  variant_id?: string
  drop_id?: string
  product_name_snapshot: string
  variant_label_snapshot?: string
  option_values_snapshot?: SelectedProductOption[]
  /** Legacy snapshots retained for compatibility with existing order records. */
  tshirt_type_snapshot?: string
  size_snapshot?: string
  color_snapshot?: string
  unit_price: number
  quantity: number
  line_total: number
  fulfillment_type: "stock" | "preorder" | "custom" | "bulk"
  unit_shipping_weight_grams?: number
}

export type Order = {
  id: string
  order_number: string
  customer_id?: string
  customer_name: string
  customer_phone_raw: string
  customer_phone_normalized: string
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
  subtotal: number
  delivery_charge: number
  discount: number
  coupon_discount?: number
  coupon_shipping_discount?: number
  cancellation_pending?: boolean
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
  notes_customer?: string
  notes_admin?: string
  confirmed_at?: string
  cancelled_at?: string
  completed_at?: string
  created_at: string
  updated_at: string
  customer?: CustomerProfile
  items?: OrderItem[]
}

export function customerAmountDueNow(order: Pick<Order, "order_status" | "order_type" | "payment_status" | "amount_due" | "advance_required">) {
  if (order.order_status === "cancelled" || order.payment_status === "pending_verification") return 0
  if (order.order_type === "preorder" && order.order_status === "pending_confirmation" &&
      order.advance_required > 0 && ["unpaid", "rejected"].includes(order.payment_status)) {
    return order.advance_required
  }
  return order.amount_due
}

export function fulfillmentCapabilities(order: Order) {
  const stock = order.order_type === "ready_stock"
  const preorderReady = order.order_type === "preorder" && order.order_status === "ready_to_ship" &&
    (order.payment_plan === "advance_then_cod"
      ? preorderCapabilities(order).paymentVerified
      : order.amount_due === 0 && order.payment_status === "paid")
  return {
    canConfirm: order.order_type === "ready_stock" && order.order_status === "pending_confirmation",
    canCancel: stock && ["pending_confirmation", "confirmed"].includes(order.order_status) &&
      ["not_ready", "ready_for_shipment"].includes(order.delivery_status),
    canDispatch: ((stock && order.order_status === "confirmed") || preorderReady) && order.delivery_status === "ready_for_shipment",
    canDeliver: order.delivery_status === "shipped",
    canReturn: stock && ["shipped", "delivery_failed", "delivered", "returned"].includes(order.delivery_status),
  }
}

export function preorderCapabilities(order: Order) {
  const pending = !order.cancellation_pending && order.order_type === "preorder" && order.order_status === "pending_confirmation"
  const paidAmount = order.total - order.amount_due
  const paymentVerified =
    order.payment_status === "advance_paid" ||
    order.payment_status === "paid" ||
    (order.payment_status === "partially_paid" && paidAmount >= order.advance_required)

  return {
    paymentVerified,
    canConfirm: pending && paymentVerified,
    canApprove: pending && !paymentVerified,
    canCancel: pending,
  }
}

// Display Labels

export const orderTypeLabels: Record<OrderType, string> = {
  ready_stock: "Ready Stock",
  preorder: "Preorder Drop",
  custom: "Custom Request",
  bulk: "Bulk Order",
  manual: "Manual Entry",
}

export const paymentPlanLabels: Record<PaymentPlan, string> = {
  cod_only: "COD Only",
  full_prepaid: "Full Prepaid",
  advance_then_cod: "Advance + COD",
  advance_then_manual: "Advance + Manual Remaining",
  manual_full: "Manual Full Payment",
}

export const orderStatusLabels: Record<OrderStatus, string> = {
  pending_confirmation: "Pending Confirmation",
  confirmed: "Confirmed",
  processing: "Processing",
  production_pending: "Production Pending",
  in_production: "In Production",
  ready_to_ship: "Ready to Ship",
  shipped: "Shipped",
  delivered: "Delivered",
  completed: "Completed",
  cancelled: "Cancelled",
  returned: "Returned",
  partially_returned: "Partially Returned",
  refunded: "Refunded",
}

export const paymentStatusLabels: Record<PaymentStatus, string> = {
  unpaid: "Unpaid",
  pending_verification: "Pending Verification",
  advance_paid: "Advance Paid",
  partially_paid: "Partially Paid",
  paid: "Fully Paid",
  cod_pending: "COD Pending Collection",
  cod_collected: "COD Collected",
  cod_payout_pending: "COD Payout Pending",
  cod_received: "COD Payout Received",
  rejected: "Payment Rejected",
  refunded: "Refunded",
  partially_refunded: "Partially Refunded",
}

export const deliveryStatusLabels: Record<DeliveryStatus, string> = {
  not_ready: "Not Ready",
  ready_for_shipment: "Ready for Shipment",
  shipped: "Shipped",
  delivered: "Delivered",
  delivery_failed: "Delivery Failed",
  returned: "Returned to Warehouse",
}
