import { PageHeader } from "@/components/admin/page-header"
import { OrderForm } from "@/features/orders/components/order-form"
import { listProducts } from "@/lib/api/catalog"
import { listDrops } from "@/lib/api/drops"
import { requireAdminToken } from "@/lib/auth/session"

type AdminNewOrderPageProps = {
  searchParams: Promise<Record<string, string | string[] | undefined>>
}

function firstParam(value: string | string[] | undefined) {
  return Array.isArray(value) ? value[0] : value
}

export default async function AdminNewOrderPage({ searchParams }: AdminNewOrderPageProps) {
  const params = await searchParams
  const initialOrderType = firstParam(params.type) === "preorder" ? "preorder" : "ready_stock"
  const initialDropId = initialOrderType === "preorder" ? firstParam(params.drop) ?? "" : ""
  const token = await requireAdminToken()

  // Preload all active products and live drops to feed the selector builder
  const products = await listProducts(token, { status: "active" }).catch(() => [])
  const drops = await listDrops(token).catch(() => [])

  return (
    <div className="space-y-6">
      <PageHeader title={initialOrderType === "preorder" ? "Add Preorder" : "Create Manual Order"} />

      <OrderForm
        products={products}
        drops={drops}
        token={token}
        initialOrderType={initialOrderType}
        initialDropId={initialDropId}
      />
    </div>
  )
}
