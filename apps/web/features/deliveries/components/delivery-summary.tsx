import Link from "next/link"
import { AlertTriangleIcon, ArrowRightIcon } from "lucide-react"

import { StatusBadge } from "@/components/admin/status-badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import type { CourierAdminSummary } from "@/lib/api/courier"
import { formatBDT } from "@/lib/format/money"

export function DeliverySummary({ detail, unavailable }: { detail: CourierAdminSummary; unavailable: boolean }) {
  const delivery = detail.delivery
  if (unavailable) return <div role="alert" className="flex gap-3 rounded-lg border border-destructive/30 bg-destructive/10 p-4 text-destructive"><AlertTriangleIcon className="size-5" aria-hidden /><p className="text-sm">Delivery data could not be loaded. Open the delivery workspace or check the API configuration.</p></div>
  if (!delivery) return <Card><CardHeader><CardTitle>Delivery</CardTitle></CardHeader><CardContent><p className="text-sm text-muted-foreground">The delivery record is created when this ready-stock order is confirmed.</p></CardContent></Card>

  return <Card>
    <CardHeader className="border-b"><CardTitle>Delivery</CardTitle></CardHeader>
    <CardContent className="grid gap-4">
      {delivery.reconciliation_required && <div className="flex gap-2 rounded-md bg-amber-50 p-3 text-sm text-amber-950"><AlertTriangleIcon className="size-4 shrink-0" aria-hidden />{delivery.reconciliation_reason || "Courier reconciliation required"}</div>}
      <dl className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
        <div><dt className="text-xs text-muted-foreground">Booking</dt><dd className="mt-1"><StatusBadge label={delivery.booking_state.replaceAll("_", " ")} tone={delivery.booking_state === "booked" ? "green" : delivery.booking_state === "unknown" || delivery.booking_state === "failed" ? "red" : "gray"} /></dd></div>
        <div><dt className="text-xs text-muted-foreground">Consignment</dt><dd className="mt-1 font-mono text-sm font-semibold">{delivery.consignment_id || "Not assigned"}</dd></div>
        <div><dt className="text-xs text-muted-foreground">Pathao status</dt><dd className="mt-1 text-sm font-semibold capitalize">{delivery.latest_provider_status?.replace(/^order\./, "").replaceAll("-", " ") || "No updates"}</dd></div>
        <div><dt className="text-xs text-muted-foreground">Courier fee</dt><dd className="mt-1 text-sm font-semibold">{delivery.actual_courier_fee === undefined ? "—" : formatBDT(delivery.actual_courier_fee)}</dd></div>
      </dl>
      <Button className="justify-self-start" render={<Link href={`/admin/deliveries/${delivery.id}`} />}>Open delivery workspace <ArrowRightIcon aria-hidden /></Button>
    </CardContent>
  </Card>
}
