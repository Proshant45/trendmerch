"use client"

import { AlertTriangleIcon, CheckCircle2Icon, HistoryIcon } from "lucide-react"
import Link from "next/link"
import { useRouter } from "next/navigation"
import { useState, useTransition } from "react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import { Card, CardContent } from "@/components/ui/card"
import { Field, FieldDescription, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from "@/components/ui/sheet"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { Textarea } from "@/components/ui/textarea"
import { adjustInventoryAction } from "@/features/inventory/actions/inventory-actions"
import {
  INVENTORY_REASONS,
  type InventoryDiscrepancy,
  type InventoryReason,
  type InventoryVariant,
} from "@/lib/api/inventory"

const selectClassName =
  "h-9 w-full rounded-lg border border-input bg-background px-2.5 text-sm outline-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50"

const negativeReasons = new Set<InventoryReason>(["correction_decrease", "damage", "loss"])

function stockState(variant: InventoryVariant) {
  if (!variant.variant_active) return { label: "Inactive", className: "text-muted-foreground" }
  if (variant.reserved_quantity > variant.on_hand_quantity) return { label: "Shortage", className: "font-semibold text-destructive" }
  if (variant.available_quantity === 0) return { label: "Out of stock", className: "font-semibold text-foreground" }
  if (variant.available_quantity <= 5) return { label: "Low stock", className: "font-semibold text-amber-700" }
  return { label: "Available", className: "font-medium text-emerald-700" }
}

export function InventoryManager({
  variants,
  discrepancies,
  reconciliationAvailable,
}: {
  variants?: InventoryVariant[] | null
  discrepancies?: InventoryDiscrepancy[] | null
  reconciliationAvailable: boolean
}) {
  const variantList = variants ?? []
  const discrepancyList = discrepancies ?? []
  const router = useRouter()
  const [selected, setSelected] = useState<InventoryVariant | null>(null)
  const [quantity, setQuantity] = useState("")
  const [reason, setReason] = useState<InventoryReason>("restock")
  const [note, setNote] = useState("")
  const [isPending, startTransition] = useTransition()
  const numericQuantity = Math.abs(Number(quantity)) || 0
  const quantityDelta = negativeReasons.has(reason) ? -numericQuantity : numericQuantity
  const rawProjectedOnHand = (selected?.on_hand_quantity ?? 0) + quantityDelta
  const projectedOnHand = Math.max(0, rawProjectedOnHand)
  const projectedAvailable = Math.max(0, projectedOnHand - (selected?.reserved_quantity ?? 0))

  function openAdjustment(variant: InventoryVariant) {
    setSelected(variant)
    setQuantity("")
    setReason(variant.has_movements ? "restock" : "initial_stock")
    setNote("")
  }

  function submit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!selected) return
    startTransition(async () => {
      const result = await adjustInventoryAction({
        variant_id: selected.variant_id,
        quantity_delta: quantityDelta,
        reason,
        note,
      })
      if (!result.ok) {
        toast.error(result.message)
        return
      }
      toast.success("Inventory movement posted.")
      setSelected(null)
      router.refresh()
    })
  }

  return (
    <div className="grid gap-4">
      {(!reconciliationAvailable || discrepancyList.length > 0) && (
        <Card className="rounded-md border-amber-300 bg-amber-50/50">
          <CardContent className="flex items-start gap-3 py-4 text-sm">
            <AlertTriangleIcon className="mt-0.5 size-4 shrink-0 text-amber-700" aria-hidden="true" />
            <div>
              <p className="font-semibold text-amber-950">
                {reconciliationAvailable
                  ? `${discrepancyList.length} ledger mismatch${discrepancyList.length === 1 ? "" : "es"} require review.`
                  : "Ledger reconciliation is unavailable."}
              </p>
              <p className="text-amber-800">Do not assume balances are healthy until this check succeeds.</p>
            </div>
          </CardContent>
        </Card>
      )}

      {reconciliationAvailable && discrepancyList.length === 0 && (
        <div className="flex items-center gap-2 text-sm text-muted-foreground">
          <CheckCircle2Icon className="size-4 text-emerald-600" aria-hidden="true" />
          Ledger reconciliation passed.
        </div>
      )}

      <div className="grid gap-3 md:hidden">
        {variantList.map((variant) => {
          const state = stockState(variant)
          return (
            <article key={variant.variant_id} className="grid gap-3 rounded-md border bg-card p-4">
              <div className="flex items-start justify-between gap-3">
                <div className="min-w-0"><p className="truncate font-semibold">{variant.product_name}</p><span className="font-mono text-xs text-muted-foreground" translate="no">{variant.sku}</span></div>
                <span className={`text-xs ${state.className}`}>{state.label}</span>
              </div>
              <p className="text-sm">{variant.combination}</p>
              <dl className="grid grid-cols-3 gap-2 rounded-md bg-muted/50 p-3 text-center">
                <div><dt className="text-xs text-muted-foreground">On hand</dt><dd className="font-semibold tabular-nums">{variant.on_hand_quantity}</dd></div>
                <div><dt className="text-xs text-muted-foreground">Reserved</dt><dd className="font-semibold tabular-nums">{variant.reserved_quantity}</dd></div>
                <div><dt className="text-xs text-muted-foreground">Available</dt><dd className="font-semibold tabular-nums">{variant.available_quantity}</dd></div>
              </dl>
              <div className="grid grid-cols-2 gap-2">
                <Button variant="outline" size="sm" render={<Link href={`/admin/inventory?view=movements&search=${encodeURIComponent(variant.sku || variant.variant_id)}`} />}><HistoryIcon aria-hidden="true" /> Ledger</Button>
                <Button size="sm" onClick={() => openAdjustment(variant)}>Adjust stock</Button>
              </div>
            </article>
          )
        })}
        {variantList.length === 0 && <div className="rounded-md border border-dashed p-8 text-center text-sm text-muted-foreground">No variants match these filters.</div>}
      </div>

      <div className="hidden overflow-x-auto rounded-md border bg-background md:block">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Product & SKU</TableHead>
              <TableHead>Combination</TableHead>
              <TableHead className="text-right">On Hand</TableHead>
              <TableHead className="text-right">Reserved</TableHead>
              <TableHead className="text-right">Available</TableHead>
              <TableHead>Status</TableHead>
              <TableHead className="text-right">Action</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {variantList.map((variant) => {
              const state = stockState(variant)
              return (
                <TableRow key={variant.variant_id}>
                  <TableCell>
                    <span className="block font-medium">{variant.product_name}</span>
                    <span className="font-mono text-xs text-muted-foreground" translate="no">
                      {variant.sku}
                    </span>
                  </TableCell>
                  <TableCell className="max-w-80 break-words">{variant.combination}</TableCell>
                  <TableCell className="text-right tabular-nums">{variant.on_hand_quantity}</TableCell>
                  <TableCell className="text-right tabular-nums">{variant.reserved_quantity}</TableCell>
                  <TableCell className="text-right font-semibold tabular-nums">
                    {variant.available_quantity}
                  </TableCell>
                  <TableCell>
                    <span className={`text-xs ${state.className}`}>{state.label}</span>
                  </TableCell>
                  <TableCell className="text-right">
                    <div className="flex justify-end gap-2">
                      <Button variant="ghost" size="sm" render={<Link href={`/admin/inventory?view=movements&search=${encodeURIComponent(variant.sku || variant.variant_id)}`} />}><HistoryIcon aria-hidden="true" /> Ledger</Button>
                      <Button variant="outline" size="sm" onClick={() => openAdjustment(variant)}>Adjust stock</Button>
                    </div>
                  </TableCell>
                </TableRow>
              )
            })}
            {variantList.length === 0 && (
              <TableRow>
                <TableCell colSpan={7} className="h-28 text-center text-muted-foreground">
                  No generated variants are available for inventory.
                </TableCell>
              </TableRow>
            )}
          </TableBody>
        </Table>
      </div>

      <Sheet open={selected !== null} onOpenChange={(open) => !open && setSelected(null)}>
        <SheetContent className="w-full overflow-y-auto sm:max-w-md">
          <SheetHeader className="border-b px-5 py-4">
            <SheetTitle>Adjust stock</SheetTitle>
            <SheetDescription>{selected?.product_name} · {selected?.combination}</SheetDescription>
          </SheetHeader>
          <form onSubmit={submit} className="p-5">
            <FieldGroup>
              <div className="rounded-lg bg-muted/60 p-4">
                <p className="mb-3 text-xs font-semibold text-muted-foreground">Movement preview · Main location</p>
                <dl className="grid gap-2 text-sm">
                  <div className="flex justify-between gap-4"><dt>Current on hand</dt><dd className="font-medium tabular-nums">{selected?.on_hand_quantity}</dd></div>
                  <div className="flex justify-between gap-4"><dt>Adjustment</dt><dd className={quantityDelta < 0 ? "font-semibold tabular-nums text-destructive" : "font-semibold tabular-nums text-emerald-700"}>{quantityDelta > 0 ? "+" : ""}{quantityDelta}</dd></div>
                  <div className="flex justify-between gap-4 border-t pt-2"><dt className="font-semibold">Resulting on hand</dt><dd className="font-semibold tabular-nums">{projectedOnHand}</dd></div>
                  <div className="flex justify-between gap-4"><dt>Reserved</dt><dd className="font-medium tabular-nums">{selected?.reserved_quantity}</dd></div>
                  <div className="flex justify-between gap-4"><dt>Resulting available</dt><dd className="font-semibold tabular-nums">{projectedAvailable}</dd></div>
                </dl>
              </div>
              <Field>
                <FieldLabel htmlFor="adjustment-reason">Reason</FieldLabel>
                <select id="adjustment-reason" className={selectClassName} value={reason} onChange={(event) => setReason(event.target.value as InventoryReason)}>
                  {INVENTORY_REASONS.filter((item) => item !== "initial_stock" || !selected?.has_movements).map((item) => (
                    <option key={item} value={item}>{item.replaceAll("_", " ").replace(/\b\w/g, (letter) => letter.toUpperCase())}</option>
                  ))}
                </select>
              </Field>
              <Field>
                <FieldLabel htmlFor="adjustment-quantity">Quantity</FieldLabel>
                <Input id="adjustment-quantity" name="quantity" type="number" min="1" inputMode="numeric" autoComplete="off" value={quantity} onChange={(event) => setQuantity(event.target.value)} placeholder="Enter units…" required />
                <FieldDescription>{negativeReasons.has(reason) ? "These units will be removed from on-hand stock." : "These units will be added to on-hand stock."}</FieldDescription>
              </Field>
              <Field>
                <FieldLabel htmlFor="adjustment-note">Audit note {["correction_increase", "correction_decrease", "damage", "loss"].includes(reason) && <span className="font-semibold text-destructive">(Required)</span>}</FieldLabel>
                <Textarea id="adjustment-note" name="note" maxLength={500} value={note} onChange={(event) => setNote(event.target.value)} placeholder="Supplier receipt, count details, or correction reason…" required={["correction_increase", "correction_decrease", "damage", "loss"].includes(reason)} />
                <FieldDescription>Stored with the immutable movement. {note.length}/500 characters.</FieldDescription>
              </Field>
              {quantityDelta < 0 && projectedOnHand < (selected?.reserved_quantity ?? 0) && (
                <div className="flex gap-2 rounded-lg bg-amber-50 p-3 text-sm text-amber-900 ring-1 ring-amber-200"><AlertTriangleIcon className="mt-0.5 size-4 shrink-0" aria-hidden="true" /><p>This creates a shortage. New allocation will be blocked until it is resolved.</p></div>
              )}
              {rawProjectedOnHand < 0 && (
                <div className="flex gap-2 rounded-lg bg-destructive/5 p-3 text-sm text-destructive ring-1 ring-destructive/20"><AlertTriangleIcon className="mt-0.5 size-4 shrink-0" aria-hidden="true" /><p>You cannot remove more units than the current on-hand quantity.</p></div>
              )}
              <div className="flex justify-end gap-2 border-t pt-4">
                <Button type="button" variant="outline" onClick={() => setSelected(null)}>Cancel</Button>
                <Button type="submit" disabled={isPending || !quantity || rawProjectedOnHand < 0 || (["correction_increase", "correction_decrease", "damage", "loss"].includes(reason) && !note.trim())}>{isPending ? "Posting…" : "Post movement"}</Button>
              </div>
            </FieldGroup>
          </form>
        </SheetContent>
      </Sheet>
    </div>
  )
}
