import Link from "next/link"
import { ChevronLeftIcon } from "lucide-react"

import { PageHeader } from "@/components/admin/page-header"
import { Button } from "@/components/ui/button"
import { Card, CardContent } from "@/components/ui/card"
import { createProductAction } from "@/features/catalog/actions/catalog-actions"
import { ProductForm } from "@/features/catalog/components/product-form"
import { listCategories } from "@/lib/api/catalog"
import { requireAdminToken } from "@/lib/auth/session"

export default async function NewProductPage() {
  const token = await requireAdminToken()
  const categories = await listCategories(token).catch(() => [])

  return (
    <>
      <PageHeader
        title="New Product"
        description="Create a new product catalog item. You will configure variants after creating the base product."
        actions={
          <Button variant="outline" render={<Link href="/admin/products" />}>
            <ChevronLeftIcon aria-hidden />
            Back to products
          </Button>
        }
      />

      <div className="mx-auto max-w-3xl p-4 sm:p-6 w-full">
        <Card className="rounded-md">
          <CardContent className="pt-6">
            <ProductForm
              action={createProductAction}
              categories={categories}
              mode="create"
            />
          </CardContent>
        </Card>
      </div>
    </>
  )
}
