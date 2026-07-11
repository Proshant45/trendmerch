import { FilterRow, type FilterField } from "@/components/admin/filter-row"
import { PageHeader } from "@/components/admin/page-header"
import { PaginationControls } from "@/components/admin/pagination-controls"
import { InventoryManager } from "@/features/inventory/components/inventory-manager"
import { getInventoryReconciliation, listInventoryVariants } from "@/lib/api/inventory"
import { requireAdminToken } from "@/lib/auth/session"

type PageProps = { searchParams: Promise<Record<string, string | string[] | undefined>> }

function first(value: string | string[] | undefined) {
  return Array.isArray(value) ? value[0] : value
}

export default async function AdminInventoryPage({ searchParams }: PageProps) {
  const params = await searchParams
  const search = first(params.search)
  const stock = first(params.stock)
  const page = Math.max(1, Number(first(params.page)) || 1)
  const token = await requireAdminToken()
  const [variants, reconciliation] = await Promise.all([
    listInventoryVariants(token, { search, stock, page, limit: 50 }),
    getInventoryReconciliation(token).catch(() => null),
  ])
  const fields: FilterField[] = [
    { type: "text", name: "search", label: "Search", placeholder: "Product, SKU, or option value…", defaultValue: search },
    { type: "select", name: "stock", label: "Stock", placeholder: "All stock states", defaultValue: stock, options: [
      { value: "available", label: "Available" },
      { value: "low", label: "Low stock" },
      { value: "out", label: "Out of stock" },
      { value: "shortage", label: "Shortage" },
    ] },
  ]

  return (
    <>
      <PageHeader title="Inventory" description="Review live stock balances and post auditable movements." />
      <div className="grid gap-4 p-4 sm:p-6">
        <FilterRow action="/admin/inventory" fields={fields} resetUrl="/admin/inventory" />
        <div className="text-sm text-muted-foreground">{variants.total} variants</div>
        <InventoryManager
          variants={variants.data}
          discrepancies={reconciliation?.discrepancies ?? []}
          reconciliationAvailable={reconciliation !== null}
        />
        <PaginationControls page={variants.page} limit={variants.limit} total={variants.total} pathname="/admin/inventory" query={{ search, stock }} />
      </div>
    </>
  )
}
