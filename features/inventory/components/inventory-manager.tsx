"use client"

import { AlertTriangleIcon, CheckCircle2Icon, PackagePlusIcon } from "lucide-react"
import { useState, useTransition } from "react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Field, FieldDescription, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { adjustInventoryAction } from "@/features/inventory/actions/inventory-actions"
import { INVENTORY_REASONS, type InventoryDiscrepancy } from "@/lib/api/inventory"
import type { Product, ProductVariant } from "@/lib/domain/catalog"

type VariantChoice = ProductVariant & { productName: string }

const selectClassName =
  "h-9 w-full rounded-lg border border-input bg-transparent px-2.5 text-sm outline-none transition-colors focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 disabled:opacity-50"

export function InventoryManager({
  products,
  discrepancies,
  reconciliationAvailable,
}: {
  products: Product[]
  discrepancies: InventoryDiscrepancy[]
  reconciliationAvailable: boolean
}) {
  const variants: VariantChoice[] = products.flatMap((product) =>
    (product.variants ?? []).map((variant) => ({
      ...variant,
      productName: product.name,
    }))
  )
  const [variantId, setVariantId] = useState(variants[0]?.id ?? "")
  const [quantity, setQuantity] = useState("")
  const [reason, setReason] = useState<(typeof INVENTORY_REASONS)[number]>("restock")
  const [note, setNote] = useState("")
  const [isPending, startTransition] = useTransition()

  function submit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault()
    startTransition(async () => {
      const result = await adjustInventoryAction({
        variant_id: variantId,
        quantity_delta: quantity,
        reason,
        note,
      })
      if (!result.ok) {
        toast.error(result.message)
        return
      }
      setQuantity("")
      setNote("")
      toast.success(
        `Balance updated: ${result.balance.on_hand_quantity} on hand, ${result.balance.reserved_quantity} reserved.`
      )
    })
  }

  return (
    <div className="grid gap-6 xl:grid-cols-[minmax(0,1fr)_minmax(420px,0.8fr)]">
      <Card className="rounded-md">
        <CardHeader className="border-b">
          <CardTitle className="flex items-center gap-2 text-base">
            <PackagePlusIcon className="size-4 text-orange-600" aria-hidden />
            Post stock movement
          </CardTitle>
        </CardHeader>
        <CardContent className="pt-6">
          <form onSubmit={submit}>
            <FieldGroup>
              <Field>
                <FieldLabel htmlFor="inventory-variant">Product variant</FieldLabel>
                <select
                  id="inventory-variant"
                  className={selectClassName}
                  value={variantId}
                  onChange={(event) => setVariantId(event.target.value)}
                  required
                >
                  {variants.map((variant) => (
                    <option key={variant.id} value={variant.id}>
                      {variant.productName} — {variant.sku || variant.id}
                    </option>
                  ))}
                </select>
                <FieldDescription>Movements are posted to the default inventory location.</FieldDescription>
              </Field>

              <div className="grid gap-4 sm:grid-cols-2">
                <Field>
                  <FieldLabel htmlFor="inventory-quantity">Quantity change</FieldLabel>
                  <Input
                    id="inventory-quantity"
                    type="number"
                    value={quantity}
                    onChange={(event) => setQuantity(event.target.value)}
                    placeholder="20 or -2"
                    required
                  />
                </Field>
                <Field>
                  <FieldLabel htmlFor="inventory-reason">Reason</FieldLabel>
                  <select
                    id="inventory-reason"
                    className={selectClassName}
                    value={reason}
                    onChange={(event) => setReason(event.target.value as typeof reason)}
                  >
                    {INVENTORY_REASONS.map((item) => (
                      <option key={item} value={item}>
                        {item.replaceAll("_", " ")}
                      </option>
                    ))}
                  </select>
                </Field>
              </div>

              <Field>
                <FieldLabel htmlFor="inventory-note">Audit note</FieldLabel>
                <Input
                  id="inventory-note"
                  value={note}
                  onChange={(event) => setNote(event.target.value)}
                  placeholder="Supplier receipt or correction details"
                />
                <FieldDescription>Required for corrections, damage, and loss.</FieldDescription>
              </Field>

              <div className="flex justify-end border-t pt-4">
                <Button disabled={isPending || variants.length === 0}>
                  {isPending ? "Posting…" : "Post movement"}
                </Button>
              </div>
            </FieldGroup>
          </form>
        </CardContent>
      </Card>

      <Card className="rounded-md">
        <CardHeader className="border-b">
          <CardTitle className="text-base">Ledger reconciliation</CardTitle>
        </CardHeader>
        <CardContent className="p-0">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Variant</TableHead>
                <TableHead>On hand</TableHead>
                <TableHead>Reserved</TableHead>
                <TableHead className="text-right">Next action</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {!reconciliationAvailable && (
                <TableRow>
                  <TableCell colSpan={4} className="h-28 text-center text-destructive">
                    <AlertTriangleIcon className="mx-auto mb-2 size-5" aria-hidden />
                    Reconciliation is unavailable. No balance assertion was made.
                  </TableCell>
                </TableRow>
              )}
              {reconciliationAvailable && discrepancies.length === 0 && (
                <TableRow>
                  <TableCell colSpan={4} className="h-28 text-center text-muted-foreground">
                    <CheckCircle2Icon className="mx-auto mb-2 size-5 text-emerald-600" aria-hidden />
                    All balances reconcile.
                  </TableCell>
                </TableRow>
              )}
              {discrepancies.map((row) => {
                const variant = variants.find((item) => item.id === row.VariantID)
                return (
                  <TableRow key={`${row.VariantID}-${row.LocationID}`}>
                    <TableCell>
                      <span className="block font-medium">{variant?.productName ?? "Unknown product"}</span>
                      <span className="font-mono text-xs text-muted-foreground">
                        {variant?.sku || row.VariantID}
                      </span>
                    </TableCell>
                    <TableCell>{row.CachedOnHand} / {row.MovementOnHand}</TableCell>
                    <TableCell>{row.CachedReserved} / {row.ActiveReserved}</TableCell>
                    <TableCell className="text-right">
                      <Button
                        type="button"
                        variant="outline"
                        size="sm"
                        disabled={!variant}
                        onClick={() => setVariantId(row.VariantID)}
                      >
                        {variant ? "Prepare correction" : "Unavailable"}
                      </Button>
                    </TableCell>
                  </TableRow>
                )
              })}
            </TableBody>
          </Table>
        </CardContent>
      </Card>
    </div>
  )
}
