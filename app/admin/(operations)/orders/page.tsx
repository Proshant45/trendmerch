import { EyeIcon, PlusIcon } from "lucide-react"
import Link from "next/link"

import { PageHeader } from "@/components/admin/page-header"
import { OrderStatusBadge, PaymentStatusBadge } from "@/components/admin/status-badge"
import { FilterRow, type FilterField } from "@/components/admin/filter-row"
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
import { formatBDT } from "@/lib/format/money"

type OrdersPageProps = {
  searchParams: Promise<Record<string, string | string[] | undefined>>
}

function firstParam(value: string | string[] | undefined) {
  return Array.isArray(value) ? value[0] : value
}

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

  const filterFields: FilterField[] = [
    {
      type: "text",
      name: "search",
      placeholder: "Search by Order # or Customer...",
      defaultValue: searchParam,
    },
    {
      type: "select",
      name: "order_status",
      placeholder: "Fulfillment Status (All)",
      options: ORDER_STATUSES.map((status) => ({
        value: status,
        label: orderStatusLabels[status],
      })),
      defaultValue: statusParam,
    },
    {
      type: "select",
      name: "payment_status",
      placeholder: "Payment Status (All)",
      options: PAYMENT_STATUSES.map((status) => ({
        value: status,
        label: paymentStatusLabels[status],
      })),
      defaultValue: paymentParam,
    },
    {
      type: "select",
      name: "order_type",
      placeholder: "Order Type (All)",
      options: ORDER_TYPES.map((type) => ({
        value: type,
        label: orderTypeLabels[type],
      })),
      defaultValue: typeParam,
    },
  ]

  return (
    <>
      <PageHeader
        title="Orders"
        actions={
          <Button size="sm" className="font-semibold gap-1.5" render={<Link href="/admin/orders/new" />}>
            <PlusIcon className="size-4" /> New Order
          </Button>
        }
      />

      <div className="grid gap-4 p-4 sm:p-6">
        <FilterRow
          action="/admin/orders"
          fields={filterFields}
          resetUrl="/admin/orders"
          submitLabel="Filter"
        />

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
                      {formatBDT(order.total)}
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
    </>
  )
}
