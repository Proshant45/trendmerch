import { ArrowUpRightIcon } from "lucide-react"
import Link from "next/link"

import { Button } from "@/components/ui/button"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import type { InventoryVariant } from "@/lib/api/inventory"
import { formatBDT } from "@/lib/format/money"

function StockState({ variant }: { variant: InventoryVariant }) {
  if (!variant.variant_active) {
    return <span className="text-xs font-medium text-muted-foreground">Inactive</span>
  }
  if (variant.reserved_quantity > variant.on_hand_quantity) {
    return <span className="text-xs font-semibold text-destructive">Shortage</span>
  }
  if (variant.available_quantity === 0) {
    return <span className="text-xs font-medium text-muted-foreground">Out of stock</span>
  }
  if (variant.available_quantity <= 5) {
    return <span className="text-xs font-semibold text-amber-700">Low stock</span>
  }
  return <span className="text-xs font-semibold text-emerald-700">In stock</span>
}

export function AllVariantsList({ variants }: { variants: InventoryVariant[] }) {
  return (
    <>
      <div className="grid gap-3 md:hidden">
        {variants.map((variant) => (
          <article key={variant.variant_id} className="grid gap-3 rounded-md border bg-card p-4">
            <div className="flex items-start justify-between gap-3">
              <div className="min-w-0">
                <Link href={`/admin/products/${variant.product_id}?tab=variants`} className="block truncate font-semibold hover:underline">{variant.product_name}</Link>
                <span className="font-mono text-xs text-muted-foreground" translate="no">{variant.sku || "SKU pending"}</span>
              </div>
              <StockState variant={variant} />
            </div>
            <p className="text-sm">{variant.combination}</p>
            <dl className="grid grid-cols-4 gap-2 rounded-md bg-muted/50 p-3 text-center">
              <div><dt className="text-xs font-semibold uppercase text-muted-foreground">Price</dt><dd className="mt-1 text-sm font-semibold">{formatBDT(variant.resolved_price)}</dd></div>
              <div><dt className="text-xs font-semibold uppercase text-muted-foreground">On Hand</dt><dd className="mt-1 font-semibold tabular-nums">{variant.on_hand_quantity}</dd></div>
              <div><dt className="text-xs font-semibold uppercase text-muted-foreground">Reserved</dt><dd className="mt-1 font-semibold tabular-nums">{variant.reserved_quantity}</dd></div>
              <div><dt className="text-xs font-semibold uppercase text-muted-foreground">Available</dt><dd className="mt-1 font-semibold tabular-nums">{variant.available_quantity}</dd></div>
            </dl>
            <Button variant="outline" size="sm" className="w-full" render={<Link href={`/admin/products/${variant.product_id}?tab=variants`} />}>Manage Variant <ArrowUpRightIcon aria-hidden="true" /></Button>
          </article>
        ))}
        {variants.length === 0 && <div className="rounded-md border border-dashed p-8 text-center text-sm text-muted-foreground">No variants match these filters.</div>}
      </div>
      <div className="hidden overflow-x-auto rounded-md border bg-background md:block">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>Product & SKU</TableHead>
            <TableHead>Combination</TableHead>
            <TableHead>Price</TableHead>
            <TableHead className="text-right">On Hand</TableHead>
            <TableHead className="text-right">Reserved</TableHead>
            <TableHead className="text-right">Available</TableHead>
            <TableHead>Stock Status</TableHead>
            <TableHead className="text-right">Action</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {variants.map((variant) => (
            <TableRow key={variant.variant_id}>
              <TableCell className="min-w-52">
                <Link
                  href={`/admin/products/${variant.product_id}?tab=variants`}
                  className="block font-medium hover:underline"
                >
                  {variant.product_name}
                </Link>
                <span className="font-mono text-xs text-muted-foreground" translate="no">
                  {variant.sku || "SKU pending"}
                </span>
              </TableCell>
              <TableCell className="max-w-80 break-words text-sm">
                {variant.combination}
              </TableCell>
              <TableCell className="tabular-nums">{formatBDT(variant.resolved_price)}</TableCell>
              <TableCell className="text-right tabular-nums">{variant.on_hand_quantity}</TableCell>
              <TableCell className="text-right tabular-nums">{variant.reserved_quantity}</TableCell>
              <TableCell className="text-right font-semibold tabular-nums">
                {variant.available_quantity}
              </TableCell>
              <TableCell><StockState variant={variant} /></TableCell>
              <TableCell className="text-right">
                <Button
                  variant="outline"
                  size="sm"
                  render={<Link href={`/admin/products/${variant.product_id}?tab=variants`} />}
                >
                  Manage <ArrowUpRightIcon aria-hidden="true" />
                </Button>
              </TableCell>
            </TableRow>
          ))}
          {variants.length === 0 && (
            <TableRow>
              <TableCell colSpan={8} className="h-28 text-center text-muted-foreground">
                No variants match these filters.
              </TableCell>
            </TableRow>
          )}
        </TableBody>
      </Table>
      </div>
    </>
  )
}
