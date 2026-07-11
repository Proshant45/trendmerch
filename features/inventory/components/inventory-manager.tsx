"use client"

import { Dialog as DialogPrimitive } from "@base-ui/react/dialog"
import { AlertTriangleIcon, CheckCircle2Icon, PackagePlusIcon, XIcon } from "lucide-react"
import { useRouter } from "next/navigation"
import { useState, useTransition } from "react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import { Card, CardContent } from "@/components/ui/card"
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
import {
  INVENTORY_REASONS,
  type InventoryDiscrepancy,
  type InventoryReason,
  type InventoryVariant,
} from "@/lib/api/inventory"

const selectClassName =
  "h-9 w-full rounded-lg border border-input bg-background px-2.5 text-sm outline-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50"

const negativeReasons = new Set<InventoryReason>(["correction_decrease", "damage", "loss"])

export function InventoryManager({
  variants,
  discrepancies,
  reconciliationAvailable,
}: {
  variants: InventoryVariant[]
  discrepancies: InventoryDiscrepancy[]
  reconciliationAvailable: boolean
}) {
  const router = useRouter()
  const [selected, setSelected] = useState<InventoryVariant | null>(null)
  const [quantity, setQuantity] = useState("")
  const [reason, setReason] = useState<InventoryReason>("restock")
  const [note, setNote] = useState("")
  const [isPending, startTransition] = useTransition()

  function openAdjustment(variant: InventoryVariant) {
    setSelected(variant)
    setQuantity("")
    setReason(variant.has_movements ? "restock" : "initial_stock")
    setNote("")
  }

  function submit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!selected) return
    const absoluteQuantity = Math.abs(Number(quantity))
    const quantityDelta = negativeReasons.has(reason) ? -absoluteQuantity : absoluteQuantity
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
      {(!reconciliationAvailable || discrepancies.length > 0) && (
        <Card className="rounded-md border-amber-300 bg-amber-50/50">
          <CardContent className="flex items-start gap-3 py-4 text-sm">
            <AlertTriangleIcon className="mt-0.5 size-4 shrink-0 text-amber-700" aria-hidden="true" />
            <div>
              <p className="font-semibold text-amber-950">
                {reconciliationAvailable
                  ? `${discrepancies.length} ledger mismatch${discrepancies.length === 1 ? "" : "es"} require review.`
                  : "Ledger reconciliation is unavailable."}
              </p>
              <p className="text-amber-800">Do not assume balances are healthy until this check succeeds.</p>
            </div>
          </CardContent>
        </Card>
      )}

      {reconciliationAvailable && discrepancies.length > 0 && (
        <div className="overflow-x-auto rounded-md border bg-background">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Variant</TableHead>
                <TableHead>Location</TableHead>
                <TableHead className="text-right">On Hand: Cache / Ledger</TableHead>
                <TableHead className="text-right">Reserved: Cache / Active</TableHead>
                <TableHead className="text-right">Action</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {discrepancies.map((row) => {
                return (
                  <TableRow key={`${row.variant_id}-${row.location_id}`}>
                    <TableCell>
                      <span className="block font-medium">{row.product_name}</span>
                      <span className="font-mono text-xs text-muted-foreground" translate="no">{row.sku || row.variant_id}</span>
                      <span className="block text-xs text-muted-foreground">{row.combination}</span>
                    </TableCell>
                    <TableCell className="font-mono text-xs" translate="no">{row.location_id === "00000000-0000-0000-0000-000000000001" ? "Main" : row.location_id}</TableCell>
                    <TableCell className="text-right tabular-nums">{row.cached_on_hand} / {row.movement_on_hand}</TableCell>
                    <TableCell className="text-right tabular-nums">{row.cached_reserved} / {row.active_reserved}</TableCell>
                    <TableCell className="text-right">
                      <Button variant="outline" size="sm" onClick={() => router.push(`/admin/inventory?search=${encodeURIComponent(row.sku || row.variant_id)}`)}>
                        View Variant
                      </Button>
                    </TableCell>
                  </TableRow>
                )
              })}
            </TableBody>
          </Table>
        </div>
      )}

      {reconciliationAvailable && discrepancies.length === 0 && (
        <div className="flex items-center gap-2 text-sm text-muted-foreground">
          <CheckCircle2Icon className="size-4 text-emerald-600" aria-hidden="true" />
          Ledger reconciliation passed.
        </div>
      )}

      <div className="grid gap-3 md:hidden">
        {variants.map((variant) => {
          const shortage = variant.reserved_quantity > variant.on_hand_quantity
          return (
            <article key={variant.variant_id} className="grid gap-3 rounded-md border bg-card p-4">
              <div className="flex items-start justify-between gap-3">
                <div className="min-w-0"><p className="truncate font-semibold">{variant.product_name}</p><span className="font-mono text-xs text-muted-foreground" translate="no">{variant.sku}</span></div>
                <span className={shortage ? "text-xs font-semibold text-destructive" : "text-xs text-muted-foreground"}>{!variant.variant_active ? "Inactive" : shortage ? "Shortage" : variant.available_quantity > 0 ? "Available" : "Out of Stock"}</span>
              </div>
              <p className="text-sm">{variant.combination}</p>
              <dl className="grid grid-cols-3 gap-2 rounded-md bg-muted/50 p-3 text-center">
                <div><dt className="text-[10px] uppercase text-muted-foreground">On Hand</dt><dd className="font-semibold tabular-nums">{variant.on_hand_quantity}</dd></div>
                <div><dt className="text-[10px] uppercase text-muted-foreground">Reserved</dt><dd className="font-semibold tabular-nums">{variant.reserved_quantity}</dd></div>
                <div><dt className="text-[10px] uppercase text-muted-foreground">Available</dt><dd className="font-semibold tabular-nums">{variant.available_quantity}</dd></div>
              </dl>
              <Button variant="outline" size="sm" className="w-full" onClick={() => openAdjustment(variant)}>Adjust Stock</Button>
            </article>
          )
        })}
        {variants.length === 0 && <div className="rounded-md border border-dashed p-8 text-center text-sm text-muted-foreground">No variants match these filters.</div>}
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
            {variants.map((variant) => {
              const shortage = variant.reserved_quantity > variant.on_hand_quantity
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
                    <span className={shortage ? "text-xs font-semibold text-destructive" : "text-xs text-muted-foreground"}>
                      {!variant.variant_active ? "Inactive" : shortage ? "Shortage" : variant.available_quantity > 0 ? "Available" : "Out of Stock"}
                    </span>
                  </TableCell>
                  <TableCell className="text-right">
                    <Button variant="outline" size="sm" onClick={() => openAdjustment(variant)}>
                      Adjust Stock
                    </Button>
                  </TableCell>
                </TableRow>
              )
            })}
            {variants.length === 0 && (
              <TableRow>
                <TableCell colSpan={7} className="h-28 text-center text-muted-foreground">
                  No generated variants are available for inventory.
                </TableCell>
              </TableRow>
            )}
          </TableBody>
        </Table>
      </div>

      <DialogPrimitive.Root open={selected !== null} onOpenChange={(open) => !open && setSelected(null)}>
        <DialogPrimitive.Portal>
          <DialogPrimitive.Backdrop className="fixed inset-0 z-50 bg-black/30 backdrop-blur-xs" />
          <DialogPrimitive.Popup className="fixed left-1/2 top-1/2 z-50 w-[calc(100vw-2rem)] max-w-lg -translate-x-1/2 -translate-y-1/2 rounded-lg border bg-background shadow-xl">
            <div className="flex items-start justify-between border-b px-5 py-4">
              <div>
                <DialogPrimitive.Title className="flex items-center gap-2 font-semibold">
                  <PackagePlusIcon className="size-4 text-orange-600" aria-hidden="true" />
                  Adjust Stock
                </DialogPrimitive.Title>
                <DialogPrimitive.Description className="mt-1 text-sm text-muted-foreground">
                  {selected?.product_name} · {selected?.combination}
                </DialogPrimitive.Description>
              </div>
              <DialogPrimitive.Close render={<Button variant="ghost" size="icon-sm" aria-label="Close adjustment" />}>
                <XIcon aria-hidden="true" />
              </DialogPrimitive.Close>
            </div>
            <form onSubmit={submit} className="p-5">
              <FieldGroup>
                <div className="grid grid-cols-3 gap-3 rounded-md bg-muted/50 p-3 text-center text-sm">
                  <div><span className="block text-xs text-muted-foreground">On Hand</span><strong className="tabular-nums">{selected?.on_hand_quantity}</strong></div>
                  <div><span className="block text-xs text-muted-foreground">Reserved</span><strong className="tabular-nums">{selected?.reserved_quantity}</strong></div>
                  <div><span className="block text-xs text-muted-foreground">Available</span><strong className="tabular-nums">{selected?.available_quantity}</strong></div>
                </div>
                <Field>
                  <FieldLabel htmlFor="adjustment-reason">Reason</FieldLabel>
                  <select id="adjustment-reason" className={selectClassName} value={reason} onChange={(event) => setReason(event.target.value as InventoryReason)}>
                    {INVENTORY_REASONS.filter((item) => item !== "initial_stock" || !selected?.has_movements).map((item) => (
                      <option key={item} value={item}>{item.replaceAll("_", " ")}</option>
                    ))}
                  </select>
                </Field>
                <Field>
                  <FieldLabel htmlFor="adjustment-quantity">Quantity</FieldLabel>
                  <Input id="adjustment-quantity" name="quantity" type="number" min="1" inputMode="numeric" autoComplete="off" value={quantity} onChange={(event) => setQuantity(event.target.value)} placeholder="Enter units…" required />
                  <FieldDescription>{negativeReasons.has(reason) ? "These units will be removed from on-hand stock." : "These units will be added to on-hand stock."}</FieldDescription>
                </Field>
                <Field>
                  <FieldLabel htmlFor="adjustment-note">
                    Audit Note {["correction_increase", "correction_decrease", "damage", "loss"].includes(reason) && <span className="text-destructive font-semibold">(Required)</span>}
                  </FieldLabel>
                  <Input id="adjustment-note" name="note" autoComplete="off" value={note} onChange={(event) => setNote(event.target.value)} placeholder="Supplier receipt or correction details…" required={["correction_increase", "correction_decrease", "damage", "loss"].includes(reason)} />
                  <FieldDescription>Required for corrections, damage, and loss.</FieldDescription>
                </Field>
                <div className="flex justify-end gap-2 border-t pt-4">
                  <Button type="button" variant="outline" onClick={() => setSelected(null)}>Cancel</Button>
                  <Button type="submit" disabled={isPending || !quantity || (["correction_increase", "correction_decrease", "damage", "loss"].includes(reason) && !note.trim())}>{isPending ? "Posting…" : "Post Movement"}</Button>
                </div>
              </FieldGroup>
            </form>
          </DialogPrimitive.Popup>
        </DialogPrimitive.Portal>
      </DialogPrimitive.Root>
    </div>
  )
}
