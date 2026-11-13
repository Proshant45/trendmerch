import Link from "next/link"
import { ArrowLeftIcon, ExternalLinkIcon } from "lucide-react"
import { notFound } from "next/navigation"

import { PageHeader } from "@/components/admin/page-header"
import { Button } from "@/components/ui/button"
import { CourierPanel } from "@/features/deliveries/components/courier-panel"
import { getCourierDetail, getPathaoCities, getPathaoStores, type CourierLocation } from "@/lib/api/courier"
import { getOrder } from "@/lib/api/orders"
import { requireAdminToken } from "@/lib/auth/session"

type Props = { params: Promise<{ id: string }> }

export default async function DeliveryDetailPage({ params }: Props) {
  const { id } = await params
  const token = await requireAdminToken()
  const detail = await getCourierDetail(token, id)
  if (!detail.delivery) notFound()
  const order = await getOrder(token, detail.delivery.order_id)
  let stores: CourierLocation[] = []
  let cities: CourierLocation[] = []
  let unavailable = false
  if (detail.delivery.booking_state === "unbooked") {
    const [storesResult, citiesResult] = await Promise.allSettled([getPathaoStores(token), getPathaoCities(token)])
    if (storesResult.status === "fulfilled") stores = storesResult.value; else unavailable = true
    if (citiesResult.status === "fulfilled") cities = citiesResult.value; else unavailable = true
  }

  return <div className="pb-12">
    <PageHeader title={`Delivery for ${order.order_number}`} description={`${order.customer_name} · ${detail.delivery.consignment_id || "Not booked"}`} actions={<div className="flex gap-2"><Button variant="outline" size="sm" render={<Link href="/admin/deliveries" />}><ArrowLeftIcon aria-hidden /> All deliveries</Button><Button variant="outline" size="sm" render={<Link href={`/admin/orders/${order.id}`} />}>View order <ExternalLinkIcon aria-hidden /></Button></div>} />
    <div className="p-4 sm:p-6"><CourierPanel order={order} detail={detail} stores={stores} cities={cities} unavailable={unavailable} /></div>
  </div>
}
