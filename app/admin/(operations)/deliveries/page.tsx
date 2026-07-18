import Link from "next/link"
import { AlertTriangleIcon, ArrowRightIcon } from "lucide-react"

import { FilterRow, type FilterField } from "@/components/admin/filter-row"
import { PageHeader } from "@/components/admin/page-header"
import { PaginationControls } from "@/components/admin/pagination-controls"
import { StatusBadge } from "@/components/admin/status-badge"
import { Button } from "@/components/ui/button"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"
import { listCourierDeliveries } from "@/lib/api/courier"
import { requireAdminToken } from "@/lib/auth/session"
import { formatDateTime } from "@/lib/format/date"
import { formatBDT } from "@/lib/format/money"

type Props = { searchParams: Promise<Record<string, string | string[] | undefined>> }
const first = (value: string | string[] | undefined) => Array.isArray(value) ? value[0] : value

export default async function DeliveriesPage({ searchParams }: Props) {
  const params = await searchParams
  const search = first(params.search)
  const bookingState = first(params.booking_state)
  const reconciliation = first(params.reconciliation_required)
  const providerStatus = first(params.provider_status)
  const page = Math.max(1, Number(first(params.page)) || 1)
  const result = await listCourierDeliveries(await requireAdminToken(), { search, booking_state: bookingState, provider_status: providerStatus, reconciliation_required: reconciliation, page, limit: 20 })
  const deliveries = result.data ?? []
  const fields: FilterField[] = [
    { type: "text", name: "search", label: "Search", placeholder: "Order, customer, phone, consignment…", defaultValue: search },
    { type: "select", name: "booking_state", label: "Booking", placeholder: "All booking states", defaultValue: bookingState, options: ["unbooked", "requesting", "booked", "unknown", "failed"].map((value) => ({ value, label: value.replaceAll("_", " ") })) },
    { type: "select", name: "provider_status", label: "Pathao status", placeholder: "All tracking states", defaultValue: providerStatus, options: ["order.created", "order.picked", "order.in-transit", "order.delivered", "order.delivery-failed", "order.on-hold", "order.returned"].map((value) => ({ value, label: value.replace(/^order\./, "").replaceAll("-", " ") })) },
    { type: "select", name: "reconciliation_required", label: "Reconciliation", placeholder: "All deliveries", defaultValue: reconciliation, options: [{ value: "true", label: "Needs review" }, { value: "false", label: "No warning" }] },
  ]

  return <>
    <PageHeader title="Deliveries" description="Book couriers, monitor Pathao events, and resolve delivery or COD exceptions." />
    <div className="grid gap-4 p-4 sm:p-6">
      <FilterRow action="/admin/deliveries" fields={fields} resetUrl="/admin/deliveries" />
      <div className="text-sm text-muted-foreground">{result.total} deliveries</div>
      <div className="overflow-x-auto rounded-md border bg-card">
        <Table><TableHeader><TableRow><TableHead>Order</TableHead><TableHead>Customer</TableHead><TableHead>Booking</TableHead><TableHead>Pathao status</TableHead><TableHead>Consignment</TableHead><TableHead className="text-right">COD due</TableHead><TableHead>Updated</TableHead><TableHead className="text-right">Action</TableHead></TableRow></TableHeader>
          <TableBody>{deliveries.map((delivery) => <TableRow key={delivery.id}>
            <TableCell><Link href={`/admin/orders/${delivery.order_id}`} className="font-mono text-xs font-semibold hover:underline">{delivery.order_number}</Link>{delivery.reconciliation_required && <span className="ml-2 inline-flex text-amber-700" title="Needs reconciliation"><AlertTriangleIcon className="size-4" aria-hidden /></span>}</TableCell>
            <TableCell><span className="block font-medium">{delivery.customer_name}</span><span className="font-mono text-xs text-muted-foreground">{delivery.customer_phone}</span></TableCell>
            <TableCell><StatusBadge label={delivery.booking_state.replaceAll("_", " ")} tone={delivery.booking_state === "booked" ? "green" : delivery.booking_state === "unknown" || delivery.booking_state === "failed" ? "red" : "gray"} /></TableCell>
            <TableCell className="capitalize">{delivery.latest_provider_status?.replace(/^order\./, "").replaceAll("-", " ") || "—"}</TableCell>
            <TableCell className="font-mono text-xs">{delivery.consignment_id || "—"}</TableCell>
            <TableCell className="text-right font-medium tabular-nums">{formatBDT(delivery.cod_amount ?? 0)}</TableCell>
            <TableCell className="text-xs text-muted-foreground">{formatDateTime(delivery.updated_at)}</TableCell>
            <TableCell className="text-right"><Button variant="outline" size="sm" render={<Link href={`/admin/deliveries/${delivery.id}`} />}>Manage <ArrowRightIcon aria-hidden /></Button></TableCell>
          </TableRow>)}{deliveries.length === 0 && <TableRow><TableCell colSpan={8} className="h-28 text-center text-muted-foreground">No deliveries match these filters.</TableCell></TableRow>}</TableBody>
        </Table>
      </div>
      <PaginationControls page={result.page} limit={result.limit} total={result.total} pathname="/admin/deliveries" query={{ search, booking_state: bookingState, provider_status: providerStatus, reconciliation_required: reconciliation }} />
    </div>
  </>
}
