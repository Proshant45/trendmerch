import { EyeIcon, PlusIcon, RotateCcwIcon } from "lucide-react"
import Link from "next/link"

import { PageHeader } from "@/components/admin/page-header"
import { OrderStatusBadge, PaymentStatusBadge } from "@/components/admin/status-badge"
import { Button } from "@/components/ui/button"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { listOrders } from "@/lib/api/orders"
import { requireAdminToken } from "@/lib/auth/session"
import {
  ORDER_STATUSES,
  PAYMENT_STATUSES,
  ORDER_TYPES,
  orderStatusLabels,
  paymentStatusLabels,
  orderTypeLabels,
  type OrderStatus,
  type PaymentStatus,
  type OrderType,
} from "@/lib/domain/orders"
import { formatDateTime } from "@/lib/format/date"

type OrdersPageProps = {
  searchParams: Promise<Record<string, string | string[] | undefined>>
}

function firstParam(value: string | string[] | undefined) {
  return Array.isArray(value) ? value[0] : value
}

const selectClassName =
  "h-8 rounded-lg border border-input bg-background px-2.5 py-1 text-sm outline-none transition-colors focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50"

export default async function AdminOrdersPage({ searchParams }: OrdersPageProps) {
  const params = await searchParams
  const statusParam = firstParam(params.order_status) as OrderStatus | undefined
  const paymentParam = firstParam(params.payment_status) as PaymentStatus | undefined
  const typeParam = firstParam(params.order_type) as OrderType | undefined
  const searchParam = firstParam(params.search)
  const pageParam = parseInt(firstParam(params.page) || "1") || 1

  const token = await requireAdminToken()

  const limit = 10
  const { orders, total } = await listOrders(token, {
    order_status: statusParam || undefined,
    payment_status: paymentParam || undefined,
    order_type: typeParam || undefined,
    search: searchParam || undefined,
    page: pageParam,
    limit,
  }).catch(() => ({ orders: [], total: 0 }))

  const totalPages = Math.ceil(total / limit) || 1

  return (
    <div className="space-y-6">
      <PageHeader
        title="Orders"
        actions={
          <Button size="sm" className="font-semibold gap-1.5" render={<Link href="/admin/orders/new" />}>
            <PlusIcon className="size-4" /> New Order
          </Button>
        }
      />

      {/* Filters form */}
      <div className="flex flex-wrap items-center gap-3 bg-card p-4 rounded-xl border">
        <form method="GET" className="flex flex-wrap items-center gap-3 w-full">
          <input
            type="text"
            name="search"
            defaultValue={searchParam ?? ""}
            placeholder="Search by Order # or Customer..."
            className="h-8 w-60 rounded-lg border border-input bg-background px-3 py-1 text-sm outline-none transition-colors focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50"
          />

          <select
            name="order_status"
            defaultValue={statusParam ?? ""}
            className={selectClassName}
          >
            <option value="">Fulfillment Status (All)</option>
            {ORDER_STATUSES.map((status) => (
              <option key={status} value={status}>
                {orderStatusLabels[status]}
              </option>
            ))}
          </select>

          <select
            name="payment_status"
            defaultValue={paymentParam ?? ""}
            className={selectClassName}
          >
            <option value="">Payment Status (All)</option>
            {PAYMENT_STATUSES.map((status) => (
              <option key={status} value={status}>
                {paymentStatusLabels[status]}
              </option>
            ))}
          </select>

          <select
            name="order_type"
            defaultValue={typeParam ?? ""}
            className={selectClassName}
          >
            <option value="">Order Type (All)</option>
            {ORDER_TYPES.map((type) => (
              <option key={type} value={type}>
                {orderTypeLabels[type]}
              </option>
            ))}
          </select>

          <Button type="submit" size="sm" className="h-8">
            Filter
          </Button>

          {(statusParam || paymentParam || typeParam || searchParam) && (
            <Button variant="ghost" size="sm" className="h-8 px-2" render={<Link href="/admin/orders" />}>
              <RotateCcwIcon className="size-4 mr-1.5" /> Clear Filters
            </Button>
          )}
        </form>
      </div>

      {/* Table view */}
      <div className="rounded-xl border border-border/60 shadow-sm bg-card overflow-hidden">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead className="w-[140px]">Order #</TableHead>
              <TableHead>Customer</TableHead>
              <TableHead>Type</TableHead>
              <TableHead>Fulfillment Status</TableHead>
              <TableHead>Payment Status</TableHead>
              <TableHead className="text-right">Total</TableHead>
              <TableHead className="w-[120px]">Order Date</TableHead>
              <TableHead className="w-[80px]"></TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {orders.length === 0 ? (
              <TableRow>
                <TableCell colSpan={8} className="h-32 text-center text-muted-foreground italic">
                  No orders found.
                </TableCell>
              </TableRow>
            ) : (
              orders.map((order) => (
                <TableRow key={order.id}>
                  <TableCell className="font-mono text-xs font-semibold">
                    {order.order_number}
                  </TableCell>
                  <TableCell>
                    <div className="font-medium text-sm">{order.customer_name}</div>
                    <div className="text-xs text-muted-foreground">{order.customer_phone_normalized}</div>
                  </TableCell>
                  <TableCell className="text-xs font-medium text-muted-foreground capitalize">
                    {orderTypeLabels[order.order_type]}
                  </TableCell>
                  <TableCell>
                    <OrderStatusBadge status={order.order_status} />
                  </TableCell>
                  <TableCell>
                    <PaymentStatusBadge status={order.payment_status} />
                  </TableCell>
                  <TableCell className="text-right font-bold text-emerald-700">
                    ৳{order.total}
                  </TableCell>
                  <TableCell className="text-xs text-muted-foreground">
                    {formatDateTime(order.created_at)}
                  </TableCell>
                  <TableCell className="text-right pr-4">
                    <Button variant="outline" size="sm" className="h-8 gap-1.5" render={<Link href={`/admin/orders/${order.id}`} />}>
                      <EyeIcon className="size-3.5" /> View
                    </Button>
                  </TableCell>
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>

        {/* Pagination */}
        {totalPages > 1 && (
          <div className="flex items-center justify-between border-t px-4 py-3 bg-muted/20">
            <span className="text-xs text-muted-foreground">
              Showing page {pageParam} of {totalPages} ({total} total orders)
            </span>
            <div className="flex gap-2">
              <Button
                variant="outline"
                size="sm"
                className="h-8"
                disabled={pageParam <= 1}
                render={
                  <Link
                    href={{
                      pathname: "/admin/orders",
                      query: {
                        ...Object.fromEntries(
                          Object.entries(params).map(([k, v]) => [k, firstParam(v) || ""])
                        ),
                        page: (pageParam - 1).toString(),
                      },
                    }}
                    className={pageParam <= 1 ? "pointer-events-none opacity-50" : ""}
                  />
                }
              >
                Previous
              </Button>
              <Button
                variant="outline"
                size="sm"
                className="h-8"
                disabled={pageParam >= totalPages}
                render={
                  <Link
                    href={{
                      pathname: "/admin/orders",
                      query: {
                        ...Object.fromEntries(
                          Object.entries(params).map(([k, v]) => [k, firstParam(v) || ""])
                        ),
                        page: (pageParam + 1).toString(),
                      },
                    }}
                    className={pageParam >= totalPages ? "pointer-events-none opacity-50" : ""}
                  />
                }
              >
                Next
              </Button>
            </div>
          </div>
        )}
      </div>
    </div>
  )
}
