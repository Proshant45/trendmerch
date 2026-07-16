export const DROP_STATUSES = [
  "draft",
  "scheduled",
  "live",
  "closed",
  "production_pending",
  "in_production",
  "production_complete",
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
  correction_window_minutes: number
  active_terms_version: number
  advance_amount?: number | null
  minimum_order_threshold?: number | null
  social_post_url?: string
  scheduled_at?: string | null
  activated_at?: string | null
  closed_at?: string | null
  finalized_at?: string | null
  production_completed_at?: string | null
  cancelled_at?: string | null
  archived_at?: string | null
  legacy_lifecycle: boolean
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
  closed: "Closed",
  production_pending: "Production Pending",
  in_production: "In Production",
  production_complete: "Production Complete",
  archived: "Archived",
  cancelled: "Cancelled",
}

export const paymentRuleLabels: Record<PaymentRule, string> = {
  full_payment: "Full Payment",
  advance_required: "Advance Required",
  cod_remaining_allowed: "COD + Remaining Allowed",
}

export const terminalStatuses: DropStatus[] = ["archived", "cancelled"]

export const dropLifecycleStatuses: DropStatus[] = [
  "draft",
  "scheduled",
  "live",
  "closed",
  "production_pending",
  "in_production",
  "production_complete",
  "archived",
]

export const dropNextActionLabels: Record<DropStatus, string> = {
  draft: "Complete setup and schedule",
  scheduled: "Open preorders at launch",
  live: "Monitor paid demand",
  closed: "Lock paid production quantities",
  production_pending: "Send the run to production",
  in_production: "Track completion and fulfilment",
  production_complete: "Archive when reconciliation is complete",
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
