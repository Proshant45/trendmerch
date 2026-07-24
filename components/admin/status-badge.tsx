import {
  type CategoryStatus,
  categoryStatusLabels,
  type ProductStatus,
  productStatusLabels,
} from "@/lib/domain/catalog"
import {
  staffRoleLabels,
  type StaffRole,
  type UserStatus,
  userStatusLabels,
} from "@/lib/domain/users"
import { cn } from "@/lib/utils"

type BadgeTone = "green" | "red" | "blue" | "gray" | "amber"

const toneClasses: Record<BadgeTone, string> = {
  green: "border-emerald-200/80 bg-emerald-50/80 text-emerald-800 dark:border-emerald-900/50 dark:bg-emerald-950/40 dark:text-emerald-300",
  red: "border-destructive/30 bg-destructive/10 text-destructive dark:border-destructive/40 dark:bg-destructive/15",
  blue: "border-brand-accent/30 bg-trust-surface text-trust-foreground dark:border-brand-accent/40 dark:bg-brand-accent/10 dark:text-sky-300",
  gray: "border-border bg-muted/60 text-muted-foreground",
  amber: "border-amber-200/80 bg-amber-50/80 text-amber-800 dark:border-amber-900/50 dark:bg-amber-950/40 dark:text-amber-300",
}

export function StatusBadge({
  label,
  tone = "gray",
}: {
  label: string
  tone?: BadgeTone
}) {
  return (
    <span className={cn("inline-flex items-center font-mono text-[9.5px] font-bold uppercase tracking-wider px-2 py-0.5 rounded-md border", toneClasses[tone])}>
      {label}
    </span>
  )
}

export function UserStatusBadge({ status }: { status: UserStatus }) {
  return (
    <StatusBadge
      label={userStatusLabels[status]}
      tone={status === "active" ? "green" : "gray"}
    />
  )
}

export function StaffRoleBadge({ role }: { role: StaffRole }) {
  return (
    <StatusBadge
      label={staffRoleLabels[role]}
      tone={role === "admin" ? "blue" : "amber"}
    />
  )
}

export function CategoryStatusBadge({ status }: { status: CategoryStatus }) {
  return (
    <StatusBadge
      label={categoryStatusLabels[status]}
      tone={status === "active" ? "green" : "gray"}
    />
  )
}

export function ProductStatusBadge({ status }: { status: ProductStatus }) {
  const toneMap: Record<ProductStatus, BadgeTone> = {
    draft: "gray",
    active: "green",
    paused: "amber",
    archived: "red",
  }
  return (
    <StatusBadge
      label={productStatusLabels[status]}
      tone={toneMap[status]}
    />
  )
}

import { type DropStatus, dropStatusLabels } from "@/lib/domain/drops"

export function DropStatusBadge({ status }: { status: DropStatus }) {
  const toneMap: Record<DropStatus, BadgeTone> = {
    draft: "gray",
    scheduled: "blue",
    live: "green",
    closed: "red",
    production_pending: "blue",
    in_production: "amber",
    production_complete: "green",
    archived: "gray",
    cancelled: "red",
  }
  return (
    <StatusBadge
      label={dropStatusLabels[status]}
      tone={toneMap[status]}
    />
  )
}

import {
  type OrderStatus,
  orderStatusLabels,
  type PaymentStatus,
  paymentStatusLabels,
} from "@/lib/domain/orders"

export function OrderStatusBadge({ status }: { status: OrderStatus }) {
  const toneMap: Record<OrderStatus, BadgeTone> = {
    pending_confirmation: "gray",
    confirmed: "blue",
    processing: "amber",
    production_pending: "blue",
    in_production: "amber",
    ready_to_ship: "green",
    shipped: "blue",
    delivered: "green",
    completed: "green",
    cancelled: "red",
    returned: "red",
    partially_returned: "amber",
    refunded: "gray",
  }
  return (
    <StatusBadge
      label={orderStatusLabels[status]}
      tone={toneMap[status]}
    />
  )
}

export function PaymentStatusBadge({ status }: { status: PaymentStatus }) {
  const toneMap: Record<PaymentStatus, BadgeTone> = {
    unpaid: "red",
    pending_verification: "amber",
    advance_paid: "blue",
    partially_paid: "blue",
    paid: "green",
    cod_pending: "amber",
    cod_collected: "green",
    cod_payout_pending: "amber",
    cod_received: "green",
    rejected: "red",
    refunded: "gray",
    partially_refunded: "amber",
  }
  return (
    <StatusBadge
      label={paymentStatusLabels[status]}
      tone={toneMap[status]}
    />
  )
}
