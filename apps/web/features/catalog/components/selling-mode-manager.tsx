"use client"

import Link from "next/link"
import { useTransition } from "react"
import { Loader2Icon } from "lucide-react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import { setProductSellingModeAction } from "@/features/catalog/actions/catalog-actions"
import type { ProductStatus, SellingMode } from "@/lib/domain/catalog"
import { canPublishReadyStock, sellingModeGuidance } from "@/lib/domain/selling-mode"

const labels: Record<SellingMode, string> = {
  ready_stock: "Ready stock",
  preorder: "Preorder",
  unavailable: "Unavailable",
}

export function SellingModeManager({
  productId,
  mode = "unavailable",
  status,
  availableStock,
}: {
  productId: string
  mode?: SellingMode
  status: ProductStatus
  availableStock: number
}) {
  const [pending, startTransition] = useTransition()
  const publishable = canPublishReadyStock({ mode, status, availableStock })

  function update(nextMode: "ready_stock" | "unavailable") {
    if (nextMode === "unavailable" && !window.confirm("Remove this product from ready-stock shopping? Existing orders are unchanged.")) return
    startTransition(async () => {
      const result = await setProductSellingModeAction(productId, nextMode)
      if (result.ok) toast.success(nextMode === "ready_stock" ? "Published as ready stock." : "Product made unavailable.")
      else toast.error(result.message)
    })
  }

  return (
    <section className="rounded-md border bg-card p-4" aria-labelledby="selling-mode-title">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <p id="selling-mode-title" className="text-xs font-medium uppercase tracking-wide text-muted-foreground">Storefront offer</p>
          <p className="mt-1 text-lg font-semibold">{labels[mode]}</p>
          <p className="mt-1 max-w-2xl text-sm text-muted-foreground">{sellingModeGuidance(mode)}</p>
        </div>
        <div className="flex flex-wrap gap-2">
          {publishable && <Button size="sm" disabled={pending} onClick={() => update("ready_stock")}>{pending && <Loader2Icon className="animate-spin" />}Publish ready stock</Button>}
          {mode === "ready_stock" && <Button size="sm" variant="outline" disabled={pending} onClick={() => update("unavailable")}>{pending && <Loader2Icon className="animate-spin" />}Make unavailable</Button>}
          {mode !== "preorder" && <Button size="sm" variant="outline" render={<Link href="/admin/drops/new" />}>Create preorder drop</Button>}
          {mode === "preorder" && <Button size="sm" variant="outline" render={<Link href="/admin/drops" />}>Manage live drop</Button>}
        </div>
      </div>
      {!publishable && mode === "unavailable" && (
        <p className="mt-3 rounded-md bg-muted px-3 py-2 text-xs text-muted-foreground">
          {status !== "active" ? "Activate the product first." : availableStock <= 0 ? "Receive inventory for an active variant before publishing ready stock." : "Ready-stock publication is currently unavailable."}
        </p>
      )}
    </section>
  )
}
