import { ActivityIcon, BoxesIcon, ClipboardCheckIcon, PackageSearchIcon } from "lucide-react"
import Link from "next/link"

import { FilterRow, type FilterField } from "@/components/admin/filter-row"
import { PageHeader } from "@/components/admin/page-header"
import { PaginationControls } from "@/components/admin/pagination-controls"
import {
  InventoryMovements,
  InventoryReconciliation,
  InventoryReservations,
  LedgerUnavailable,
} from "@/features/inventory/components/inventory-ledger"
import { InventoryManager } from "@/features/inventory/components/inventory-manager"
import { ApiError } from "@/lib/api/client"
import {
  getInventoryReconciliation,
  INVENTORY_MOVEMENT_REASONS,
  listInventoryMovements,
  listInventoryReservations,
  listInventoryVariants,
} from "@/lib/api/inventory"
import { requireAdminToken } from "@/lib/auth/session"
import { cn } from "@/lib/utils"

type PageProps = { searchParams: Promise<Record<string, string | string[] | undefined>> }
type InventoryView = "stock" | "movements" | "reservations" | "reconciliation"

const inventoryViews = [
  { value: "stock", label: "Stock", icon: PackageSearchIcon },
  { value: "movements", label: "Movements", icon: ActivityIcon },
  { value: "reservations", label: "Reservations", icon: BoxesIcon },
  { value: "reconciliation", label: "Reconciliation", icon: ClipboardCheckIcon },
] as const

function first(value: string | string[] | undefined) {
  return Array.isArray(value) ? value[0] : value
}

function isInventoryView(value?: string): value is InventoryView {
  return inventoryViews.some((item) => item.value === value)
}

async function optionalEndpoint<T>(request: Promise<T>) {
  try {
    return await request
  } catch (error) {
    if (error instanceof ApiError && error.status === 404) return null
    throw error
  }
}

export default async function AdminInventoryPage({ searchParams }: PageProps) {
  const params = await searchParams
  const requestedView = first(params.view)
  const view: InventoryView = isInventoryView(requestedView) ? requestedView : "stock"
  const search = first(params.search)
  const stock = first(params.stock)
  const reason = first(params.reason)
  const direction = first(params.direction)
  const reservationState = first(params.state)
  const page = Math.max(1, Number(first(params.page)) || 1)
  const token = await requireAdminToken()

  const variants = view === "stock"
    ? await listInventoryVariants(token, { search, stock, page, limit: 50 })
    : null
  const reconciliation = view === "stock" || view === "reconciliation"
    ? await getInventoryReconciliation(token).catch(() => null)
    : null
  const movements = view === "movements"
    ? await optionalEndpoint(listInventoryMovements(token, { search, reason, direction, page, limit: 50 }))
    : null
  const reservations = view === "reservations"
    ? await optionalEndpoint(listInventoryReservations(token, { search, state: reservationState, page, limit: 50 }))
    : null

  const stockFields: FilterField[] = [
    { type: "text", name: "search", label: "Search", placeholder: "Product, SKU, or option value…", defaultValue: search },
    { type: "select", name: "stock", label: "Stock state", placeholder: "All stock states", defaultValue: stock, options: [
      { value: "available", label: "Available" },
      { value: "low", label: "Low stock" },
      { value: "out", label: "Out of stock" },
      { value: "shortage", label: "Shortage" },
    ] },
  ]
  const movementFields: FilterField[] = [
    { type: "text", name: "search", label: "Search", placeholder: "Product, SKU, source, or note…", defaultValue: search },
    { type: "select", name: "reason", label: "Reason", placeholder: "All reasons", defaultValue: reason, options: INVENTORY_MOVEMENT_REASONS.map((value) => ({ value, label: value.replaceAll("_", " ").replace(/\b\w/g, (letter) => letter.toUpperCase()) })) },
    { type: "select", name: "direction", label: "Direction", placeholder: "All directions", defaultValue: direction, options: [
      { value: "in", label: "Stock in" },
      { value: "out", label: "Stock out" },
    ] },
  ]
  const reservationFields: FilterField[] = [
    { type: "text", name: "search", label: "Search", placeholder: "Order, product, or SKU…", defaultValue: search },
    { type: "select", name: "state", label: "State", placeholder: "All states", defaultValue: reservationState, options: [
      { value: "active", label: "Active" },
      { value: "released", label: "Released" },
      { value: "consumed", label: "Consumed" },
    ] },
  ]

  return (
    <>
      <PageHeader title="Inventory" description="Control ready-stock availability through balances, immutable movements, and order reservations." />
      <div className="grid gap-5 p-4 sm:p-6">
        <nav aria-label="Inventory views" className="overflow-x-auto border-b">
          <div className="flex min-w-max gap-6">
            {inventoryViews.map((item) => {
              const active = item.value === view
              const Icon = item.icon
              return (
                <Link
                  key={item.value}
                  href={item.value === "stock" ? "/admin/inventory" : `/admin/inventory?view=${item.value}`}
                  aria-current={active ? "page" : undefined}
                  className={cn(
                    "relative flex h-10 items-center gap-2 text-sm font-medium text-muted-foreground transition-colors hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink/30",
                    active && "text-foreground after:absolute after:inset-x-0 after:bottom-0 after:h-0.5 after:bg-brand-accent",
                  )}
                >
                  <Icon aria-hidden="true" className="size-4" />
                  {item.label}
                  {item.value === "reconciliation" && reconciliation && reconciliation.discrepancies.length > 0 && (
                    <span className="grid min-w-5 place-items-center rounded-full bg-amber-100 px-1.5 text-xs font-bold text-amber-900">{reconciliation.discrepancies.length}</span>
                  )}
                </Link>
              )
            })}
          </div>
        </nav>

        {view === "stock" && variants && (
          <>
            <FilterRow action="/admin/inventory" fields={stockFields} resetUrl="/admin/inventory" />
            <div className="flex items-center justify-between gap-3 text-sm">
              <p><span className="font-semibold tabular-nums">{variants.total}</span> variants</p>
              <p className="text-muted-foreground">Default location: <span className="font-medium text-foreground">Main</span></p>
            </div>
            <InventoryManager
              variants={variants.data}
              discrepancies={reconciliation?.discrepancies ?? []}
              reconciliationAvailable={reconciliation !== null}
            />
            <PaginationControls page={variants.page} limit={variants.limit} total={variants.total} pathname="/admin/inventory" query={{ search, stock }} />
          </>
        )}

        {view === "movements" && (
          <>
            <FilterRow action="/admin/inventory" fields={movementFields} hiddenFields={{ view: "movements" }} resetUrl="/admin/inventory?view=movements" />
            {movements ? (
              <>
                <p className="text-sm"><span className="font-semibold tabular-nums">{movements.total}</span> movements</p>
                <InventoryMovements movements={movements.data} />
                <PaginationControls page={movements.page} limit={movements.limit} total={movements.total} pathname="/admin/inventory" query={{ view: "movements", search, reason, direction }} />
              </>
            ) : <LedgerUnavailable resource="movements" />}
          </>
        )}

        {view === "reservations" && (
          <>
            <FilterRow action="/admin/inventory" fields={reservationFields} hiddenFields={{ view: "reservations" }} resetUrl="/admin/inventory?view=reservations" />
            {reservations ? (
              <>
                <p className="text-sm"><span className="font-semibold tabular-nums">{reservations.total}</span> reservations</p>
                <InventoryReservations reservations={reservations.data} />
                <PaginationControls page={reservations.page} limit={reservations.limit} total={reservations.total} pathname="/admin/inventory" query={{ view: "reservations", search, state: reservationState }} />
              </>
            ) : <LedgerUnavailable resource="reservations" />}
          </>
        )}

        {view === "reconciliation" && (
          <InventoryReconciliation discrepancies={reconciliation?.discrepancies ?? []} available={reconciliation !== null} />
        )}
      </div>
    </>
  )
}
