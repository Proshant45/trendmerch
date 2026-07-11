import Link from "next/link"
import { notFound } from "next/navigation"
import { ArrowLeftIcon } from "lucide-react"

import { PageHeader } from "@/components/admin/page-header"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { getOrder } from "@/lib/api/orders"
import { requireAdminToken } from "@/lib/auth/session"
import { formatDateTime } from "@/lib/format/date"
import { formatBDT } from "@/lib/format/money"
import {
  orderTypeLabels,
  paymentPlanLabels,
  deliveryStatusLabels,
} from "@/lib/domain/orders"
import { ReadyStockOperations } from "@/features/orders/components/ready-stock-operations"

type OrderDetailPageProps = {
  params: Promise<{ id: string }>
}

export default async function AdminOrderDetailPage({ params }: OrderDetailPageProps) {
  const { id } = await params
  const token = await requireAdminToken()

  let order
  try {
    order = await getOrder(token, id)
  } catch {
    notFound()
  }

  return (
    <div className="space-y-6 pb-12">
      <div className="flex items-center gap-3">
        <Button variant="outline" size="sm" className="h-8 px-2" render={<Link href="/admin/orders" />}>
          <ArrowLeftIcon className="size-4 mr-1" /> Back
        </Button>
        <span className="text-xs text-muted-foreground">Order ID: {order.id}</span>
      </div>

      <PageHeader title={`Order ${order.order_number}`} />

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        
        {/* Left Column (2/3): Lifecycle Management & Line Items */}
        <div className="lg:col-span-2 space-y-6">
          
          {order.order_type === "ready_stock" ? (
            <ReadyStockOperations order={order} />
          ) : (
            <Card><CardHeader><CardTitle>Lifecycle controls</CardTitle></CardHeader><CardContent className="text-sm text-muted-foreground">This order uses the {orderTypeLabels[order.order_type]} workflow. Ready-stock reservation and dispatch commands are intentionally unavailable.</CardContent></Card>
          )}

          {/* Line Items Snapshot list */}
          <Card>
            <CardHeader>
              <CardTitle>Snapshot Line Items</CardTitle>
            </CardHeader>
            <CardContent className="p-0">
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead className="pl-6">Product</TableHead>
                    <TableHead>Variant Details</TableHead>
                    <TableHead className="w-16 text-center">Qty</TableHead>
                    <TableHead className="text-right w-24">Price</TableHead>
                    <TableHead className="text-right pr-6 w-28">Total</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {order.items?.map((item) => (
                    <TableRow key={item.id}>
                      <TableCell className="pl-6 font-medium">
                        {item.product_name_snapshot}
                        {item.fulfillment_type === "preorder" && (
                          <span className="ml-2 inline-flex items-center rounded bg-amber-50 px-1.5 py-0.5 text-2xs font-semibold text-amber-700 ring-1 ring-inset ring-amber-600/10">
                            Preorder
                          </span>
                        )}
                      </TableCell>
                      <TableCell className="text-xs text-muted-foreground font-mono">
                        {item.size_snapshot || item.color_snapshot || item.tshirt_type_snapshot ? (
                          [
                            item.size_snapshot && `Size: ${item.size_snapshot}`,
                            item.color_snapshot && `Color: ${item.color_snapshot}`,
                            item.tshirt_type_snapshot && `Style: ${item.tshirt_type_snapshot}`,
                          ]
                            .filter(Boolean)
                            .join(" / ")
                        ) : (
                          <span className="italic text-2xs">No variant overrides</span>
                        )}
                      </TableCell>
                      <TableCell className="text-center font-semibold text-sm">
                        {item.quantity}
                      </TableCell>
                      <TableCell className="text-right font-medium">
                        {formatBDT(item.unit_price)}
                      </TableCell>
                      <TableCell className="text-right pr-6 font-semibold text-emerald-600">
                        {formatBDT(item.line_total)}
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </CardContent>
          </Card>

          {/* Delivery & Shipping Info */}
          <Card>
            <CardHeader>
              <CardTitle>Delivery Logistics</CardTitle>
            </CardHeader>
            <CardContent className="grid grid-cols-2 md:grid-cols-4 gap-4 text-sm">
              <div>
                <span className="block text-xs font-semibold text-muted-foreground uppercase">
                  Delivery Status
                </span>
                <span className="capitalize font-medium">
                  {deliveryStatusLabels[order.delivery_status]}
                </span>
              </div>
              <div>
                <span className="block text-xs font-semibold text-muted-foreground uppercase">
                  Fulfillment Type
                </span>
                <span className="capitalize font-medium">
                  {orderTypeLabels[order.order_type]}
                </span>
              </div>
              <div>
                <span className="block text-xs font-semibold text-muted-foreground uppercase">
                  Confirmed At
                </span>
                <span className="font-medium">
                  {order.confirmed_at ? formatDateTime(order.confirmed_at) : "Pending"}
                </span>
              </div>
              <div>
                <span className="block text-xs font-semibold text-muted-foreground uppercase">
                  Created At
                </span>
                <span className="font-medium">{formatDateTime(order.created_at)}</span>
              </div>
            </CardContent>
          </Card>
        </div>

        {/* Right Column (1/3): Client Profile & Total Breakdown */}
        <div className="space-y-6">
          
          {/* Customer profile card */}
          <Card>
            <CardHeader>
              <CardTitle>Customer Profile</CardTitle>
            </CardHeader>
            <CardContent className="space-y-4 text-sm">
              <div>
                <span className="block text-xs font-semibold text-muted-foreground uppercase">
                  Name
                </span>
                <span className="font-semibold text-base text-zinc-900">
                  {order.customer_name}
                </span>
              </div>

              <div>
                <span className="block text-xs font-semibold text-muted-foreground uppercase">
                  Mobile Phone
                </span>
                <span className="font-mono font-medium text-blue-600">
                  {order.customer_phone_normalized}
                </span>
              </div>

              {order.customer_email && (
                <div>
                  <span className="block text-xs font-semibold text-muted-foreground uppercase">
                    Email Address
                  </span>
                  <span>{order.customer_email}</span>
                </div>
              )}

              <div>
                <span className="block text-xs font-semibold text-muted-foreground uppercase">
                  Shipping Address
                </span>
                <span className="block italic text-zinc-700 bg-muted/30 p-2.5 rounded border text-xs leading-relaxed mt-1">
                  {order.delivery_address}
                  {(order.area || order.district) && (
                    <span className="block font-semibold mt-1 font-mono text-2xs uppercase text-zinc-500">
                      {order.area}, {order.district}
                    </span>
                  )}
                </span>
              </div>

              {order.customer && (
                <div className="pt-3 border-t border-muted grid grid-cols-2 gap-2 bg-zinc-50/50 p-2.5 rounded text-2xs">
                  <div>
                    <span className="block text-zinc-400 font-semibold uppercase">
                      Delivered Orders
                    </span>
                    <span className="text-sm font-bold text-zinc-700">
                      {order.customer.successful_order_count}
                    </span>
                  </div>
                  <div>
                    <span className="block text-zinc-400 font-semibold uppercase">
                      Failed Deliveries
                    </span>
                    <span className="text-sm font-bold text-rose-600">
                      {order.customer.failed_delivery_count}
                    </span>
                  </div>
                </div>
              )}
            </CardContent>
          </Card>

          {/* Pricing breakdown card */}
          <Card>
            <CardHeader>
              <CardTitle>Accounting</CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="space-y-2 text-sm">
                <div className="flex justify-between">
                  <span className="text-muted-foreground">Items Subtotal:</span>
                  <span className="font-medium">{formatBDT(order.subtotal)}</span>
                </div>
                <div className="flex justify-between">
                  <span className="text-muted-foreground">Delivery Charge:</span>
                  <span className="font-medium">+ {formatBDT(order.delivery_charge)}</span>
                </div>
                <div className="flex justify-between">
                  <span className="text-muted-foreground">Discount Applied:</span>
                  <span className="font-medium text-rose-600">- {formatBDT(order.discount)}</span>
                </div>
                {order.rounding_adjustment !== 0 && (
                  <div className="flex justify-between text-xs text-muted-foreground italic">
                    <span>Rounding Adjustment:</span>
                    <span>{order.rounding_adjustment > 0 ? "+" : "-"} ৳{Math.abs(order.rounding_adjustment / 100).toFixed(2)}</span>
                  </div>
                )}
                <hr className="border-muted" />
                <div className="flex justify-between text-base font-bold">
                  <span>Grand Total:</span>
                  <span className="text-emerald-700">{formatBDT(order.total)}</span>
                </div>
              </div>

              <div className="pt-3 border-t border-muted space-y-2 text-xs">
                <div className="flex justify-between">
                  <span className="text-muted-foreground">Payment Plan:</span>
                  <span className="font-medium">{paymentPlanLabels[order.payment_plan]}</span>
                </div>
                {order.primary_payment_method && (
                  <div className="flex justify-between">
                    <span className="text-muted-foreground">Primary Payment:</span>
                    <span className="font-medium uppercase">{order.primary_payment_method}</span>
                  </div>
                )}
                {order.remaining_payment_method && (
                  <div className="flex justify-between">
                    <span className="text-muted-foreground">Remaining Payment:</span>
                    <span className="font-medium uppercase">{order.remaining_payment_method}</span>
                  </div>
                )}
              </div>

              <div className="bg-amber-50 border border-amber-200 rounded p-2.5 text-xs flex justify-between items-center">
                <span className="font-semibold text-amber-800 uppercase tracking-wider text-2xs">
                  Advance Required
                </span>
                <span className="font-bold text-amber-800 text-sm">{formatBDT(order.advance_required)}</span>
              </div>

              <div className="bg-zinc-50 border border-zinc-200 rounded p-2.5 text-xs flex justify-between items-center">
                <span className="font-semibold text-zinc-700 uppercase tracking-wider text-2xs">
                  Amount Outstanding
                </span>
                <span className="font-bold text-zinc-800 text-sm">{formatBDT(order.amount_due)}</span>
              </div>
            </CardContent>
          </Card>

          {/* Notes display */}
          {(order.notes_customer || order.notes_admin) && (
            <Card>
              <CardHeader>
                <CardTitle>Order Notes</CardTitle>
              </CardHeader>
              <CardContent className="space-y-4 text-xs">
                {order.notes_customer && (
                  <div>
                    <span className="block font-semibold text-muted-foreground uppercase mb-1">
                      Customer Instructions
                    </span>
                    <p className="p-2 bg-zinc-50 rounded italic text-zinc-600">
                      &ldquo;{order.notes_customer}&rdquo;
                    </p>
                  </div>
                )}
                {order.notes_admin && (
                  <div>
                    <span className="block font-semibold text-muted-foreground uppercase mb-1">
                      Admin Notes (Internal)
                    </span>
                    <p className="p-2 bg-amber-50/50 border border-amber-100 rounded text-amber-800">
                      {order.notes_admin}
                    </p>
                  </div>
                )}
              </CardContent>
            </Card>
          )}
        </div>
      </div>
    </div>
  )
}
