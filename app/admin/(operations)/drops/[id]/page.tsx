import { ChevronLeftIcon } from "lucide-react"
import Link from "next/link"
import { notFound } from "next/navigation"

import { PageHeader } from "@/components/admin/page-header"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { getDrop } from "@/lib/api/drops"
import { listProducts } from "@/lib/api/catalog"
import { requireAdminToken } from "@/lib/auth/session"
import { DropForm } from "@/features/drops/components/drop-form"
import { DropStatusManager } from "@/features/drops/components/drop-status-manager"
import { DropProductManager } from "@/features/drops/components/drop-product-manager"
import { updateDropAction } from "@/features/drops/actions/drops-actions"

type DropDetailPageProps = {
  params: Promise<{ id: string }>
}

export default async function DropDetailPage({
  params,
}: DropDetailPageProps) {
  const { id } = await params
  const token = await requireAdminToken()

  // Fetch drop detail (includes products) and catalog products (for picker)
  const [dropDetail, catalogProducts] = await Promise.all([
    getDrop(token, id).catch(() => null),
    listProducts(token).catch(() => []),
  ])

  if (!dropDetail) {
    notFound()
  }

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

      <div className="grid gap-6 p-4 sm:p-6 lg:grid-cols-3">
        {/* Drop Lifecycle & Products section (takes 2 cols on lg) */}
        <div className="lg:col-span-2 space-y-6">
          {/* Status transitions card */}
          <Card className="rounded-md">
            <CardHeader className="border-b pb-4">
              <CardTitle className="text-base font-semibold">
                Lifecycle Control
              </CardTitle>
            </CardHeader>
            <CardContent className="pt-4 pb-4">
              <DropStatusManager
                dropId={dropDetail.id}
                currentStatus={dropDetail.status}
              />
            </CardContent>
          </Card>

          {/* Assortment card */}
          <Card className="rounded-md">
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
              />
            </CardContent>
          </Card>
        </div>

        {/* Drop Details Sidebar (takes 1 col on lg) */}
        <div>
          <Card className="rounded-md">
            <CardHeader className="border-b pb-4">
              <CardTitle className="text-base font-semibold">
                Drop Details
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
