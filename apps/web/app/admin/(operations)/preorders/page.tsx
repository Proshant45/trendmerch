import { EyeIcon, PlusIcon } from "lucide-react"
import Link from "next/link"

import { PageHeader } from "@/components/admin/page-header"
import { OrderStatusBadge, PaymentStatusBadge } from "@/components/admin/status-badge"
import { Button } from "@/components/ui/button"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"
import { listOrders } from "@/lib/api/orders"
import { requireAdminToken } from "@/lib/auth/session"
import { formatDateTime } from "@/lib/format/date"
import { formatBDT } from "@/lib/format/money"
import type { Order } from "@/lib/domain/orders"

function preorderNextAction(order: Order) {
  if (order.order_status === "cancelled" || order.order_status === "refunded") {
    return "No further action"
  }
  if (order.payment_status === "pending_verification") {
    return "Verify submitted payment"
  }
  if (order.payment_status === "unpaid" || order.payment_status === "rejected") {
    return "Collect required advance"
  }
  if (order.order_status === "pending_confirmation") {
    return "Confirm paid preorder"
  }
  if (order.order_status === "confirmed") {
    return "Hold for drop close"
  }
  if (order.order_status === "production_pending") {
    return "Assign to production run"
  }
  if (order.order_status === "in_production") {
    return "Track production completion"
  }
  if (order.order_status === "ready_to_ship") {
    return "Prepare dispatch"
  }
  return "Review order"
}

export default async function PreordersPage() {
  const token = await requireAdminToken()
  const { orders } = await listOrders(token, { order_type: "preorder", limit: 100 }).catch(() => ({ orders: [] }))

  return (
    <>
      <PageHeader
        title="Preorders"
        description="Review preorder demand, payment state, and the next commercial action without changing campaign terms."
        actions={
          <Button size="sm" className="font-semibold" render={<Link href="/admin/orders/new?type=preorder" />}>
            <PlusIcon /> Add preorder
          </Button>
        }
      />
      <div className="p-4 sm:p-6">
        <div className="overflow-hidden rounded-xl border border-border/60 bg-card shadow-sm">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Order</TableHead>
                <TableHead>Customer</TableHead>
                <TableHead>Commercial status</TableHead>
                <TableHead>Payment</TableHead>
                <TableHead>Total</TableHead>
                <TableHead>Next action</TableHead>
                <TableHead className="text-right">Action</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {orders.map((order) => (
                <TableRow key={order.id}>
                  <TableCell className="font-mono text-xs font-semibold">{order.order_number}</TableCell>
                  <TableCell>
                    <p className="font-medium">{order.customer_name}</p>
                    <p className="text-xs text-muted-foreground">{order.customer_phone_normalized}</p>
                  </TableCell>
                  <TableCell><OrderStatusBadge status={order.order_status} /></TableCell>
                  <TableCell><PaymentStatusBadge status={order.payment_status} /></TableCell>
                  <TableCell className="font-medium">{formatBDT(order.total)}</TableCell>
                  <TableCell>
                    <p className="text-sm font-medium">{preorderNextAction(order)}</p>
                    <p className="mt-0.5 text-xs text-muted-foreground">
                      Received {formatDateTime(order.created_at)}
                    </p>
                  </TableCell>
                  <TableCell className="text-right">
                    <Button size="sm" variant="outline" render={<Link href={`/admin/orders/${order.id}`} />}>
                      <EyeIcon /> Open
                    </Button>
                  </TableCell>
                </TableRow>
              ))}
              {orders.length === 0 && (
                <TableRow>
                  <TableCell colSpan={7} className="h-28 text-center text-muted-foreground">
                    No preorders yet. Create one from a live drop when taking an offline or social order.
                  </TableCell>
                </TableRow>
              )}
            </TableBody>
          </Table>
        </div>
      </div>
    </>
  )
}
