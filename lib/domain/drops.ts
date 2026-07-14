export const DROP_STATUSES = [
  "draft",
  "scheduled",
  "live",
  "closing_soon",
  "closed",
  "production_pending",
  "in_production",
  "fulfilled",
  "archived",
  "cancelled",
] as const
export type DropStatus = (typeof DROP_STATUSES)[number]

export const PAYMENT_RULES = [
  "full_payment",
  "advance_required",
  "cod_remaining_allowed",
] as const
export type PaymentRule = (typeof PAYMENT_RULES)[number]

export type Drop = {
  id: string
  code: string
  name: string
  slug: string
  theme?: string
  description?: string
  status: DropStatus
  starts_at?: string | null
  closes_at?: string | null
  estimated_production_start?: string | null
  estimated_delivery_start?: string | null
  estimated_delivery_end?: string | null
  payment_rule: PaymentRule
  advance_amount?: number | null
  minimum_order_threshold?: number | null
  social_post_url?: string
  created_at: string
  updated_at: string
}

export type DropProduct = {
  id: string
  drop_id: string
  product_id: string
  product_name: string
  product_slug: string
  base_price: number
  sort_order: number
  featured: boolean
  drop_price?: number | null
  production_minimum?: number | null
  variants: DropVariant[]
  created_at: string
}

export type DropVariant = {
  id: string
  drop_product_id: string
  variant_id: string
  sku: string
  preorder_price: number
  required_advance: number
  created_at: string
  updated_at: string
}

export type DropDetail = Drop & {
  products: DropProduct[]
}

export const dropStatusLabels: Record<DropStatus, string> = {
  draft: "Draft",
  scheduled: "Scheduled",
  live: "Live",
  closing_soon: "Closing Soon",
  closed: "Closed",
  production_pending: "Production Pending",
  in_production: "In Production",
  fulfilled: "Fulfilled",
  archived: "Archived",
  cancelled: "Cancelled",
}

export const paymentRuleLabels: Record<PaymentRule, string> = {
  full_payment: "Full Payment",
  advance_required: "Advance Required",
  cod_remaining_allowed: "COD + Remaining Allowed",
}

// Allowed forward transitions from each status.
export const allowedTransitions: Record<DropStatus, DropStatus[]> = {
  draft: ["scheduled", "live", "cancelled"],
  scheduled: ["live", "cancelled"],
  live: ["closing_soon", "closed", "cancelled"],
  closing_soon: ["closed", "cancelled"],
  closed: ["production_pending", "cancelled"],
  production_pending: ["in_production", "cancelled"],
  in_production: ["fulfilled"],
  fulfilled: ["archived"],
  archived: [],
  cancelled: [],
}

export const terminalStatuses: DropStatus[] = ["archived", "cancelled"]

export const dropLifecycleStatuses: DropStatus[] = [
  "draft",
  "scheduled",
  "live",
  "closing_soon",
  "closed",
  "production_pending",
  "in_production",
  "fulfilled",
  "archived",
]

export const dropTransitionLabels: Partial<Record<DropStatus, string>> = {
  scheduled: "Schedule drop",
  live: "Open preorders",
  closing_soon: "Mark closing soon",
  closed: "Close preorders",
  production_pending: "Prepare production",
  in_production: "Start production",
  fulfilled: "Mark fulfilled",
  archived: "Archive drop",
  cancelled: "Cancel drop",
}

export const dropNextActionLabels: Record<DropStatus, string> = {
  draft: "Complete setup and schedule",
  scheduled: "Open preorders at launch",
  live: "Monitor paid demand",
  closing_soon: "Close the order window",
  closed: "Lock paid production quantities",
  production_pending: "Send the run to production",
  in_production: "Track completion and fulfilment",
  fulfilled: "Archive when reconciliation is complete",
  archived: "No further action",
  cancelled: "No further action",
}

export function isDropModifiable(status: DropStatus) {
  return !terminalStatuses.includes(status)
}

export function canAddRemoveProducts(status: DropStatus) {
  return status === "draft" || status === "scheduled"
}

export function canEditDropProduct(status: DropStatus) {
  return status === "draft" || status === "scheduled"
}
