import Link from "next/link"
import { notFound } from "next/navigation"
import {
  ArrowLeftIcon,
  CalendarIcon,
  MailIcon,
  MapPinIcon,
  PhoneIcon,
  UserIcon,
} from "lucide-react"

import { PageHeader } from "@/components/admin/page-header"
import {
  OrderStatusBadge,
  PaymentStatusBadge,
  StatusBadge,
} from "@/components/admin/status-badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import {
  Table,
  TableBody,
  TableCaption,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { FulfillmentOperations } from "@/features/orders/components/fulfillment-operations"
import { fulfillmentCapabilities } from "@/lib/domain/orders"
import { PreorderOperations } from "@/features/orders/components/preorder-operations"
import { DocumentList } from "@/features/documents/components/document-list"
import { DeliverySummary } from "@/features/deliveries/components/delivery-summary"
import { ApiError } from "@/lib/api/client"
import { getOrderCourierDetail, type CourierAdminSummary } from "@/lib/api/courier"
import {
  listAdminOrderDocuments,
  type FinancialDocumentSummary,
} from "@/lib/api/documents"
import { getOrder, listOrderReturns } from "@/lib/api/orders"
import { requireAdminToken } from "@/lib/auth/session"
import {
  deliveryStatusLabels,
  orderTypeLabels,
  paymentPlanLabels,
} from "@/lib/domain/orders"
import { formatDateTime } from "@/lib/format/date"
import { formatBDT } from "@/lib/format/money"

type OrderDetailPageProps = {
  params: Promise<{ id: string }>
}

function DetailItem({
  label,
  children,
}: {
  label: string
  children: React.ReactNode
}) {
  return (
    <div>
      <dt className="text-xs font-medium text-muted-foreground">{label}</dt>
      <dd className="mt-1 text-sm font-medium text-foreground">{children}</dd>
    </div>
  )
}

export default async function AdminOrderDetailPage({
  params,
}: OrderDetailPageProps) {
  const { id } = await params
  const token = await requireAdminToken()

  let order
  try {
    order = await getOrder(token, id)
  } catch (error) {
    if (error instanceof ApiError && error.status === 404) notFound()
    throw error
  }

  let documents: FinancialDocumentSummary[] = []
  let documentsUnavailable = false
  try {
    documents = await listAdminOrderDocuments(token, id)
  } catch {
    documentsUnavailable = true
  }

  let courierDetail: CourierAdminSummary = {}
  let courierUnavailable = false
  try {
    courierDetail = await getOrderCourierDetail(token, id)
  } catch {
    courierUnavailable = true
  }

  const returns = fulfillmentCapabilities(order).canReturn
    ? await listOrderReturns(token, id).catch(() => null)
    : []
  const hasItems = Boolean(order.items?.length)
  const deliveryTone =
    order.delivery_status === "delivered"
      ? "green"
      : order.delivery_status === "delivery_failed" ||
          order.delivery_status === "returned"
        ? "red"
        : order.delivery_status === "ready_for_shipment"
          ? "amber"
          : "gray"

  return (
    <div className="pb-12">
      <PageHeader
        title={`Order ${order.order_number}`}
        description={`${order.customer_name} · Created ${formatDateTime(order.created_at)}`}
        actions={
          <Button variant="outline" size="sm" render={<Link href="/admin/orders" />}>
            <ArrowLeftIcon aria-hidden />
            All orders
          </Button>
        }
      />

      <div className="grid gap-5 p-4 sm:p-6">
        <section
          aria-label="Order summary"
          className="grid overflow-hidden rounded-xl bg-card ring-1 ring-foreground/10 sm:grid-cols-2 xl:grid-cols-5"
        >
          <div className="border-b px-4 py-3 sm:border-r xl:border-b-0">
            <p className="text-xs font-medium text-muted-foreground">Order status</p>
            <div className="mt-2">
              <OrderStatusBadge status={order.order_status} />
            </div>
          </div>
          <div className="border-b px-4 py-3 sm:border-r xl:border-b-0">
            <p className="text-xs font-medium text-muted-foreground">Payment</p>
            <div className="mt-2">
              <PaymentStatusBadge status={order.payment_status} />
            </div>
          </div>
          <div className="border-b px-4 py-3 sm:border-r xl:border-b-0">
            <p className="text-xs font-medium text-muted-foreground">Delivery</p>
            <div className="mt-2">
              <StatusBadge
                label={deliveryStatusLabels[order.delivery_status]}
                tone={deliveryTone}
              />
            </div>
          </div>
          <div className="border-b px-4 py-3 sm:border-r xl:border-b-0">
            <p className="text-xs font-medium text-muted-foreground">Order type</p>
            <p className="mt-1.5 text-sm font-semibold">
              {orderTypeLabels[order.order_type]}
            </p>
          </div>
          <div className="px-4 py-3 sm:col-span-2 xl:col-span-1">
            <p className="text-xs font-medium text-muted-foreground">Amount due</p>
            <p
              className={`mt-1 text-lg font-semibold tabular-nums ${
                order.amount_due === 0 ? "text-success" : "text-foreground"
              }`}
            >
              {formatBDT(order.amount_due)}
            </p>
          </div>
        </section>

        <div className="grid items-start gap-5 xl:grid-cols-[minmax(0,1fr)_22rem]">
          <div className="grid gap-5">
            <section aria-labelledby="next-action-heading">
              <div className="mb-3">
                <h2 id="next-action-heading" className="text-base font-semibold">
                  Next action
                </h2>
                <p className="mt-0.5 text-sm text-muted-foreground">
                  Complete the available lifecycle or payment step for this order.
                </p>
              </div>
              {order.cancellation_pending ? (
                <p role="status">Cancellation requested. Awaiting payment verification.</p>
              ) : order.order_type === "ready_stock" || (order.order_type === "preorder" && ["ready_to_ship", "shipped", "completed"].includes(order.order_status)) ? (
                <FulfillmentOperations order={order} returns={returns} />
              ) : order.order_type === "preorder" ? (
                <PreorderOperations order={order} />
              ) : (
                <div className="rounded-xl bg-card p-4 ring-1 ring-foreground/10">
                  <p className="text-sm font-semibold">Workflow controls unavailable</p>
                  <p className="mt-1 max-w-2xl text-sm leading-relaxed text-muted-foreground">
                    This is a {orderTypeLabels[order.order_type]} order. Ready-stock
                    reservation and dispatch commands do not apply to this workflow.
                  </p>
                </div>
              )}
            </section>

            {order.order_type === "ready_stock" && (
              <section aria-labelledby="courier-heading">
                <div className="mb-3">
                  <h2 id="courier-heading" className="text-base font-semibold">Delivery and courier</h2>
                  <p className="mt-0.5 text-sm text-muted-foreground">Compact delivery status for this order.</p>
                </div>
                <DeliverySummary detail={courierDetail} unavailable={courierUnavailable} />
              </section>
            )}

            <Card>
              <CardHeader className="border-b">
                <CardTitle>Items</CardTitle>
                <p className="text-xs text-muted-foreground">
                  Product and price snapshots captured when the order was created.
                </p>
              </CardHeader>
              <CardContent className="p-0">
                {!hasItems ? (
                  <p className="px-4 py-8 text-center text-sm text-muted-foreground">
                    No line items are attached to this order.
                  </p>
                ) : (
                  <>
                    <div className="hidden sm:block">
                      <Table>
                        <TableCaption className="sr-only">
                          Product line items for order {order.order_number}
                        </TableCaption>
                        <TableHeader>
                          <TableRow className="bg-muted/35 hover:bg-muted/35">
                            <TableHead className="pl-4">Product</TableHead>
                            <TableHead>Variant</TableHead>
                            <TableHead className="w-16 text-center">Qty</TableHead>
                            <TableHead className="w-28 text-right">Price</TableHead>
                            <TableHead className="w-28 pr-4 text-right">Total</TableHead>
                          </TableRow>
                        </TableHeader>
                        <TableBody>
                          {order.items?.map((item) => (
                            <TableRow key={item.id}>
                              <TableCell className="pl-4 font-medium">
                                {item.product_name_snapshot}
                                {item.fulfillment_type === "preorder" && (
                                  <span className="ml-2 align-middle">
                                    <StatusBadge label="Preorder" tone="amber" />
                                  </span>
                                )}
                              </TableCell>
                              <TableCell className="font-mono text-xs text-muted-foreground">
                                {item.variant_label_snapshot ||
                                  item.option_values_snapshot
                                    ?.map((option) => `${option.name}: ${option.value}`)
                                    .join(" · ") ||
                                  [
                                    item.size_snapshot,
                                    item.color_snapshot,
                                  ]
                                    .filter(Boolean)
                                    .join(" · ") ||
                                  "Standard"}
                              </TableCell>
                              <TableCell className="text-center font-semibold tabular-nums">
                                {item.quantity}
                              </TableCell>
                              <TableCell className="text-right tabular-nums">
                                {formatBDT(item.unit_price)}
                              </TableCell>
                              <TableCell className="pr-4 text-right font-semibold tabular-nums">
                                {formatBDT(item.line_total)}
                              </TableCell>
                            </TableRow>
                          ))}
                        </TableBody>
                      </Table>
                    </div>

                    <ul className="divide-y sm:hidden">
                      {order.items?.map((item) => (
                        <li key={item.id} className="p-4">
                          <div className="flex items-start justify-between gap-4">
                            <div>
                              <p className="font-medium">{item.product_name_snapshot}</p>
                              <p className="mt-1 font-mono text-xs text-muted-foreground">
                                {item.variant_label_snapshot ||
                                  item.option_values_snapshot
                                    ?.map((option) => `${option.name}: ${option.value}`)
                                    .join(" · ") ||
                                  [item.size_snapshot, item.color_snapshot]
                                    .filter(Boolean)
                                    .join(" · ") ||
                                  "Standard"}
                              </p>
                            </div>
                            <p className="shrink-0 font-semibold tabular-nums">
                              {formatBDT(item.line_total)}
                            </p>
                          </div>
                          <p className="mt-3 text-xs text-muted-foreground">
                            {item.quantity} × {formatBDT(item.unit_price)}
                          </p>
                        </li>
                      ))}
                    </ul>
                  </>
                )}
              </CardContent>
            </Card>

            <Card>
              <CardHeader className="border-b">
                <CardTitle>Financial documents</CardTitle>
                <p className="text-xs text-muted-foreground">
                  Immutable invoices, receipts, credit notes, and refund receipts issued from lifecycle events.
                </p>
              </CardHeader>
              <CardContent>
                {documentsUnavailable ? (
                  <div role="status" className="rounded-lg bg-destructive/10 px-4 py-3 text-sm text-destructive">
                    Financial documents could not be loaded. Refresh the page to try again.
                  </div>
                ) : (
                  <DocumentList documents={documents} scope="admin" />
                )}
              </CardContent>
            </Card>

            <Card>
              <CardHeader className="border-b">
                <CardTitle>Fulfilment details</CardTitle>
              </CardHeader>
              <CardContent>
                <dl className="grid gap-5 sm:grid-cols-2 lg:grid-cols-4">
                  <DetailItem label="Delivery status">
                    {deliveryStatusLabels[order.delivery_status]}
                  </DetailItem>
                  <DetailItem label="Fulfilment type">
                    {orderTypeLabels[order.order_type]}
                  </DetailItem>
                  <DetailItem label="Confirmed">
                    {order.confirmed_at
                      ? formatDateTime(order.confirmed_at)
                      : "Not confirmed"}
                  </DetailItem>
                  <DetailItem label="Last updated">
                    {formatDateTime(order.updated_at)}
                  </DetailItem>
                </dl>
              </CardContent>
            </Card>
          </div>

          <aside className="grid gap-5 xl:sticky xl:top-20">
            <Card>
              <CardHeader className="border-b">
                <CardTitle>Customer</CardTitle>
              </CardHeader>
              <CardContent className="grid gap-4">
                <div className="flex items-start gap-3">
                  <UserIcon className="mt-0.5 size-4 shrink-0 text-muted-foreground" aria-hidden />
                  <div>
                    <p className="text-xs text-muted-foreground">Name</p>
                    <p className="mt-0.5 font-semibold">{order.customer_name}</p>
                  </div>
                </div>
                <div className="flex items-start gap-3">
                  <PhoneIcon className="mt-0.5 size-4 shrink-0 text-muted-foreground" aria-hidden />
                  <div>
                    <p className="text-xs text-muted-foreground">Phone</p>
                    <a
                      href={`tel:${order.customer_phone_normalized}`}
                      className="mt-0.5 block font-mono text-sm font-medium text-brand-accent-ink hover:underline"
                    >
                      {order.customer_phone_normalized}
                    </a>
                  </div>
                </div>
                {order.customer_email && (
                  <div className="flex items-start gap-3">
                    <MailIcon className="mt-0.5 size-4 shrink-0 text-muted-foreground" aria-hidden />
                    <div className="min-w-0">
                      <p className="text-xs text-muted-foreground">Email</p>
                      <a
                        href={`mailto:${order.customer_email}`}
                        className="mt-0.5 block truncate text-sm font-medium text-brand-accent-ink hover:underline"
                      >
                        {order.customer_email}
                      </a>
                    </div>
                  </div>
                )}
                <div className="flex items-start gap-3">
                  <MapPinIcon className="mt-0.5 size-4 shrink-0 text-muted-foreground" aria-hidden />
                  <div>
                    <p className="text-xs text-muted-foreground">Delivery address</p>
                    <address className="mt-0.5 text-sm not-italic leading-relaxed">
                      {order.delivery_address}
                      {(order.area || order.district) && (
                        <span className="block text-muted-foreground">
                          {[order.area, order.district].filter(Boolean).join(", ")}
                        </span>
                      )}
                    </address>
                  </div>
                </div>
                {order.customer && (
                  <div className="grid grid-cols-2 divide-x rounded-lg bg-muted/55 py-3">
                    <div className="px-3">
                      <p className="text-xs text-muted-foreground">Delivered</p>
                      <p className="mt-1 text-lg font-semibold tabular-nums">
                        {order.customer.successful_order_count}
                      </p>
                    </div>
                    <div className="px-3">
                      <p className="text-xs text-muted-foreground">Failed</p>
                      <p className="mt-1 text-lg font-semibold tabular-nums text-destructive">
                        {order.customer.failed_delivery_count}
                      </p>
                    </div>
                  </div>
                )}
              </CardContent>
            </Card>

            <Card>
              <CardHeader className="border-b">
                <CardTitle>Payment summary</CardTitle>
              </CardHeader>
              <CardContent className="grid gap-4">
                <dl className="grid gap-2.5 text-sm">
                  <div className="flex justify-between gap-4">
                    <dt className="text-muted-foreground">Items</dt>
                    <dd className="font-medium tabular-nums">{formatBDT(order.subtotal)}</dd>
                  </div>
                  <div className="flex justify-between gap-4">
                    <dt className="text-muted-foreground">Delivery</dt>
                    <dd className="font-medium tabular-nums">
                      {formatBDT(order.delivery_charge)}
                    </dd>
                  </div>
                  {order.discount > 0 && (
                    <div className="flex justify-between gap-4 text-success">
                      <dt>Discount</dt>
                      <dd className="font-medium tabular-nums">
                        − {formatBDT(order.discount)}
                      </dd>
                    </div>
                  )}
                  {!!order.coupon_discount && (
                    <div className="flex justify-between"><dt>Coupon discount</dt><dd>− {formatBDT(order.coupon_discount)}</dd></div>
                  )}
                  {!!order.coupon_shipping_discount && (
                    <div className="flex justify-between"><dt>Shipping discount</dt><dd>− {formatBDT(order.coupon_shipping_discount)}</dd></div>
                  )}
                  {order.rounding_adjustment !== 0 && (
                    <div className="flex justify-between gap-4 text-xs text-muted-foreground">
                      <dt>Rounding</dt>
                      <dd className="tabular-nums">
                        {order.rounding_adjustment > 0 ? "+" : "−"}৳
                        {Math.abs(order.rounding_adjustment / 100).toFixed(2)}
                      </dd>
                    </div>
                  )}
                  <div className="mt-1 flex justify-between gap-4 border-t pt-3 text-base">
                    <dt className="font-semibold">Total</dt>
                    <dd className="font-semibold tabular-nums">{formatBDT(order.total)}</dd>
                  </div>
                </dl>

                <div className="grid gap-2 rounded-lg bg-muted/55 p-3 text-xs">
                  <div className="flex justify-between gap-3">
                    <span className="text-muted-foreground">Payment plan</span>
                    <span className="text-right font-medium">
                      {paymentPlanLabels[order.payment_plan]}
                    </span>
                  </div>
                  {order.primary_payment_method && (
                    <div className="flex justify-between gap-3">
                      <span className="text-muted-foreground">Primary method</span>
                      <span className="font-medium uppercase">
                        {order.primary_payment_method.replaceAll("_", " ")}
                      </span>
                    </div>
                  )}
                </div>

                <div className="grid grid-cols-2 divide-x rounded-lg ring-1 ring-foreground/10">
                  <div className="p-3">
                    <p className="text-xs text-muted-foreground">Advance required</p>
                    <p className="mt-1 text-sm font-semibold tabular-nums">
                      {formatBDT(order.advance_required)}
                    </p>
                  </div>
                  <div className="p-3">
                    <p className="text-xs text-muted-foreground">Outstanding</p>
                    <p className="mt-1 text-sm font-semibold tabular-nums">
                      {formatBDT(order.amount_due)}
                    </p>
                  </div>
                </div>
              </CardContent>
            </Card>

            {(order.notes_customer || order.notes_admin) && (
              <Card>
                <CardHeader className="border-b">
                  <CardTitle>Notes</CardTitle>
                </CardHeader>
                <CardContent className="grid gap-4 text-sm">
                  {order.notes_customer && (
                    <div>
                      <p className="text-xs font-medium text-muted-foreground">
                        Customer instructions
                      </p>
                      <p className="mt-1 leading-relaxed">{order.notes_customer}</p>
                    </div>
                  )}
                  {order.notes_admin && (
                    <div className="rounded-lg bg-amber-50 p-3 text-amber-950">
                      <p className="text-xs font-semibold">Internal note</p>
                      <p className="mt-1 leading-relaxed">{order.notes_admin}</p>
                    </div>
                  )}
                </CardContent>
              </Card>
            )}

            <div className="flex items-center gap-2 px-1 text-xs text-muted-foreground">
              <CalendarIcon className="size-3.5" aria-hidden />
              <span className="truncate font-mono" title={order.id}>
                ID {order.id}
              </span>
            </div>
          </aside>
        </div>
      </div>
    </div>
  )
}
