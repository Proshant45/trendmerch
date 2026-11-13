import { BadgePercentIcon, ChevronLeftIcon, FileTextIcon, ImageIcon, ListTreeIcon, Settings2Icon, SlidersHorizontalIcon } from "lucide-react"
import Link from "next/link"
import { notFound } from "next/navigation"

import { PageHeader } from "@/components/admin/page-header"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { updateProductAction } from "@/features/catalog/actions/catalog-actions"
import { DeleteProductButton } from "@/features/catalog/components/delete-product-button"
import { GeneratedVariantsTable } from "@/features/catalog/components/generated-variants-table"
import { ProductForm } from "@/features/catalog/components/product-form"
import { ProductImageManager } from "@/features/catalog/components/product-image-manager"
import { ProductOptionsManager } from "@/features/catalog/components/product-options-manager"
import { ProductContentManager } from "@/features/catalog/components/product-content-manager"
import { ProductSpecificationsManager } from "@/features/catalog/components/product-specifications-manager"
import { ProductSaleManager } from "@/features/catalog/components/product-sale-manager"
import { SellingModeManager } from "@/features/catalog/components/selling-mode-manager"
import { getProduct, listCategories } from "@/lib/api/catalog"
import { ApiError } from "@/lib/api/client"
import { listInventoryVariants } from "@/lib/api/inventory"
import { requireAdminToken } from "@/lib/auth/session"
import { cn } from "@/lib/utils"

type PageProps = {
  params: Promise<{ id: string }>
  searchParams: Promise<{ tab?: string }>
}

const tabs = [
  { id: "variants", label: "Options & Variants", icon: ListTreeIcon },
  { id: "details", label: "Product Details", icon: Settings2Icon },
  { id: "specifications", label: "Specifications", icon: SlidersHorizontalIcon },
  { id: "images", label: "Images", icon: ImageIcon },
  { id: "content", label: "Storefront Content", icon: FileTextIcon },
  { id: "sales", label: "Special Sales", icon: BadgePercentIcon },
] as const

function isEffectivelyActive(categoryId: string, categories: Awaited<ReturnType<typeof listCategories>>) {
  const byId = new Map(categories.map((category) => [category.id, category]))
  const visited = new Set<string>()
  let current = byId.get(categoryId)
  if (!current) return false
  while (current) {
    if (visited.has(current.id) || current.status !== "active") return false
    visited.add(current.id)
    current = current.parent_category_id ? byId.get(current.parent_category_id) : undefined
  }
  return true
}

export default async function ProductDetailPage({ params, searchParams }: PageProps) {
  const { id } = await params
  const requestedTab = (await searchParams).tab
  const activeTab = tabs.some((tab) => tab.id === requestedTab) ? requestedTab : "variants"
  const token = await requireAdminToken()
  const [productResult, categories, inventoryResult] = await Promise.all([
    getProduct(token, id).then((data) => ({ data, error: null as unknown })).catch((error: unknown) => ({ data: null, error })),
    listCategories(token),
    listInventoryVariants(token, { product_id: id, limit: 100 }).then((data) => ({ data, error: false })).catch(() => ({ data: null, error: true })),
  ])
  if (!productResult.data) {
    if (productResult.error instanceof ApiError && productResult.error.status === 404) notFound()
    throw productResult.error
  }
  const product = productResult.data
  const inventory = inventoryResult.data
  const readiness = [
    { label: "Category Assignment", ready: isEffectivelyActive(product.category_id, categories) },
    { label: "Primary Image", ready: Boolean(product.images?.some((image) => image.is_primary)) },
    { label: "Sellable Variant", ready: Boolean(inventory?.data.some((variant) => variant.variant_active && variant.resolved_price >= 0)) },
  ]
  const availableStock = inventory?.data.reduce(
    (total, variant) => total + Math.max(0, variant.on_hand_quantity - variant.reserved_quantity),
    0,
  ) ?? 0

  return (
    <>
      <PageHeader
        title={product.name}
        description={`${product.product_code}${inventory ? ` · ${inventory.total} generated variant${inventory.total === 1 ? "" : "s"}` : " · Inventory unavailable"}`}
        actions={
          <div className="flex items-center gap-2">
            <Button variant="outline" render={<Link href="/admin/products" />}>
              <ChevronLeftIcon aria-hidden="true" /> Back
            </Button>
            <DeleteProductButton productId={product.id} />
          </div>
        }
      />

      <div className="grid gap-5 p-4 sm:p-6">
        <SellingModeManager productId={product.id} mode={product.selling_mode} status={product.status} availableStock={availableStock} />
        <div className="grid gap-3 sm:grid-cols-3" aria-label="Product readiness">
          {readiness.map((item) => (
            <div key={item.label} className="flex items-center justify-between rounded-md border bg-card px-4 py-3 text-sm">
              <span className="text-muted-foreground">{item.label}</span>
              <span className={item.ready ? "font-semibold text-emerald-700" : "font-semibold text-amber-700"}>
                {item.ready ? "Ready" : "Required"}
              </span>
            </div>
          ))}
        </div>
        <nav className="flex gap-1 border-b" aria-label="Product workspace">
          {tabs.map((tab) => {
            const Icon = tab.icon
            return (
              <Link
                key={tab.id}
                href={`/admin/products/${id}?tab=${tab.id}`}
                aria-current={activeTab === tab.id ? "page" : undefined}
                className={cn(
                  "flex items-center gap-2 border-b-2 border-transparent px-4 py-3 text-sm font-medium text-muted-foreground hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50",
                  activeTab === tab.id && "border-orange-500 text-foreground"
                )}
              >
                <Icon className="size-4" aria-hidden="true" /> {tab.label}
              </Link>
            )
          })}
        </nav>

        {activeTab === "variants" && (
          <Card className="rounded-md">
            <CardHeader className="border-b">
              <CardTitle className="text-base">Options & Generated Variants</CardTitle>
            </CardHeader>
            <CardContent className="grid gap-6 pt-6">
              {inventoryResult.error || !inventory ? (
                <div className="rounded-md border border-destructive/30 bg-destructive/5 p-4 text-sm text-destructive" role="alert">
                  Variant inventory could not be loaded. Option editing is disabled because changing axes without inventory state could strand stock. Refresh and try again.
                </div>
              ) : (
                <>
                  <ProductOptionsManager productId={product.id} options={product.options ?? []} />
                  <GeneratedVariantsTable productId={product.id} variants={inventory.data} />
                </>
              )}
            </CardContent>
          </Card>
        )}

        {activeTab === "details" && (
          <Card className="max-w-3xl rounded-md">
            <CardHeader className="border-b"><CardTitle className="text-base">Product Details</CardTitle></CardHeader>
            <CardContent className="pt-6">
              <ProductForm action={updateProductAction.bind(null, id)} categories={categories} product={product} mode="edit" />
            </CardContent>
          </Card>
        )}

        {activeTab === "images" && (
          <Card className="rounded-md">
            <CardHeader className="border-b"><CardTitle className="text-base">Product Images</CardTitle></CardHeader>
            <CardContent className="pt-6">
              <ProductImageManager productId={product.id} productName={product.name} initialImages={product.images ?? []} />
            </CardContent>
          </Card>
        )}

        {activeTab === "specifications" && (
          <Card className="max-w-4xl rounded-md">
            <CardHeader className="border-b"><CardTitle className="text-base">Specifications</CardTitle></CardHeader>
            <CardContent className="pt-6"><ProductSpecificationsManager productId={product.id} initialSpecifications={product.specifications ?? []} /></CardContent>
          </Card>
        )}

        {activeTab === "content" && (
          <Card className="rounded-md"><CardHeader className="border-b"><CardTitle className="text-base">Storefront Content</CardTitle></CardHeader><CardContent className="pt-6"><ProductContentManager productId={product.id} initialSections={product.content_sections ?? []} /></CardContent></Card>
        )}

        {activeTab === "sales" && (
          <Card className="rounded-md"><CardHeader className="border-b"><CardTitle className="text-base">Special Sales</CardTitle></CardHeader><CardContent className="pt-6"><ProductSaleManager productId={product.id} variants={product.variants ?? []} initialSales={product.sales ?? []} /></CardContent></Card>
        )}
      </div>
    </>
  )
}
