import {
  ArrowDownIcon,
  ArrowUpIcon,
  BoxesIcon,
  ClipboardListIcon,
  DatabaseZapIcon,
  CheckCircle2Icon,
  AlertTriangleIcon,
} from "lucide-react"
import Link from "next/link"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import type {
  InventoryMovement,
  InventoryMovementReason,
  InventoryDiscrepancy,
  InventoryReservation,
  InventoryReservationState,
} from "@/lib/api/inventory"
import { formatDateTime } from "@/lib/format/date"

const movementLabels: Record<InventoryMovementReason, string> = {
  initial_stock: "Initial stock",
  restock: "Restock",
  correction_increase: "Correction increase",
  correction_decrease: "Correction decrease",
  dispatch: "Dispatch",
  return_to_stock: "Return to stock",
  damage: "Damage",
  loss: "Loss",
}

const reservationLabels: Record<InventoryReservationState, string> = {
  active: "Active",
  released: "Released",
  consumed: "Consumed",
}

function MovementDelta({ value }: { value: number }) {
  const positive = value > 0

  return (
    <span
      className={positive ? "inline-flex items-center gap-1 font-semibold tabular-nums text-emerald-700" : "inline-flex items-center gap-1 font-semibold tabular-nums text-destructive"}
      aria-label={`${positive ? "Added" : "Removed"} ${Math.abs(value)} units`}
    >
      {positive ? <ArrowUpIcon aria-hidden="true" /> : <ArrowDownIcon aria-hidden="true" />}
      {positive ? "+" : "−"}{Math.abs(value)}
    </span>
  )
}

function SourceLink({ movement }: { movement: InventoryMovement }) {
  const label = movement.source_reference || movement.source_type

  if (!label) return <span className="text-muted-foreground">Manual adjustment</span>

  if (movement.source_type === "order" && movement.source_id) {
    return <Link className="font-medium text-brand-accent-ink hover:underline" href={`/admin/orders/${movement.source_id}`}>{label}</Link>
  }

  return <span>{label}</span>
}

export function LedgerUnavailable({ resource }: { resource: "movements" | "reservations" }) {
  const isMovements = resource === "movements"

  return (
    <section className="flex min-h-72 flex-col items-center justify-center rounded-xl border border-dashed bg-muted/20 px-6 py-12 text-center">
      <span className="mb-4 grid size-10 place-items-center rounded-lg bg-background ring-1 ring-foreground/10">
        {isMovements ? <DatabaseZapIcon className="size-5 text-muted-foreground" aria-hidden="true" /> : <BoxesIcon className="size-5 text-muted-foreground" aria-hidden="true" />}
      </span>
      <h2 className="font-semibold">{isMovements ? "Movement feed is not connected" : "Reservation feed is not connected"}</h2>
      <p className="mt-2 max-w-lg text-sm leading-6 text-muted-foreground">
        The admin interface is ready, but the API does not expose {resource} yet. No audit data has been fabricated or inferred from cached balances.
      </p>
    </section>
  )
}

export function InventoryMovements({ movements }: { movements?: InventoryMovement[] | null }) {
  const items = movements ?? []
  if (items.length === 0) {
    return (
      <section className="flex min-h-64 flex-col items-center justify-center rounded-xl border border-dashed px-6 py-12 text-center">
        <ClipboardListIcon className="mb-3 size-5 text-muted-foreground" aria-hidden="true" />
        <h2 className="font-semibold">No movements match these filters</h2>
        <p className="mt-1 text-sm text-muted-foreground">Clear the filters or post an inventory adjustment.</p>
      </section>
    )
  }

  return (
    <>
      <div className="grid gap-3 md:hidden">
        {items.map((movement) => (
          <article key={movement.id} className="rounded-xl bg-card p-4 ring-1 ring-foreground/10">
            <div className="flex items-start justify-between gap-3">
              <div className="min-w-0">
                <p className="truncate font-semibold">{movement.product_name}</p>
                <p className="font-mono text-xs text-muted-foreground" translate="no">{movement.sku}</p>
              </div>
              <MovementDelta value={movement.quantity_delta} />
            </div>
            <p className="mt-2 text-sm">{movement.combination}</p>
            <dl className="mt-4 grid grid-cols-2 gap-x-3 gap-y-2 border-t pt-3 text-xs">
              <div><dt className="text-muted-foreground">Reason</dt><dd className="mt-0.5 font-medium">{movementLabels[movement.reason]}</dd></div>
              <div><dt className="text-muted-foreground">Location</dt><dd className="mt-0.5 font-medium">{movement.location_name || "Main"}</dd></div>
              <div><dt className="text-muted-foreground">Source</dt><dd className="mt-0.5"><SourceLink movement={movement} /></dd></div>
              <div><dt className="text-muted-foreground">Posted by</dt><dd className="mt-0.5 font-medium">{movement.actor_name || movement.actor_type}</dd></div>
            </dl>
            {movement.note && <p className="mt-3 rounded-md bg-muted/60 px-3 py-2 text-xs leading-5">{movement.note}</p>}
            <time className="mt-3 block text-xs text-muted-foreground" dateTime={movement.created_at}>{formatDateTime(movement.created_at)}</time>
          </article>
        ))}
      </div>

      <div className="hidden overflow-hidden rounded-xl bg-background ring-1 ring-foreground/10 md:block">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Time</TableHead>
              <TableHead>Product & SKU</TableHead>
              <TableHead>Reason</TableHead>
              <TableHead className="text-right">Change</TableHead>
              <TableHead className="text-right">Balance after</TableHead>
              <TableHead>Source</TableHead>
              <TableHead>Posted by</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {items.map((movement) => (
              <TableRow key={movement.id}>
                <TableCell><time className="text-xs text-muted-foreground" dateTime={movement.created_at}>{formatDateTime(movement.created_at)}</time></TableCell>
                <TableCell>
                  <span className="block font-medium">{movement.product_name}</span>
                  <span className="font-mono text-xs text-muted-foreground" translate="no">{movement.sku}</span>
                  <span className="block max-w-64 truncate text-xs text-muted-foreground">{movement.combination}</span>
                </TableCell>
                <TableCell><Badge variant="outline">{movementLabels[movement.reason]}</Badge></TableCell>
                <TableCell className="text-right"><MovementDelta value={movement.quantity_delta} /></TableCell>
                <TableCell className="text-right font-medium tabular-nums">{movement.resulting_on_hand_quantity ?? "—"}</TableCell>
                <TableCell className="max-w-48 truncate text-xs"><SourceLink movement={movement} /></TableCell>
                <TableCell>
                  <span className="block text-sm font-medium">{movement.actor_name || movement.actor_type}</span>
                  <span className="text-xs capitalize text-muted-foreground">{movement.actor_type}</span>
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </div>
    </>
  )
}

function ReservationStateBadge({ state }: { state: InventoryReservationState }) {
  return (
    <Badge variant={state === "active" ? "default" : "secondary"} className={state === "active" ? "bg-brand-accent text-white" : undefined}>
      {reservationLabels[state]}
    </Badge>
  )
}

export function InventoryReservations({ reservations }: { reservations?: InventoryReservation[] | null }) {
  const items = reservations ?? []
  if (items.length === 0) {
    return (
      <section className="flex min-h-64 flex-col items-center justify-center rounded-xl border border-dashed px-6 py-12 text-center">
        <BoxesIcon className="mb-3 size-5 text-muted-foreground" aria-hidden="true" />
        <h2 className="font-semibold">No reservations match these filters</h2>
        <p className="mt-1 text-sm text-muted-foreground">Active reservations appear when ready-stock orders are confirmed.</p>
      </section>
    )
  }

  return (
    <div className="overflow-hidden rounded-xl bg-background ring-1 ring-foreground/10">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>Order</TableHead>
            <TableHead>Product & SKU</TableHead>
            <TableHead>Location</TableHead>
            <TableHead className="text-right">Quantity</TableHead>
            <TableHead>State</TableHead>
            <TableHead>Reserved</TableHead>
            <TableHead className="text-right">Action</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {items.map((reservation) => (
            <TableRow key={reservation.id}>
              <TableCell><Link className="font-mono text-xs font-semibold text-brand-accent-ink hover:underline" href={`/admin/orders/${reservation.order_id}`}>{reservation.order_number}</Link></TableCell>
              <TableCell>
                <span className="block font-medium">{reservation.product_name}</span>
                <span className="font-mono text-xs text-muted-foreground" translate="no">{reservation.sku}</span>
                <span className="block max-w-72 truncate text-xs text-muted-foreground">{reservation.combination}</span>
              </TableCell>
              <TableCell>{reservation.location_name || "Main"}</TableCell>
              <TableCell className="text-right font-semibold tabular-nums">{reservation.quantity}</TableCell>
              <TableCell><ReservationStateBadge state={reservation.state} /></TableCell>
              <TableCell><time className="text-xs text-muted-foreground" dateTime={reservation.created_at}>{formatDateTime(reservation.created_at)}</time></TableCell>
              <TableCell className="text-right"><Button variant="outline" size="sm" render={<Link href={`/admin/orders/${reservation.order_id}`} />}>View order</Button></TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </div>
  )
}

export function InventoryReconciliation({
  discrepancies,
  available,
}: {
  discrepancies?: InventoryDiscrepancy[] | null
  available: boolean
}) {
  const items = discrepancies ?? []
  if (!available) {
    return (
      <section className="flex min-h-64 flex-col items-center justify-center rounded-xl border border-amber-300 bg-amber-50/50 px-6 py-12 text-center">
        <AlertTriangleIcon className="mb-3 size-5 text-amber-700" aria-hidden="true" />
        <h2 className="font-semibold text-amber-950">Reconciliation is unavailable</h2>
        <p className="mt-1 max-w-lg text-sm text-amber-800">Do not assume cached balances are healthy until the API check succeeds.</p>
      </section>
    )
  }

  if (items.length === 0) {
    return (
      <section className="flex min-h-64 flex-col items-center justify-center rounded-xl bg-emerald-50/50 px-6 py-12 text-center ring-1 ring-emerald-200">
        <CheckCircle2Icon className="mb-3 size-6 text-emerald-700" aria-hidden="true" />
        <h2 className="font-semibold text-emerald-950">Ledger and cached balances match</h2>
        <p className="mt-1 text-sm text-emerald-800">No on-hand or active-reservation discrepancies were found.</p>
      </section>
    )
  }

  return (
    <div className="overflow-hidden rounded-xl bg-background ring-1 ring-foreground/10">
      <div className="flex items-start gap-3 border-b bg-amber-50/50 px-4 py-3">
        <AlertTriangleIcon className="mt-0.5 size-4 shrink-0 text-amber-700" aria-hidden="true" />
        <div><p className="font-semibold text-amber-950">{items.length} ledger mismatch{items.length === 1 ? "" : "es"} require review</p><p className="text-xs text-amber-800">Reconciliation reports discrepancies and never silently repairs them.</p></div>
      </div>
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>Variant</TableHead>
            <TableHead>Location</TableHead>
            <TableHead className="text-right">On hand: cache / ledger</TableHead>
            <TableHead className="text-right">Reserved: cache / active</TableHead>
            <TableHead className="text-right">Next action</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {items.map((row) => (
            <TableRow key={`${row.variant_id}-${row.location_id}`}>
              <TableCell><span className="block font-medium">{row.product_name}</span><span className="font-mono text-xs text-muted-foreground" translate="no">{row.sku || row.variant_id}</span><span className="block text-xs text-muted-foreground">{row.combination}</span></TableCell>
              <TableCell>{row.location_id === "00000000-0000-0000-0000-000000000001" ? "Main" : row.location_id}</TableCell>
              <TableCell className="text-right font-medium tabular-nums">{row.cached_on_hand} / {row.movement_on_hand}</TableCell>
              <TableCell className="text-right font-medium tabular-nums">{row.cached_reserved} / {row.active_reserved}</TableCell>
              <TableCell className="text-right"><Button variant="outline" size="sm" render={<Link href={`/admin/inventory?view=movements&search=${encodeURIComponent(row.sku || row.variant_id)}`} />}>Inspect ledger</Button></TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </div>
  )
}
