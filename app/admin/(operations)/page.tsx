import Link from "next/link"
import {
  ArrowRightIcon,
  BoxesIcon,
  ClipboardCheckIcon,
  PackageCheckIcon,
  PackageSearchIcon,
  ShapesIcon,
  TruckIcon,
  UsersIcon,
  WalletCardsIcon,
  type LucideIcon,
} from "lucide-react"

import { PageHeader } from "@/components/admin/page-header"
import { StatusBadge } from "@/components/admin/status-badge"
import { Button } from "@/components/ui/button"
import { listCategories, listProducts, listUsers } from "@/lib/api/admin"
import { listOrders } from "@/lib/api/orders"
import { requireAdminToken, requireAdminUser } from "@/lib/auth/session"

type QueueItem = {
  title: string
  detail: string
  value: number | null
  href: string
  icon: LucideIcon
  priority: "attention" | "normal"
}

type CatalogMetric = {
  title: string
  value: string
  detail: string
  icon: LucideIcon
  href: string
}

function countByStatus<T extends { status: string }>(items: T[], status: string) {
  return items.filter((item) => item.status === status).length
}

function resultTotal(
  result: PromiseSettledResult<{ total: number }>
): number | null {
  return result.status === "fulfilled" ? result.value.total : null
}

function QueueLink({ item }: { item: QueueItem }) {
  const Icon = item.icon
  const unavailable = item.value === null

  return (
    <Link
      href={item.href}
      className="group flex min-h-24 items-center gap-4 px-4 py-4 transition-colors duration-200 hover:bg-muted/60 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-brand-accent-ink sm:px-5"
    >
      <span
        className={`flex size-10 shrink-0 items-center justify-center rounded-lg ${
          item.priority === "attention" && !unavailable
            ? "bg-amber-500/10 text-amber-800 dark:bg-amber-500/20 dark:text-amber-300"
            : "bg-muted text-foreground/70"
        }`}
      >
        <Icon className="size-4" aria-hidden />
      </span>
      <span className="min-w-0 flex-1">
        <span className="flex items-baseline gap-2">
          <span className="text-2xl font-semibold tracking-tight tabular-nums">
            {unavailable ? "—" : item.value}
          </span>
          {item.priority === "attention" &&
            item.value !== null &&
            item.value > 0 && (
            <span className="size-1.5 rounded-full bg-amber-600 dark:bg-amber-400" aria-hidden />
          )}
        </span>
        <span className="mt-0.5 block text-sm font-semibold text-foreground">
          {item.title}
        </span>
        <span className="mt-0.5 block text-xs leading-relaxed text-muted-foreground">
          {unavailable ? "Queue temporarily unavailable" : item.detail}
        </span>
      </span>
      <ArrowRightIcon
        className="size-4 shrink-0 text-muted-foreground transition-transform duration-200 group-hover:translate-x-0.5 group-hover:text-foreground"
        aria-hidden
      />
    </Link>
  )
}

function CatalogMetricLink({ metric }: { metric: CatalogMetric }) {
  const Icon = metric.icon

  return (
    <Link
      href={metric.href}
      className="group flex items-start gap-3 rounded-lg p-3 transition-colors hover:bg-muted/70 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink"
    >
      <Icon className="mt-0.5 size-4 shrink-0 text-muted-foreground" aria-hidden />
      <span className="min-w-0">
        <span className="block text-xl font-semibold tracking-tight tabular-nums">
          {metric.value}
        </span>
        <span className="block text-sm font-medium">{metric.title}</span>
        <span className="mt-0.5 block text-xs leading-relaxed text-muted-foreground">
          {metric.detail}
        </span>
      </span>
    </Link>
  )
}

export default async function AdminDashboardPage() {
  const user = await requireAdminUser()
  const token = await requireAdminToken()

  const [
    usersResult,
    productsResult,
    categoriesResult,
    pendingConfirmationResult,
    paymentVerificationResult,
    readyToShipResult,
    productionResult,
  ] = await Promise.allSettled([
    user.role === "admin" ? listUsers(token) : Promise.resolve([]),
    listProducts(token),
    listCategories(token),
    listOrders(token, { order_status: "pending_confirmation", page: 1, limit: 1 }),
    listOrders(token, { payment_status: "pending_verification", page: 1, limit: 1 }),
    listOrders(token, { order_status: "ready_to_ship", page: 1, limit: 1 }),
    listOrders(token, { order_status: "in_production", page: 1, limit: 1 }),
  ])

  const users = usersResult.status === "fulfilled" ? usersResult.value : []
  const products = productsResult.status === "fulfilled" ? productsResult.value : []
  const categories = categoriesResult.status === "fulfilled" ? categoriesResult.value : []

  const queues: QueueItem[] = [
    {
      title: "Confirm new orders",
      detail: "Review customer details and reserve stock.",
      value: resultTotal(pendingConfirmationResult),
      href: "/admin/orders?order_status=pending_confirmation",
      icon: ClipboardCheckIcon,
      priority: "attention",
    },
    {
      title: "Verify payments",
      detail: "Match bKash and Nagad submissions.",
      value: resultTotal(paymentVerificationResult),
      href: "/admin/orders?payment_status=pending_verification",
      icon: WalletCardsIcon,
      priority: "attention",
    },
    {
      title: "Ready to dispatch",
      detail: "Hand packed orders to the courier.",
      value: resultTotal(readyToShipResult),
      href: "/admin/orders?order_status=ready_to_ship",
      icon: TruckIcon,
      priority: "normal",
    },
    {
      title: "In production",
      detail: "Track made-to-order work in progress.",
      value: resultTotal(productionResult),
      href: "/admin/orders?order_status=in_production",
      icon: PackageCheckIcon,
      priority: "normal",
    },
  ]

  const catalogMetrics: CatalogMetric[] = [
    {
      title: "Active products",
      value: String(countByStatus(products, "active")),
      detail: `${products.length} products in the catalog`,
      icon: ShapesIcon,
      href: "/admin/products?status=active",
    },
    {
      title: "Draft products",
      value: String(countByStatus(products, "draft")),
      detail: "Need review before publishing",
      icon: PackageSearchIcon,
      href: "/admin/products?status=draft",
    },
    {
      title: "Active categories",
      value: String(countByStatus(categories, "active")),
      detail: `${categories.length} categories configured`,
      icon: BoxesIcon,
      href: "/admin/categories",
    },
    {
      title: "Active staff",
      value:
        user.role === "admin" ? String(countByStatus(users, "active")) : "—",
      detail:
        user.role === "admin"
          ? `${users.length} staff accounts`
          : "Visible to admins only",
      icon: UsersIcon,
      href: user.role === "admin" ? "/admin/users" : "/admin",
    },
  ]

  const attentionCount = queues.reduce(
    (sum, queue) =>
      queue.priority === "attention" && queue.value !== null
        ? sum + queue.value
        : sum,
    0
  )

  return (
    <>
      <PageHeader
        title="Dashboard"
        description={`Welcome back, ${user.name}. Start with the queues that need a decision.`}
        actions={
          <Button size="sm" render={<Link href="/admin/orders/new" />}>
            New order
          </Button>
        }
      />

      <div className="grid gap-8 p-4 sm:p-6 xl:grid-cols-[minmax(0,1fr)_22rem]">
        <section aria-labelledby="work-queue-heading">
          <div className="mb-3 flex items-center justify-between gap-3">
            <div>
              <h2 id="work-queue-heading" className="text-base font-semibold">
                Work queue
              </h2>
              <p className="mt-0.5 text-sm text-muted-foreground">
                Live order counts, prioritized by the next staff action.
              </p>
            </div>
            {attentionCount > 0 ? (
              <StatusBadge label={`${attentionCount} need attention`} tone="amber" />
            ) : (
              <StatusBadge label="Queues clear" tone="green" />
            )}
          </div>

          <div className="overflow-hidden rounded-xl bg-card ring-1 ring-foreground/10 divide-y divide-border sm:grid sm:grid-cols-2 sm:divide-y-0">
            {queues.map((item, index) => (
              <div
                key={item.title}
                className={`${index >= 2 ? "sm:border-t" : ""} ${
                  index % 2 === 1 ? "sm:border-l" : ""
                }`}
              >
                <QueueLink item={item} />
              </div>
            ))}
          </div>
        </section>

        <aside aria-labelledby="catalog-health-heading">
          <div className="mb-3 flex items-center justify-between gap-3">
            <div>
              <h2 id="catalog-health-heading" className="text-base font-semibold">
                Catalog health
              </h2>
              <p className="mt-0.5 text-sm text-muted-foreground">
                Current configuration at a glance.
              </p>
            </div>
          </div>
          <div className="rounded-xl bg-card p-2 ring-1 ring-foreground/10">
            {catalogMetrics.map((metric) => (
              <CatalogMetricLink key={metric.title} metric={metric} />
            ))}
          </div>
          <Button
            variant="outline"
            className="mt-3 w-full justify-between"
            render={<Link href="/admin/orders" />}
          >
            View all orders
            <ArrowRightIcon aria-hidden />
          </Button>
        </aside>
      </div>
    </>
  )
}
