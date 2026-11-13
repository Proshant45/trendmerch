import { FilterRow, type FilterField } from "@/components/admin/filter-row"
import { PageHeader } from "@/components/admin/page-header"
import { PaginationControls } from "@/components/admin/pagination-controls"
import { AllVariantsList } from "@/features/catalog/components/all-variants-list"
import { listInventoryVariants } from "@/lib/api/inventory"
import { requireAdminToken } from "@/lib/auth/session"

type PageProps = { searchParams: Promise<Record<string, string | string[] | undefined>> }

function first(value: string | string[] | undefined) {
  return Array.isArray(value) ? value[0] : value
}

export default async function AdminVariantsPage({ searchParams }: PageProps) {
  const params = await searchParams
  const search = first(params.search)
  const stock = first(params.stock)
  const active = first(params.active)
  const page = Math.max(1, Number(first(params.page)) || 1)
  const token = await requireAdminToken()
  const result = await listInventoryVariants(token, { search, stock, active, page, limit: 50 })

  const fields: FilterField[] = [
    { type: "text", name: "search", label: "Search", placeholder: "Product, SKU, or option value…", defaultValue: search },
    { type: "select", name: "stock", label: "Stock", placeholder: "All stock states", defaultValue: stock, options: [
      { value: "available", label: "Available" },
      { value: "low", label: "Low stock" },
      { value: "out", label: "Out of stock" },
      { value: "shortage", label: "Shortage" },
    ] },
    { type: "select", name: "active", label: "Variant status", placeholder: "Active & inactive", defaultValue: active, options: [
      { value: "true", label: "Active" },
      { value: "false", label: "Inactive" },
    ] },
  ]

  return (
    <>
      <PageHeader
        title="Variants"
        description="Review generated product combinations and their live inventory balances."
      />
      <div className="grid gap-4 p-4 sm:p-6">
        <FilterRow action="/admin/variants" fields={fields} resetUrl="/admin/variants" />
        <div className="flex items-center justify-between text-sm text-muted-foreground">
          <span>{result.total} variants</span>
          <span>Stock is sourced from the inventory ledger.</span>
        </div>
        <AllVariantsList variants={result.data} />
        <PaginationControls page={result.page} limit={result.limit} total={result.total} pathname="/admin/variants" query={{ search, stock, active }} />
      </div>
    </>
  )
}
