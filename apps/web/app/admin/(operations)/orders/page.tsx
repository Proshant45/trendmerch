import Link from "next/link"
import {
  ArrowRightIcon,
  ClipboardCheckIcon,
  PlusIcon,
  SearchXIcon,
  TruckIcon,
  WalletCardsIcon,
  type LucideIcon,
} from "lucide-react"

import { FilterRow, type FilterField } from "@/components/admin/filter-row"
import { PageHeader } from "@/components/admin/page-header"
import { PaginationControls } from "@/components/admin/pagination-controls"
import {
  OrderStatusBadge,
  PaymentStatusBadge,
} from "@/components/admin/status-badge"
import { Button } from "@/components/ui/button"
import {
  Table,
  TableBody,
  TableCaption,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { listOrders } from "@/lib/api/orders"
import { requireAdminToken } from "@/lib/auth/session"
import {
  ORDER_STATUSES,
  ORDER_TYPES,
  PAYMENT_STATUSES,
  orderStatusLabels,
  orderTypeLabels,
  paymentStatusLabels,
  type OrderStatus,
  type OrderType,
  type PaymentStatus,
} from "@/lib/domain/orders"
import { formatDateTime } from "@/lib/format/date"
import { formatBDT } from "@/lib/format/money"

type OrdersPageProps = {
  searchParams: Promise<Record<string, string | string[] | undefined>>
}

type QueueFilter = {
  label: string
  detail: string
  count: number | null
  href: string
  active: boolean
  icon: LucideIcon
}

function firstParam(value: string | string[] | undefined) {
  return Array.isArray(value) ? value[0] : value
}

function totalFrom(
  result: PromiseSettledResult<{ total: number }>
): number | null {
  return result.status === "fulfilled" ? result.value.total : null
}

function QueueFilterLink({ queue }: { queue: QueueFilter }) {
  const Icon = queue.icon

  return (
    <Link
      href={queue.href}
      aria-current={queue.active ? "page" : undefined}
      className={`group flex min-h-20 items-center gap-3 px-4 py-3 transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-brand-accent-ink ${
        queue.active ? "bg-trust-surface" : "hover:bg-muted/60"
      }`}
    >
      <span
        className={`flex size-9 shrink-0 items-center justify-center rounded-lg ${
          queue.active
            ? "bg-background text-brand-accent-ink"
            : "bg-muted text-muted-foreground"
        }`}
      >
        <Icon className="size-4" aria-hidden />
      </span>
      <span className="min-w-0 flex-1">
        <span className="flex items-baseline gap-2">
          <span className="text-lg font-semibold tabular-nums">
            {queue.count ?? "—"}
          </span>
          <span className="truncate text-sm font-semibold">{queue.label}</span>
        </span>
        <span className="block truncate text-xs text-muted-foreground">
          {queue.count === null ? "Count unavailable" : queue.detail}
        </span>
      </span>
      <ArrowRightIcon
        className="size-4 shrink-0 text-muted-foreground transition-transform group-hover:translate-x-0.5"
        aria-hidden
      />
    </Link>
  )
}

export default async function AdminOrdersPage({ searchParams }: OrdersPageProps) {
  const params = await searchParams
  const statusParam = firstParam(params.order_status) as OrderStatus | undefined
  const paymentParam = firstParam(params.payment_status) as
    | PaymentStatus
    | undefined
  const typeParam = firstParam(params.order_type) as OrderType | undefined
  const searchParam = firstParam(params.search)
  const pageParam = Math.max(1, parseInt(firstParam(params.page) || "1") || 1)
  const hasFilters = Boolean(statusParam || paymentParam || typeParam || searchParam)

  const token = await requireAdminToken()
  const limit = 10
  const [ordersResult, pendingResult, verificationResult, shippingResult] =
    await Promise.allSettled([
      listOrders(token, {
        order_status: statusParam || undefined,
        payment_status: paymentParam || undefined,
        order_type: typeParam || undefined,
        search: searchParam || undefined,
        page: pageParam,
        limit,
      }),
      listOrders(token, {
        order_status: "pending_confirmation",
        page: 1,
        limit: 1,
      }),
      listOrders(token, {
        payment_status: "pending_verification",
        page: 1,
        limit: 1,
      }),
      listOrders(token, { order_status: "ready_to_ship", page: 1, limit: 1 }),
    ])

  const { orders, total } =
    ordersResult.status === "fulfilled"
      ? ordersResult.value
      : { orders: [], total: 0 }

  const queueFilters: QueueFilter[] = [
    {
      label: "Needs confirmation",
      detail: "Reserve stock and confirm",
      count: totalFrom(pendingResult),
      href: "/admin/orders?order_status=pending_confirmation",
      active: statusParam === "pending_confirmation",
      icon: ClipboardCheckIcon,
    },
    {
      label: "Verify payment",
      detail: "Review submitted transactions",
      count: totalFrom(verificationResult),
      href: "/admin/orders?payment_status=pending_verification",
      active: paymentParam === "pending_verification",
      icon: WalletCardsIcon,
    },
    {
      label: "Ready to ship",
      detail: "Dispatch to courier",
      count: totalFrom(shippingResult),
      href: "/admin/orders?order_status=ready_to_ship",
      active: statusParam === "ready_to_ship",
      icon: TruckIcon,
    },
  ]

  const filterFields: FilterField[] = [
    {
      type: "text",
      name: "search",
      label: "Search",
      placeholder: "Order number, customer, or phone",
      defaultValue: searchParam,
      className: "w-full sm:w-72",
    },
    {
      type: "select",
      name: "order_status",
      label: "Order status",
      placeholder: "All order statuses",
      options: ORDER_STATUSES.map((status) => ({
        value: status,
        label: orderStatusLabels[status],
      })),
      defaultValue: statusParam,
    },
    {
      type: "select",
      name: "payment_status",
      label: "Payment",
      placeholder: "All payment statuses",
      options: PAYMENT_STATUSES.map((status) => ({
        value: status,
        label: paymentStatusLabels[status],
      })),
      defaultValue: paymentParam,
    },
    {
      type: "select",
      name: "order_type",
      label: "Order type",
      placeholder: "All order types",
      options: ORDER_TYPES.map((type) => ({
        value: type,
        label: orderTypeLabels[type],
      })),
      defaultValue: typeParam,
    },
  ]

  const paginationQuery = {
    search: searchParam,
    order_status: statusParam,
    payment_status: paymentParam,
    order_type: typeParam,
  }

  return (
    <>
      <PageHeader
        title="Orders"
        description="Confirm, collect payment, and move each order to its next fulfilment step."
        actions={
          <Button size="sm" render={<Link href="/admin/orders/new" />}>
            <PlusIcon aria-hidden />
            New order
          </Button>
        }
      />

      <div className="grid gap-5 p-4 sm:p-6">
        <section
          aria-label="Priority order queues"
          className="overflow-hidden rounded-xl bg-card ring-1 ring-foreground/10 sm:grid sm:grid-cols-3 sm:divide-x"
        >
          {queueFilters.map((queue) => (
            <div key={queue.label} className="border-b last:border-b-0 sm:border-b-0">
              <QueueFilterLink queue={queue} />
            </div>
          ))}
        </section>

        <FilterRow
          action="/admin/orders"
          fields={filterFields}
          resetUrl="/admin/orders"
          submitLabel="Apply filters"
          className="shadow-none"
        />

        <section aria-labelledby="orders-results-heading">
          <div className="mb-3 flex flex-wrap items-end justify-between gap-2">
            <div>
              <h2 id="orders-results-heading" className="text-base font-semibold">
                {hasFilters ? "Filtered orders" : "All orders"}
              </h2>
              <p className="mt-0.5 text-sm text-muted-foreground">
                {total === 1 ? "1 order" : `${total} orders`}
                {hasFilters ? " match the current filters" : " in total"}
              </p>
            </div>
            {hasFilters && (
              <Button variant="ghost" size="sm" render={<Link href="/admin/orders" />}>
                Clear filters
              </Button>
            )}
          </div>

          {orders.length === 0 ? (
            <div className="flex min-h-60 flex-col items-center justify-center rounded-xl bg-card px-6 text-center ring-1 ring-foreground/10">
              <span className="flex size-10 items-center justify-center rounded-lg bg-muted text-muted-foreground">
                <SearchXIcon className="size-4" aria-hidden />
              </span>
              <h3 className="mt-4 text-sm font-semibold">
                {hasFilters ? "No matching orders" : "No orders yet"}
              </h3>
              <p className="mt-1 max-w-sm text-sm leading-relaxed text-muted-foreground">
                {hasFilters
                  ? "Try removing a filter or searching with a customer phone number."
                  : "Create the first order when a customer confirms their purchase."}
              </p>
              <Button
                variant={hasFilters ? "outline" : "default"}
                className="mt-4"
                render={
                  <Link href={hasFilters ? "/admin/orders" : "/admin/orders/new"} />
                }
              >
                {hasFilters ? "Reset filters" : "Create order"}
              </Button>
            </div>
          ) : (
            <>
              <div className="hidden overflow-hidden rounded-xl bg-card ring-1 ring-foreground/10 md:block">
                <Table>
                  <TableCaption className="sr-only">
                    Orders with customer, fulfilment, payment, total, and creation date
                  </TableCaption>
                  <TableHeader>
                    <TableRow className="bg-muted/35 hover:bg-muted/35">
                      <TableHead className="w-36 pl-4">Order</TableHead>
                      <TableHead>Customer</TableHead>
                      <TableHead>Type</TableHead>
                      <TableHead>Order status</TableHead>
                      <TableHead>Payment</TableHead>
                      <TableHead className="text-right">Total</TableHead>
                      <TableHead className="w-36">Created</TableHead>
                      <TableHead className="w-12">
                        <span className="sr-only">Open</span>
                      </TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {orders.map((order) => (
                      <TableRow key={order.id} className="group">
                        <TableCell className="pl-4">
                          <Link
                            href={`/admin/orders/${order.id}`}
                            className="font-mono text-xs font-semibold text-brand-accent-ink hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink"
                          >
                            {order.order_number}
                          </Link>
                        </TableCell>
                        <TableCell>
                          <div className="font-medium">{order.customer_name}</div>
                          <div className="mt-0.5 font-mono text-xs text-muted-foreground">
                            {order.customer_phone_normalized}
                          </div>
                        </TableCell>
                        <TableCell className="text-xs text-muted-foreground">
                          {orderTypeLabels[order.order_type]}
                        </TableCell>
                        <TableCell>
                          <OrderStatusBadge status={order.order_status} />
                        </TableCell>
                        <TableCell>
                          <PaymentStatusBadge status={order.payment_status} />
                        </TableCell>
                        <TableCell className="text-right font-semibold tabular-nums">
                          {formatBDT(order.total)}
                        </TableCell>
                        <TableCell className="text-xs text-muted-foreground">
                          {formatDateTime(order.created_at)}
                        </TableCell>
                        <TableCell className="pr-4 text-right">
                          <Button
                            variant="ghost"
                            size="icon-sm"
                            aria-label={`Open order ${order.order_number}`}
                            render={<Link href={`/admin/orders/${order.id}`} />}
                          >
                            <ArrowRightIcon aria-hidden />
                          </Button>
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              </div>

              <ul className="divide-y overflow-hidden rounded-xl bg-card ring-1 ring-foreground/10 md:hidden">
                {orders.map((order) => (
                  <li key={order.id}>
                    <Link
                      href={`/admin/orders/${order.id}`}
                      className="group block p-4 transition-colors hover:bg-muted/50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-brand-accent-ink"
                    >
                      <span className="flex items-start justify-between gap-3">
                        <span>
                          <span className="block font-mono text-xs font-semibold text-brand-accent-ink">
                            {order.order_number}
                          </span>
                          <span className="mt-1 block text-sm font-semibold">
                            {order.customer_name}
                          </span>
                          <span className="mt-0.5 block font-mono text-xs text-muted-foreground">
                            {order.customer_phone_normalized}
                          </span>
                        </span>
                        <span className="text-right">
                          <span className="block text-sm font-semibold tabular-nums">
                            {formatBDT(order.total)}
                          </span>
                          <span className="mt-1 block text-xs text-muted-foreground">
                            {formatDateTime(order.created_at)}
                          </span>
                        </span>
                      </span>
                      <span className="mt-3 flex flex-wrap items-center gap-2">
                        <OrderStatusBadge status={order.order_status} />
                        <PaymentStatusBadge status={order.payment_status} />
                        <span className="ml-auto inline-flex items-center gap-1 text-xs font-medium text-muted-foreground group-hover:text-foreground">
                          Open
                          <ArrowRightIcon className="size-3.5" aria-hidden />
                        </span>
                      </span>
                    </Link>
                  </li>
                ))}
              </ul>

              <div className="mt-4 rounded-lg bg-card px-4 py-3 ring-1 ring-foreground/10">
                <PaginationControls
                  page={pageParam}
                  limit={limit}
                  total={total}
                  pathname="/admin/orders"
                  query={paginationQuery}
                />
              </div>
            </>
          )}
        </section>
      </div>
    </>
  )
}
