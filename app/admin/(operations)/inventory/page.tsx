import { PageHeader } from "@/components/admin/page-header"
import { InventoryManager } from "@/features/inventory/components/inventory-manager"
import { listProducts } from "@/lib/api/catalog"
import { getInventoryReconciliation } from "@/lib/api/inventory"
import { requireAdminToken } from "@/lib/auth/session"

export default async function AdminInventoryPage() {
  const token = await requireAdminToken()
  const [products, reconciliation] = await Promise.all([
    listProducts(token).catch(() => []),
    getInventoryReconciliation(token).catch(() => null),
  ])
  return <><PageHeader title="Inventory" description="Post auditable stock movements and verify cached balances against the inventory ledger." /><div className="p-4 sm:p-6"><InventoryManager products={products} discrepancies={reconciliation?.discrepancies ?? []} reconciliationAvailable={reconciliation !== null} /></div></>
}
