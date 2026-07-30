import Link from "next/link"

import { PageHeader } from "@/components/admin/page-header"
import { Button } from "@/components/ui/button"
import { DashboardToolbar } from "@/features/dashboard/components/dashboard-toolbar"
import { OperationsPanel } from "@/features/dashboard/components/operations-panel"
import { PerformancePanel } from "@/features/dashboard/components/performance-panel"
import { getAdminDashboard } from "@/lib/api/dashboard"
import { requireAdminToken, requireAdminUser } from "@/lib/auth/session"
import { normalizeDashboardQuery } from "@/lib/domain/dashboard"

type DashboardPageProps = {
  searchParams: Promise<Record<string, string | string[] | undefined>>
}

export default async function AdminDashboardPage({
  searchParams,
}: DashboardPageProps) {
  const tokenPromise = requireAdminToken()
  const [token, rawQuery] = await Promise.all([tokenPromise, searchParams])
  const query = normalizeDashboardQuery(rawQuery)
  const [user, dashboard] = await Promise.all([
    requireAdminUser(),
    getAdminDashboard(token, query),
  ])

  return (
    <>
      <PageHeader
        title="Dashboard"
        description={`Welcome back, ${user.name}. Track current workload and business performance from one verified snapshot.`}
        actions={
          <Button size="sm" render={<Link href="/admin/orders/new" />}>
            New order
          </Button>
        }
      />
      <DashboardToolbar query={query} snapshotAt={dashboard.snapshot_at} />

      <main className="grid items-start gap-6 p-4 sm:p-6 xl:grid-cols-[minmax(0,1.25fr)_minmax(22rem,0.75fr)]">
        <div className="order-2 min-w-0 xl:order-1">
          <PerformancePanel
            performance={dashboard.performance}
            range={dashboard.range}
          />
        </div>
        <div className="order-1 min-w-0 xl:order-2 xl:sticky xl:top-20">
          <OperationsPanel groups={dashboard.queues} />
        </div>
      </main>
    </>
  )
}
