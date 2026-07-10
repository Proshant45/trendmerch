import {
  BoxesIcon,
  ClipboardListIcon,
  PackageCheckIcon,
  PackageSearchIcon,
  ShirtIcon,
  TruckIcon,
  UsersIcon,
  WalletCardsIcon,
  type LucideIcon,
} from "lucide-react"

import { PageHeader } from "@/components/admin/page-header"
import { StatusBadge } from "@/components/admin/status-badge"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { listCategories, listProducts, listUsers } from "@/lib/api/admin"
import { requireAdminToken, requireAdminUser } from "@/lib/auth/session"

type DashboardCard = {
  title: string
  value: string
  detail: string
  icon: LucideIcon
  badge?: string
}

function countByStatus<T extends { status: string }>(items: T[], status: string) {
  return items.filter((item) => item.status === status).length
}

function MetricCard({ card }: { card: DashboardCard }) {
  const Icon = card.icon

  return (
    <Card className="rounded-xl border border-border/60 shadow-sm hover:shadow-md/50 transition-all duration-200 bg-card">
      <CardHeader className="gap-2 pb-2">
        <div className="flex items-center justify-between gap-3">
          <CardTitle className="text-xs font-black uppercase tracking-wider text-muted-foreground/80">{card.title}</CardTitle>
          <div className="p-2 bg-muted rounded-full text-foreground/70 flex items-center justify-center shrink-0">
            <Icon className="size-4" aria-hidden />
          </div>
        </div>
      </CardHeader>
      <CardContent className="grid gap-1.5">
        <div className="flex min-h-8 items-baseline justify-between gap-2">
          <p className="text-3xl font-bold tracking-tight text-foreground">{card.value}</p>
          {card.badge && <StatusBadge label={card.badge} tone="gray" />}
        </div>
        <p className="text-[11.5px] font-medium text-muted-foreground leading-normal">{card.detail}</p>
      </CardContent>
    </Card>
  )
}

export default async function AdminDashboardPage() {
  const user = await requireAdminUser()
  const token = await requireAdminToken()

  const [usersResult, productsResult, categoriesResult] =
    await Promise.allSettled([
      user.role === "admin" ? listUsers(token) : Promise.resolve([]),
      listProducts(token),
      listCategories(token),
    ])

  const users = usersResult.status === "fulfilled" ? usersResult.value : []
  const products =
    productsResult.status === "fulfilled" ? productsResult.value : []
  const categories =
    categoriesResult.status === "fulfilled" ? categoriesResult.value : []

  const realCards: DashboardCard[] = [
    {
      title: "Active staff",
      value:
        user.role === "admin"
          ? String(countByStatus(users, "active"))
          : "Restricted",
      detail:
        user.role === "admin"
          ? `${users.length} total users in the users table`
          : "User counts are admin-only.",
      icon: UsersIcon,
      badge: "Real API",
    },
    {
      title: "Active products",
      value: String(countByStatus(products, "active")),
      detail: `${products.length} catalog products returned by backend`,
      icon: ShirtIcon,
      badge: "Real API",
    },
    {
      title: "Draft products",
      value: String(countByStatus(products, "draft")),
      detail: "Products that still need admin review or publishing",
      icon: PackageSearchIcon,
      badge: "Real API",
    },
    {
      title: "Active categories",
      value: String(countByStatus(categories, "active")),
      detail: `${categories.length} categories available to catalog workflows`,
      icon: BoxesIcon,
      badge: "Real API",
    },
  ]

  const operationalCards: DashboardCard[] = [
    {
      title: "Orders pending confirmation",
      value: "Endpoint pending",
      detail: "Wire to orders API when order endpoints land.",
      icon: ClipboardListIcon,
    },
    {
      title: "Payments pending verification",
      value: "Endpoint pending",
      detail: "Manual bKash/Nagad verification queue is not exposed yet.",
      icon: WalletCardsIcon,
    },
    {
      title: "Orders ready to ship",
      value: "Endpoint pending",
      detail: "Delivery tracking API will drive this count.",
      icon: TruckIcon,
    },
    {
      title: "Production in progress",
      value: "Endpoint pending",
      detail: "Production batch endpoints are still outside this backend slice.",
      icon: PackageCheckIcon,
    },
  ]

  return (
    <>
      <PageHeader
        title="Dashboard"
        description="Operational overview for staff users. Cards marked Real API are using the current backend; pending cards are held for their domain endpoints."
      />
      <div className="grid gap-8 p-4 sm:p-6">
        <section className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
          {realCards.map((card) => (
            <MetricCard key={card.title} card={card} />
          ))}
        </section>

        <section className="grid gap-4">
          <div className="flex items-center justify-between gap-3 border-b border-border/40 pb-2">
            <h2 className="text-xs font-black uppercase tracking-wider text-foreground">Operational queues</h2>
            <StatusBadge label="Awaiting endpoints" tone="amber" />
          </div>
          <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
            {operationalCards.map((card) => (
              <MetricCard key={card.title} card={card} />
            ))}
          </div>
        </section>
      </div>
    </>
  )
}
