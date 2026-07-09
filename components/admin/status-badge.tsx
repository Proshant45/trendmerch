import { Badge } from "@/components/ui/badge"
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
  green: "border-emerald-200 bg-emerald-50 text-emerald-700",
  red: "border-rose-200 bg-rose-50 text-rose-700",
  blue: "border-sky-200 bg-sky-50 text-sky-700",
  gray: "border-zinc-200 bg-zinc-50 text-zinc-700",
  amber: "border-amber-200 bg-amber-50 text-amber-800",
}

export function StatusBadge({
  label,
  tone = "gray",
}: {
  label: string
  tone?: BadgeTone
}) {
  return (
    <Badge variant="outline" className={cn("capitalize", toneClasses[tone])}>
      {label}
    </Badge>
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
    closing_soon: "amber",
    closed: "red",
    production_pending: "blue",
    in_production: "amber",
    fulfilled: "green",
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

