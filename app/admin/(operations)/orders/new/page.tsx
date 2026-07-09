import { PageHeader } from "@/components/admin/page-header"
import { OrderForm } from "@/features/orders/components/order-form"
import { listProducts } from "@/lib/api/catalog"
import { listDrops } from "@/lib/api/drops"
import { requireAdminToken } from "@/lib/auth/session"

export default async function AdminNewOrderPage() {
  const token = await requireAdminToken()

  // Preload all active products and live drops to feed the selector builder
  const products = await listProducts(token, { status: "active" }).catch(() => [])
  const drops = await listDrops(token).catch(() => [])

  return (
    <div className="space-y-6">
      <PageHeader title="Create Manual Order" />

      <OrderForm
        products={products}
        drops={drops}
        token={token}
      />
    </div>
  )
}
