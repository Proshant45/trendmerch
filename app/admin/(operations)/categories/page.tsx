import { PageHeader } from "@/components/admin/page-header"
import { Card, CardContent } from "@/components/ui/card"
import { CategoryManager } from "@/features/catalog/components/category-manager"
import { listCategories } from "@/lib/api/catalog"
import { requireAdminToken } from "@/lib/auth/session"

export default async function AdminCategoriesPage() {
  const token = await requireAdminToken()
  const categories = await listCategories(token).catch(() => [])

  return (
    <>
      <PageHeader
        title="Categories"
        description="Organize your product catalog by creating and managing category slugs and sort orders."
      />

      <div className="grid gap-6 p-4 sm:p-6">
        <Card className="rounded-md">
          <CardContent className="pt-6">
            <CategoryManager categories={categories} />
          </CardContent>
        </Card>
      </div>
    </>
  )
}
