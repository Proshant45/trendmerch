import { EyeIcon, PlusIcon } from "lucide-react"
import Link from "next/link"

import { PageHeader } from "@/components/admin/page-header"
import { ProductStatusBadge } from "@/components/admin/status-badge"
import { FilterRow, type FilterField } from "@/components/admin/filter-row"
import { Button } from "@/components/ui/button"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { listCategories, listProducts } from "@/lib/api/catalog"
import { requireAdminToken } from "@/lib/auth/session"
import {
  PRODUCT_STATUSES,
  productStatusLabels,
  buildCategoryTree,
  getCategoryPath,
  type ProductStatus,
} from "@/lib/domain/catalog"
import { formatDateTime } from "@/lib/format/date"
import { formatBDT } from "@/lib/format/money"

type ProductsPageProps = {
  searchParams: Promise<Record<string, string | string[] | undefined>>
}

function firstParam(value: string | string[] | undefined) {
  return Array.isArray(value) ? value[0] : value
}

function formatSellingMode(sellingMode: string | undefined) {
  return sellingMode?.replaceAll("_", " ") ?? "Not reported"
}

export default async function AdminProductsPage({
  searchParams,
}: ProductsPageProps) {
  const params = await searchParams
  const categoryIdParam = firstParam(params.category_id)
  const statusParam = firstParam(params.status)

  const token = await requireAdminToken()

  // Fetch data
  const [categories, products] = await Promise.all([
    listCategories(token).catch(() => []),
    listProducts(token, {
      category_id: categoryIdParam || undefined,
      status:
        statusParam && PRODUCT_STATUSES.includes(statusParam as ProductStatus)
          ? (statusParam as ProductStatus)
          : undefined,
    }).catch(() => []),
  ])

  const treeCategories = buildCategoryTree(categories)

  const categoryOptions = treeCategories.map((cat) => ({
    value: cat.id,
    label: `${"\u00A0".repeat(cat.depth * 2)}${cat.depth > 0 ? "└─ " : ""}${cat.name}`,
  }))

  const filterFields: FilterField[] = [
    {
      type: "select",
      name: "category_id",
      label: "Category",
      placeholder: "All categories",
      options: categoryOptions,
      defaultValue: categoryIdParam,
    },
    {
      type: "select",
      name: "status",
      label: "Status",
      placeholder: "All statuses",
      options: PRODUCT_STATUSES.map((status) => ({
        value: status,
        label: productStatusLabels[status],
      })),
      defaultValue: statusParam,
    },
  ]

  return (
    <>
      <PageHeader
        title="Products"
        description="Manage the TrendMerch product catalog and configure variants."
        actions={
          <Button size="sm" className="font-semibold gap-1.5" render={<Link href="/admin/products/new" />}>
            <PlusIcon className="size-4" /> New Product
          </Button>
        }
      />

      <div className="grid gap-4 p-4 sm:p-6">
        <FilterRow
          action="/admin/products"
          fields={filterFields}
          resetUrl="/admin/products"
        />

        <div className="overflow-hidden rounded-xl border border-border/60 shadow-sm bg-card">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Slug</TableHead>
                <TableHead>Product Name</TableHead>
                <TableHead>Category</TableHead>
                <TableHead>Base Price</TableHead>
                <TableHead>Status</TableHead>
                <TableHead>Selling mode</TableHead>
                <TableHead>Variants</TableHead>
                <TableHead>Created At</TableHead>
                <TableHead className="text-right">Next action</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {products.map((product) => (
                <TableRow key={product.id}>
                  <TableCell className="font-mono text-xs max-w-[150px] truncate" title={product.slug}>
                    {product.slug}
                  </TableCell>
                  <TableCell className="font-medium">{product.name}</TableCell>
                  <TableCell className="text-sm font-medium">
                    {getCategoryPath(product.category_id, categories) || "Unknown"}
                  </TableCell>
                  <TableCell className="font-medium">{formatBDT(product.base_price)}</TableCell>
                  <TableCell>
                    <ProductStatusBadge status={product.status} />
                  </TableCell>
                  <TableCell className="text-sm font-medium capitalize">
                    {formatSellingMode(product.selling_mode)}
                  </TableCell>
                  <TableCell>
                    {product.variants ? product.variants.length : 0} variants
                  </TableCell>
                  <TableCell>{formatDateTime(product.created_at)}</TableCell>
                  <TableCell>
                    <div className="flex justify-end gap-2">
                      <Button
                        variant="outline"
                        size="sm"
                        render={<Link href={`/admin/products/${product.id}`} />}
                      >
                        <EyeIcon aria-hidden className="mr-1 size-3" />
                        View / Manage
                      </Button>
                    </div>
                  </TableCell>
                </TableRow>
              ))}

              {products.length === 0 && (
                <TableRow>
                  <TableCell
                    colSpan={9}
                    className="h-24 text-center text-muted-foreground"
                  >
                    No products found.
                  </TableCell>
                </TableRow>
              )}
            </TableBody>
          </Table>
        </div>
      </div>
    </>
  )
}
