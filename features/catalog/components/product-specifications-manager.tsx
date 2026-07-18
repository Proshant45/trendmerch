"use client"

import { ArrowDownIcon, ArrowUpIcon, Loader2Icon, PlusIcon, Trash2Icon } from "lucide-react"
import { useState, useTransition } from "react"

import { Button } from "@/components/ui/button"
import { Field, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import {
  deleteProductSpecificationAction,
  reorderProductSpecificationsAction,
  saveProductSpecificationAction,
} from "@/features/catalog/actions/catalog-actions"
import type { ProductSpecification } from "@/lib/domain/catalog"

export function ProductSpecificationsManager({
  productId,
  initialSpecifications,
}: {
  productId: string
  initialSpecifications: ProductSpecification[]
}) {
  const [specifications, setSpecifications] = useState(
    [...initialSpecifications].sort((a, b) => a.sort_order - b.sort_order),
  )
  const [message, setMessage] = useState("")
  const [pending, startTransition] = useTransition()

  function move(index: number, direction: -1 | 1) {
    const destination = index + direction
    if (destination < 0 || destination >= specifications.length) return

    const previous = specifications
    const reordered = [...specifications]
    ;[reordered[index], reordered[destination]] = [reordered[destination], reordered[index]]
    const next = reordered.map((specification, sort_order) => ({ ...specification, sort_order }))
    setSpecifications(next)

    startTransition(async () => {
      const result = await reorderProductSpecificationsAction(productId, next.map((specification) => specification.id))
      setMessage(result.ok ? "Specification order saved." : result.message)
      if (!result.ok) setSpecifications(previous)
    })
  }

  return (
    <div className="grid gap-5">
      <div>
        <h3 className="font-semibold">Product specifications</h3>
        <p className="mt-1 max-w-2xl text-sm text-muted-foreground">
          Add concise facts shown in the storefront Product details list. Use Options &amp; Variants only when the customer chooses between values.
        </p>
      </div>

      {specifications.length ? (
        <div className="grid gap-3">
          {specifications.map((specification, index) => (
            <form
              key={specification.id}
              className="grid gap-3 rounded-md border p-4"
              action={(formData) => startTransition(async () => {
                const result = await saveProductSpecificationAction(productId, specification.id, {
                  label: formData.get("label"),
                  value: formData.get("value"),
                  sort_order: specification.sort_order,
                })
                setMessage(result.ok ? "Specification saved." : result.message)
              })}
            >
              <div className="grid items-end gap-3 md:grid-cols-[minmax(160px,1fr)_minmax(240px,2fr)_auto]">
                <Field>
                  <FieldLabel htmlFor={`specification-label-${specification.id}`}>Label</FieldLabel>
                  <Input id={`specification-label-${specification.id}`} name="label" defaultValue={specification.label} maxLength={80} required />
                </Field>
                <Field>
                  <FieldLabel htmlFor={`specification-value-${specification.id}`}>Value</FieldLabel>
                  <Input id={`specification-value-${specification.id}`} name="value" defaultValue={specification.value} maxLength={500} required />
                </Field>
                <div className="flex gap-1">
                  <Button type="button" size="icon-sm" variant="outline" disabled={pending || index === 0} onClick={() => move(index, -1)} aria-label={`Move ${specification.label} up`}><ArrowUpIcon /></Button>
                  <Button type="button" size="icon-sm" variant="outline" disabled={pending || index === specifications.length - 1} onClick={() => move(index, 1)} aria-label={`Move ${specification.label} down`}><ArrowDownIcon /></Button>
                  <Button type="button" size="icon-sm" variant="destructive" disabled={pending} onClick={() => startTransition(async () => {
                    const result = await deleteProductSpecificationAction(productId, specification.id)
                    if (result.ok) setSpecifications((current) => current.filter((item) => item.id !== specification.id))
                    setMessage(result.ok ? "Specification deleted." : result.message)
                  })} aria-label={`Delete ${specification.label}`}><Trash2Icon /></Button>
                </div>
              </div>
              <div className="flex justify-end">
                <Button type="submit" size="sm" disabled={pending}>{pending ? <Loader2Icon className="animate-spin" /> : null} Save</Button>
              </div>
            </form>
          ))}
        </div>
      ) : (
        <p className="rounded-md border border-dashed px-4 py-6 text-sm text-muted-foreground">
          No specifications yet. Add the first customer-facing product fact below.
        </p>
      )}

      <form
        className="grid gap-3 rounded-md border border-dashed p-4"
        action={(formData) => startTransition(async () => {
          const result = await saveProductSpecificationAction(productId, null, {
            label: formData.get("label"),
            value: formData.get("value"),
            sort_order: specifications.length,
          })
          setMessage(result.ok ? "Specification added. Refreshing…" : result.message)
          if (result.ok) window.location.reload()
        })}
      >
        <div className="grid gap-3 sm:grid-cols-2">
          <Field>
            <FieldLabel htmlFor="new-specification-label">Label</FieldLabel>
            <Input id="new-specification-label" name="label" placeholder="e.g. Capacity" maxLength={80} required />
          </Field>
          <Field>
            <FieldLabel htmlFor="new-specification-value">Value</FieldLabel>
            <Input id="new-specification-value" name="value" placeholder="e.g. 350 ml" maxLength={500} required />
          </Field>
        </div>
        <div className="flex justify-end">
          <Button type="submit" size="sm" variant="outline" disabled={pending}><PlusIcon /> Add specification</Button>
        </div>
      </form>

      {message ? <p className="text-sm text-muted-foreground" role="status">{message}</p> : null}
    </div>
  )
}
