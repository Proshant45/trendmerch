import { ChevronLeftIcon } from "lucide-react"
import Link from "next/link"
import { notFound } from "next/navigation"

import { PageHeader } from "@/components/admin/page-header"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { getActiveProductionPlan, getDrop, getDropReconciliation, listProductionBatches, listVendors } from "@/lib/api/drops"
import { ApiError } from "@/lib/api/client"
import { listProducts } from "@/lib/api/catalog"
import { requireAdminToken, requireAdminUser } from "@/lib/auth/session"
import { DropForm } from "@/features/drops/components/drop-form"
import { DropStatusManager } from "@/features/drops/components/drop-status-manager"
import { DropProductManager } from "@/features/drops/components/drop-product-manager"
import { DropLifecycleOverview } from "@/features/drops/components/drop-lifecycle-overview"
import { updateDropAction } from "@/features/drops/actions/drops-actions"
import { DropReconciliationPanel } from "@/features/drops/components/drop-reconciliation"
import { ProductionWorkspace } from "@/features/drops/components/production-workspace"

type DropDetailPageProps = {
  params: Promise<{ id: string }>
}

export default async function DropDetailPage({
  params,
}: DropDetailPageProps) {
  const { id } = await params
  const [token, admin] = await Promise.all([requireAdminToken(), requireAdminUser()])
  const permissions = admin.permissions ?? []
  const hasPermission = (permission: string) => permissions.includes(permission)

  // Fetch drop detail (includes products) and catalog products (for picker)
  const [dropDetail, catalogProducts] = await Promise.all([
    getDrop(token, id).catch((error) => {
      if (error instanceof ApiError && error.status === 404) return null
      throw error
    }),
    listProducts(token),
  ])

  if (!dropDetail) {
    notFound()
  }

  const reconciliation = dropDetail.status === "closed" && hasPermission("drops.finalize")
    ? await getDropReconciliation(token, id)
    : null
  const productionPlan = hasPermission("drops.production.manage") && ["production_pending", "in_production", "production_complete", "archived"].includes(dropDetail.status)
    ? await getActiveProductionPlan(token, id).catch((error) => {
        if (error instanceof ApiError && error.status === 404) return null
        throw error
      })
    : null
  const [batches, vendors] = productionPlan
    ? await Promise.all([
        listProductionBatches(token, productionPlan.id),
        listVendors(token),
      ])
    : [[], []]

  const updateAction = updateDropAction.bind(null, id)

  return (
    <>
      <PageHeader
        title={`${dropDetail.name} (${dropDetail.code})`}
        description="Set the customer promise, select exact preorder variants, and lock commercial terms before opening the drop."
        actions={
          <Button variant="outline" render={<Link href="/admin/drops" />}>
            <ChevronLeftIcon aria-hidden />
            Back to drops
          </Button>
        }
      />

      <div className="grid items-start gap-6 p-4 sm:p-6 xl:grid-cols-[minmax(0,1fr)_24rem]">
        <div className="space-y-6">
          <Card>
            <CardHeader className="border-b pb-4">
              <CardTitle className="text-base font-semibold">
                Drop lifecycle
              </CardTitle>
            </CardHeader>
            <CardContent className="grid gap-5 pt-5">
              <DropLifecycleOverview
                drop={dropDetail}
                catalogProducts={catalogProducts}
              />
              <DropStatusManager
                dropId={dropDetail.id}
                currentStatus={dropDetail.status}
                permissions={permissions}
                legacyLifecycle={dropDetail.legacy_lifecycle}
              />
            </CardContent>
          </Card>

          {reconciliation && (
            <Card>
              <CardHeader className="border-b pb-4"><CardTitle className="text-base font-semibold">Close reconciliation</CardTitle></CardHeader>
              <CardContent className="pt-5"><DropReconciliationPanel dropId={id} reconciliation={reconciliation} /></CardContent>
            </Card>
          )}

          {productionPlan && (
            <Card>
              <CardHeader className="border-b pb-4"><CardTitle className="text-base font-semibold">Production operations</CardTitle></CardHeader>
              <CardContent className="pt-5"><ProductionWorkspace dropId={id} plan={productionPlan} batches={batches} vendors={vendors} /></CardContent>
            </Card>
          )}

          <Card>
            <CardHeader className="border-b pb-4 flex flex-row items-center justify-between">
              <CardTitle className="text-base font-semibold">
                Preorder Assortment
              </CardTitle>
              <span className="text-xs text-muted-foreground bg-muted px-2 py-0.5 rounded font-mono">
                {dropDetail.products?.length || 0} product(s)
              </span>
            </CardHeader>
            <CardContent className="pt-6">
              <DropProductManager
                dropId={dropDetail.id}
                dropStatus={dropDetail.status}
                dropProducts={dropDetail.products || []}
                catalogProducts={catalogProducts}
                canRestoreReadyStock={hasPermission("drops.ready_stock.restore") && ["production_pending", "in_production", "production_complete", "archived", "cancelled"].includes(dropDetail.status)}
              />
            </CardContent>
          </Card>
        </div>

        <div className="xl:sticky xl:top-20">
          <Card>
            <CardHeader className="border-b pb-4">
              <CardTitle className="text-base font-semibold">
                Customer promise
              </CardTitle>
            </CardHeader>
            <CardContent className="pt-6">
              <DropForm
                action={updateAction}
                drop={dropDetail}
                mode="edit"
              />
            </CardContent>
          </Card>
        </div>
      </div>
    </>
  )
}
