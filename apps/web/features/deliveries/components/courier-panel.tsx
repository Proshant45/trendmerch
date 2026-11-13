"use client"

import { AlertTriangleIcon, CheckCircle2Icon, RefreshCwIcon, TruckIcon } from "lucide-react"
import { useRouter } from "next/navigation"
import { useRef, useState, useTransition } from "react"
import { toast } from "sonner"

import { StatusBadge } from "@/components/admin/status-badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { bookPathaoAction, pathaoAreasAction, pathaoZonesAction, quotePathaoAction, resyncPathaoAction } from "@/features/deliveries/actions/courier-actions"
import type { CourierAdminDetail, CourierLocation, CourierSelection } from "@/lib/api/courier"
import type { Order } from "@/lib/domain/orders"
import { formatDateTime } from "@/lib/format/date"
import { formatBDT } from "@/lib/format/money"

const selectClass = "h-9 w-full rounded-md border border-input bg-background px-3 text-sm disabled:cursor-not-allowed disabled:opacity-50"
const eventLabel = (value: string) => value.replace(/^order\./, "").replaceAll("-", " ").replaceAll("_", " ")

function SettlementStage({ complete, title, detail }: { complete: boolean; title: string; detail: string }) {
  return <div className="flex gap-3 rounded-md border p-3">
    {complete ? <CheckCircle2Icon className="size-5 text-success" aria-hidden /> : <span className="mt-1 size-3 rounded-full bg-muted-foreground/30" />}
    <div><p className="font-medium">{title}</p><p className="text-xs text-muted-foreground">{detail}</p></div>
  </div>
}

export function CourierPanel({ order, detail, stores, cities, unavailable }: { order: Order; detail: CourierAdminDetail; stores: CourierLocation[]; cities: CourierLocation[]; unavailable: boolean }) {
  const router = useRouter()
  const delivery = detail.delivery
  const [pending, startTransition] = useTransition()
  const [zones, setZones] = useState<CourierLocation[]>([])
  const [areas, setAreas] = useState<CourierLocation[]>([])
  const [selection, setSelection] = useState<CourierSelection>({ store_id: stores[0]?.id ?? 0, city_id: 0, zone_id: 0, area_id: 0, delivery_type: 48 })
  const [instructions, setInstructions] = useState(order.notes_customer ?? "")
  const [quote, setQuote] = useState<{ courier_fee: number; weight_grams: number } | null>(null)
  const [consignmentId, setConsignmentId] = useState("")
  const bookingKey = useRef(crypto.randomUUID())
  const canBook = order.order_type === "ready_stock" && order.order_status === "confirmed" && order.delivery_status === "ready_for_shipment" && delivery?.booking_state === "unbooked"

  function chooseCity(cityId: number) {
    setSelection((value) => ({ ...value, city_id: cityId, zone_id: 0, area_id: 0 })); setZones([]); setAreas([]); setQuote(null)
    if (!cityId) return
    startTransition(async () => {
      const result = await pathaoZonesAction(cityId)
      if (result.ok) setZones(result.data)
      else toast.error(result.message)
    })
  }

  function chooseZone(zoneId: number) {
    setSelection((value) => ({ ...value, zone_id: zoneId, area_id: 0 })); setAreas([]); setQuote(null)
    if (!zoneId) return
    startTransition(async () => {
      const result = await pathaoAreasAction(zoneId)
      if (result.ok) setAreas(result.data)
      else toast.error(result.message)
    })
  }

  const request = (): CourierSelection => ({ ...selection, special_instructions: instructions.trim() || undefined })
  const calculate = () => startTransition(async () => {
    const result = await quotePathaoAction(order.id, request())
    if (result.ok) setQuote(result.data)
    else toast.error(result.message)
  })
  const book = () => startTransition(async () => {
    const result = await bookPathaoAction(order.id, request(), bookingKey.current)
    if (!result.ok) {
      toast.error(result.message)
      return
    }
    toast.success(`Pathao consignment ${result.data.consignment_id} booked.`); router.refresh()
  })
  const resync = () => delivery && startTransition(async () => {
    const result = await resyncPathaoAction(order.id, delivery.id, consignmentId.trim() || undefined)
    if (!result.ok) {
      toast.error(result.message)
      return
    }
    toast.success("Pathao tracking resynced."); router.refresh()
  })

  if (unavailable) return <div role="alert" className="flex gap-3 rounded-lg border border-destructive/30 bg-destructive/10 p-4 text-destructive"><AlertTriangleIcon className="mt-0.5 size-5 shrink-0" aria-hidden /><div><p className="font-semibold">Courier data unavailable</p><p className="mt-1 text-sm">The order is still available, but Pathao controls could not be loaded. Check the API configuration and try again.</p></div></div>
  if (!delivery) return <Card><CardHeader><CardTitle>Courier delivery</CardTitle></CardHeader><CardContent><p className="text-sm text-muted-foreground">A delivery record will be created when this ready-stock order is confirmed.</p></CardContent></Card>

  return <div className="grid gap-5">
    {delivery.reconciliation_required && <div role="alert" className="flex gap-3 rounded-lg border border-amber-300 bg-amber-50 p-4 text-amber-950"><AlertTriangleIcon className="mt-0.5 size-5 shrink-0" aria-hidden /><div><p className="font-semibold">Courier reconciliation required</p><p className="mt-1 text-sm">{delivery.reconciliation_reason || "Review the latest courier event before continuing."}</p></div></div>}

    <Card>
      <CardHeader className="border-b"><CardTitle>Pathao courier</CardTitle><p className="text-xs text-muted-foreground">Booking does not dispatch stock. The first event proving courier possession runs dispatch.</p></CardHeader>
      <CardContent className="grid gap-5">
        <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
          <div><p className="text-xs text-muted-foreground">Booking</p><div className="mt-1"><StatusBadge label={eventLabel(delivery.booking_state)} tone={delivery.booking_state === "booked" ? "green" : delivery.booking_state === "unknown" || delivery.booking_state === "failed" ? "red" : delivery.booking_state === "requesting" ? "amber" : "gray"} /></div></div>
          <div><p className="text-xs text-muted-foreground">Consignment</p><p className="mt-1 font-mono text-sm font-semibold">{delivery.consignment_id || "Not assigned"}</p></div>
          <div><p className="text-xs text-muted-foreground">Pathao status</p><p className="mt-1 text-sm font-semibold capitalize">{eventLabel(delivery.latest_provider_status || "not available")}</p></div>
          <div><p className="text-xs text-muted-foreground">Shipment weight</p><p className="mt-1 text-sm font-semibold">{delivery.shipment_weight_grams ? `${delivery.shipment_weight_grams} g` : "Calculated at quote"}</p></div>
        </div>

        {canBook && <div className="grid gap-4 border-t pt-5">
          <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
            <label className="grid gap-1.5 text-xs font-medium">Pickup store<select className={selectClass} value={selection.store_id} onChange={(event) => { setSelection((value) => ({ ...value, store_id: Number(event.target.value) })); setQuote(null) }}><option value={0}>Default store</option>{stores.map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}</select></label>
            <label className="grid gap-1.5 text-xs font-medium">City<select className={selectClass} value={selection.city_id} onChange={(event) => chooseCity(Number(event.target.value))}><option value={0}>Select city</option>{cities.map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}</select></label>
            <label className="grid gap-1.5 text-xs font-medium">Zone<select className={selectClass} disabled={!selection.city_id || pending} value={selection.zone_id} onChange={(event) => chooseZone(Number(event.target.value))}><option value={0}>Select zone</option>{zones.map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}</select></label>
            <label className="grid gap-1.5 text-xs font-medium">Area<select className={selectClass} disabled={!selection.zone_id || pending} value={selection.area_id} onChange={(event) => { setSelection((value) => ({ ...value, area_id: Number(event.target.value) })); setQuote(null) }}><option value={0}>Select area</option>{areas.map((item) => <option key={item.id} value={item.id} disabled={item.home_delivery_available === false}>{item.name}{item.home_delivery_available === false ? " — unavailable" : ""}</option>)}</select></label>
          </div>
          <div className="grid gap-3 sm:grid-cols-[12rem_1fr]">
            <label className="grid gap-1.5 text-xs font-medium">Delivery type<select className={selectClass} value={selection.delivery_type} onChange={(event) => { setSelection((value) => ({ ...value, delivery_type: Number(event.target.value) as 12 | 48 })); setQuote(null) }}><option value={48}>Normal</option><option value={12}>On demand</option></select></label>
            <label className="grid gap-1.5 text-xs font-medium">Special instructions<Input value={instructions} onChange={(event) => { setInstructions(event.target.value); setQuote(null) }} placeholder="Call before delivery, preferred time…" /></label>
          </div>
          <div className="flex flex-wrap items-center gap-3"><Button variant="outline" disabled={pending || !selection.city_id || !selection.zone_id || !selection.area_id} onClick={calculate}>{pending ? "Working…" : "Calculate quote"}</Button>{quote && <><span className="text-sm">Fee <strong>{formatBDT(quote.courier_fee)}</strong> · {quote.weight_grams} g</span><Button disabled={pending} onClick={book}><TruckIcon aria-hidden /> Book with Pathao</Button></>}</div>
        </div>}

        {(delivery.booking_state === "booked" || delivery.booking_state === "unknown" || delivery.booking_state === "requesting") && <div className="grid gap-3 border-t pt-5 sm:grid-cols-[1fr_auto] sm:items-end">{!delivery.consignment_id && <label className="grid gap-1.5 text-xs font-medium">Consignment ID for reconciliation<Input value={consignmentId} onChange={(event) => setConsignmentId(event.target.value)} placeholder="DL…" /></label>}<Button variant="outline" disabled={pending || (!delivery.consignment_id && !consignmentId.trim())} onClick={resync}><RefreshCwIcon className={pending ? "animate-spin" : ""} aria-hidden /> Resync tracking</Button></div>}

        <div className="grid gap-2 border-t pt-5 sm:grid-cols-3">
          <div className="rounded-md bg-muted/50 p-3"><p className="text-xs text-muted-foreground">Customer delivery charge</p><p className="mt-1 font-semibold">{formatBDT(order.delivery_charge)}</p></div>
          <div className="rounded-md bg-muted/50 p-3"><p className="text-xs text-muted-foreground">Quoted courier fee</p><p className="mt-1 font-semibold">{delivery.quoted_courier_fee === undefined ? "—" : formatBDT(delivery.quoted_courier_fee)}</p></div>
          <div className="rounded-md bg-muted/50 p-3"><p className="text-xs text-muted-foreground">Actual courier fee</p><p className="mt-1 font-semibold">{delivery.actual_courier_fee === undefined ? "—" : formatBDT(delivery.actual_courier_fee)}</p></div>
        </div>
      </CardContent>
    </Card>

    <Card><CardHeader className="border-b"><CardTitle>COD settlement</CardTitle></CardHeader><CardContent className="grid gap-3 sm:grid-cols-2"><SettlementStage complete={detail.cod_settlement.collection_recorded} title="Customer collection" detail={detail.cod_settlement.collection_recorded ? detail.cod_settlement.collection_reference || "Recorded" : "Waiting for exact COD collection"} /><SettlementStage complete={detail.cod_settlement.payout_recorded} title="Courier payout" detail={detail.cod_settlement.payout_recorded ? detail.cod_settlement.payout_reference || "Settled" : detail.cod_settlement.collection_recorded ? "Waiting for Pathao invoice payout" : "Collection must be recorded first"} /></CardContent></Card>

    <Card><CardHeader className="border-b"><CardTitle>Courier timeline</CardTitle><p className="text-xs text-muted-foreground">Immutable Pathao webhook and resync history.</p></CardHeader><CardContent>{detail.events.length === 0 ? <p className="py-4 text-sm text-muted-foreground">No courier events received yet.</p> : <ol className="divide-y">{detail.events.map((event) => <li key={event.id} className="grid gap-2 py-4 sm:grid-cols-[10rem_1fr_auto]"><time className="text-xs text-muted-foreground">{formatDateTime(event.provider_timestamp || event.created_at)}</time><div><p className="text-sm font-semibold capitalize">{eventLabel(event.event_name)}</p><p className="mt-0.5 text-xs text-muted-foreground">{event.reason || event.processing_error || event.provider_status || "Tracking update"}{event.return_type ? ` · ${eventLabel(event.return_type)}` : ""}{event.return_reference ? ` · Return ${event.return_reference}` : ""}</p>{(event.collected_amount !== undefined || event.delivery_fee !== undefined || event.invoice_id) && <p className="mt-1 text-xs font-medium">{event.collected_amount !== undefined ? `Collected ${formatBDT(event.collected_amount)}` : ""}{event.delivery_fee !== undefined ? ` · Fee ${formatBDT(event.delivery_fee)}` : ""}{event.invoice_id ? ` · Invoice ${event.invoice_id}` : ""}</p>}</div><StatusBadge label={eventLabel(event.processing_state)} tone={event.processing_state === "applied" ? "green" : event.processing_state === "needs_review" || event.processing_state === "unmatched" ? "red" : "amber"} /></li>)}</ol>}</CardContent></Card>
  </div>
}
