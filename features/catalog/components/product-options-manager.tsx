"use client"

import { PlusIcon, Trash2Icon } from "lucide-react"
import { useState, useTransition } from "react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { configureProductOptionsAction } from "@/features/catalog/actions/catalog-actions"
import type { OptionPresentation, ProductOption } from "@/lib/domain/catalog"

type DraftValue = { id?: string; label: string; swatch_hex?: string; image_url?: string; sort_order: number }
type DraftOption = { id?: string; name: string; presentation_type: OptionPresentation; sort_order: number; values: DraftValue[] }

const inputClass = "h-9 rounded-md border border-input bg-background px-3 text-sm"

export function ProductOptionsManager({ productId, options }: { productId: string; options: ProductOption[] }) {
  const [draft, setDraft] = useState<DraftOption[]>(() => options.map((option) => ({
    id: option.id,
    name: option.name,
    presentation_type: option.presentation_type,
    sort_order: option.sort_order,
    values: option.values.map((value) => ({ id: value.id, label: value.label, swatch_hex: value.swatch_hex, image_url: value.image_url, sort_order: value.sort_order })),
  })))
  const [isPending, startTransition] = useTransition()

  const addOption = () => setDraft((current) => [...current, { name: "", presentation_type: "text", sort_order: current.length, values: [{ label: "", sort_order: 0 }] }])
  const removeOption = (index: number) => setDraft((current) => current.filter((_, itemIndex) => itemIndex !== index))
  const updateOption = (index: number, patch: Partial<DraftOption>) => setDraft((current) => current.map((item, itemIndex) => itemIndex === index ? { ...item, ...patch } : item))
  const addValue = (index: number) => updateOption(index, { values: [...draft[index].values, { label: "", sort_order: draft[index].values.length }] })
  const removeValue = (optionIndex: number, valueIndex: number) => updateOption(optionIndex, { values: draft[optionIndex].values.filter((_, index) => index !== valueIndex) })
  const updateValue = (optionIndex: number, valueIndex: number, patch: Partial<DraftValue>) => updateOption(optionIndex, { values: draft[optionIndex].values.map((value, index) => index === valueIndex ? { ...value, ...patch } : value) })

  const save = () => startTransition(async () => {
    const result = await configureProductOptionsAction(productId, draft)
    if (result.ok) toast.success(result.message)
    else toast.error(result.message)
  })

  const count = draft.reduce((total, option) => total * Math.max(option.values.length, 1), draft.length ? 1 : 0) || 1

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h3 className="font-semibold">Variant options</h3>
          <p className="text-sm text-muted-foreground">Define reusable axes such as Size, Color, Material, or Pack. Saving generates the full Cartesian set.</p>
        </div>
        <Button type="button" variant="outline" size="sm" onClick={addOption}><PlusIcon /> Add option</Button>
      </div>

      {draft.map((option, optionIndex) => (
        <div key={option.id ?? `new-${optionIndex}`} className="space-y-3 rounded-lg border bg-muted/20 p-4">
          <div className="grid gap-3 sm:grid-cols-[1fr_180px_auto]">
            <Input aria-label="Option name" placeholder="Option name, e.g. Size" value={option.name} onChange={(event) => updateOption(optionIndex, { name: event.target.value })} />
            <select aria-label="Presentation" className={inputClass} value={option.presentation_type} onChange={(event) => updateOption(optionIndex, { presentation_type: event.target.value as OptionPresentation })}>
              <option value="text">Text</option><option value="color">Color swatch</option><option value="image">Image</option>
            </select>
            <Button type="button" variant="ghost" size="icon-sm" onClick={() => removeOption(optionIndex)} aria-label={`Remove ${option.name || "option"}`}><Trash2Icon /></Button>
          </div>
          <div className="space-y-2 pl-3 border-l-2 border-orange-200">
            {option.values.map((value, valueIndex) => (
              <div key={value.id ?? `new-${valueIndex}`} className="grid gap-2 sm:grid-cols-[1fr_140px_1fr_auto]">
                <Input aria-label="Value label" placeholder="Value label" value={value.label} onChange={(event) => updateValue(optionIndex, valueIndex, { label: event.target.value })} />
                {option.presentation_type === "color" ? <Input aria-label="Swatch hex" placeholder="#111827" value={value.swatch_hex ?? ""} onChange={(event) => updateValue(optionIndex, valueIndex, { swatch_hex: event.target.value })} /> : <span />}
                {option.presentation_type === "image" ? <Input aria-label="Image URL" placeholder="https://…" value={value.image_url ?? ""} onChange={(event) => updateValue(optionIndex, valueIndex, { image_url: event.target.value })} /> : <span />}
                <Button type="button" variant="ghost" size="icon-sm" disabled={option.values.length === 1} onClick={() => removeValue(optionIndex, valueIndex)} aria-label="Remove value"><Trash2Icon /></Button>
              </div>
            ))}
            <Button type="button" variant="ghost" size="sm" onClick={() => addValue(optionIndex)}><PlusIcon /> Add value</Button>
          </div>
        </div>
      ))}

      <div className="flex items-center justify-between gap-3 border-t pt-4">
        <p className={count > 100 ? "text-sm font-medium text-destructive" : "text-sm text-muted-foreground"}>{count} variant{count === 1 ? "" : "s"} will be active (maximum 100).</p>
        <Button type="button" onClick={save} disabled={isPending || count > 100}>{isPending ? "Generating…" : "Save & generate"}</Button>
      </div>
    </div>
  )
}
