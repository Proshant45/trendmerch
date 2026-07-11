import { PageHeader } from "@/components/admin/page-header"
import { AccessDenied } from "@/components/admin/access-denied"
import { Card, CardContent } from "@/components/ui/card"
import { CategoryManager } from "@/features/catalog/components/category-manager"
import { listCategories } from "@/lib/api/catalog"
import { requireAdminToken } from "@/lib/auth/session"
import { ApiError } from "@/lib/api/client"
import type { Category } from "@/lib/domain/catalog"

export default async function AdminCategoriesPage() {
  const token = await requireAdminToken()
  let categories: Category[] = []
  let loadError: string | null = null
  try {
    categories = await listCategories(token)
  } catch (error) {
    loadError = error instanceof ApiError ? error.message : "The catalog API could not be reached."
  }

  return (
    <>
      <PageHeader
        title="Categories"
        description="Organize your product catalog by creating and managing category slugs and sort orders."
      />

      {loadError ? (
        <AccessDenied
          title="Categories could not be loaded"
          description={`${loadError} Sign out and back in after the permission migration has been applied.`}
        />
      ) : <div className="grid gap-6 p-4 sm:p-6">
        <Card className="rounded-md">
          <CardContent className="pt-6">
            <CategoryManager categories={categories} />
          </CardContent>
        </Card>
      </div>}
    </>
  )
}
