import { PageHeader } from "@/components/admin/page-header"
import { Card, CardContent } from "@/components/ui/card"
import { AllVariantsList } from "@/features/catalog/components/all-variants-list"
import { listProducts } from "@/lib/api/catalog"
import { requireAdminToken } from "@/lib/auth/session"

export default async function AdminVariantsPage() {
  const token = await requireAdminToken()
  
  // Fetch all products to flatten their variants
  const products = await listProducts(token).catch(() => [])

  const variants = products.flatMap((p) =>
    (p.variants || []).map((v) => ({
      ...v,
      productId: p.id,
      productName: p.name,
      productSlug: p.slug,
      basePrice: p.base_price,
    }))
  )

  return (
    <>
      <PageHeader
        title="Variants"
        description="View and search across all product variant fits, sizes, colors, and stock levels."
      />

      <div className="grid gap-6 p-4 sm:p-6">
        <Card className="rounded-md">
          <CardContent className="pt-6">
            <AllVariantsList variants={variants} />
          </CardContent>
        </Card>
      </div>
    </>
  )
}
