"use client"

import { PlusIcon, Trash2Icon } from "lucide-react"
import { useRouter } from "next/navigation"
import { useEffect, useState, useTransition } from "react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import { Field, FieldDescription, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { configureProductOptionsAction } from "@/features/catalog/actions/catalog-actions"
import type { OptionPresentation, ProductOption } from "@/lib/domain/catalog"

type DraftValue = {
  id?: string
  label: string
  swatch_hex?: string
  image_url?: string
  sort_order: number
}

type DraftOption = {
  id?: string
  name: string
  presentation_type: OptionPresentation
  sort_order: number
  values: DraftValue[]
}

const selectClassName =
  "h-9 w-full rounded-lg border border-input bg-background px-2.5 text-sm outline-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50"

function presentationForName(name: string): OptionPresentation {
  return /colou?r/i.test(name) ? "color" : "text"
}

export function ProductOptionsManager({
  productId,
  options,
}: {
  productId: string
  options: ProductOption[]
}) {
  const router = useRouter()
  const [draft, setDraft] = useState<DraftOption[]>(() =>
    options.map((option) => ({
      id: option.id,
      name: option.name,
      presentation_type: /^size$/i.test(option.name.trim()) ? "text" : option.presentation_type,
      sort_order: option.sort_order,
      values: option.values.map((value) => ({
        id: value.id,
        label: value.label,
        swatch_hex: value.swatch_hex,
        image_url: value.image_url,
        sort_order: value.sort_order,
      })),
    }))
  )
  const [isPending, startTransition] = useTransition()
  const [isDirty, setIsDirty] = useState(false)

  useEffect(() => {
    if (!isDirty) return
    const warn = (event: BeforeUnloadEvent) => event.preventDefault()
    const guardNavigation = (event: MouseEvent) => {
      const target = event.target as HTMLElement | null
      if (!target?.closest("a[href]")) return
      if (!window.confirm("Discard unsaved option changes?")) {
        event.preventDefault()
        event.stopPropagation()
      }
    }
    window.addEventListener("beforeunload", warn)
    document.addEventListener("click", guardNavigation, true)
    return () => {
      window.removeEventListener("beforeunload", warn)
      document.removeEventListener("click", guardNavigation, true)
    }
  }, [isDirty])

  function updateOption(index: number, patch: Partial<DraftOption>) {
    setIsDirty(true)
    setDraft((current) => current.map((option, itemIndex) =>
      itemIndex === index ? { ...option, ...patch } : option
    ))
  }

  function addOption() {
    setIsDirty(true)
    setDraft((current) => [
      ...current,
      {
        name: "",
        presentation_type: "text",
        sort_order: current.length,
        values: [{ label: "", sort_order: 0 }],
      },
    ])
  }

  function updateOptionName(index: number, name: string) {
    const option = draft[index]
    updateOption(index, {
      name,
      presentation_type: option.id || option.name ? option.presentation_type : presentationForName(name),
    })
  }

  function addValue(optionIndex: number) {
    const option = draft[optionIndex]
    const values = option.values
    updateOption(optionIndex, {
      values: [
        ...values,
        {
          label: "",
          sort_order: values.length,
          swatch_hex: option.presentation_type === "color" ? "#111827" : undefined,
        },
      ],
    })
  }

  function updateValue(optionIndex: number, valueIndex: number, patch: Partial<DraftValue>) {
    updateOption(optionIndex, {
      values: draft[optionIndex].values.map((value, index) =>
        index === valueIndex ? { ...value, ...patch } : value
      ),
    })
  }

  function save() {
    startTransition(async () => {
      const result = await configureProductOptionsAction(productId, draft)
      if (result.ok) {
        toast.success(result.message)
        setIsDirty(false)
        router.refresh()
      }
      else toast.error(result.message)
    })
  }

  const variantCount = draft.length === 0
    ? 1
    : draft.reduce((total, option) => total * option.values.length, 1)
  const normalizedNames = draft.map((option) => option.name.trim().toLowerCase())
  const hasInvalidDraft = draft.some((option, optionIndex) => {
    const labels = option.values.map((value) => value.label.trim().toLowerCase())
    const duplicateName = normalizedNames.indexOf(normalizedNames[optionIndex]) !== optionIndex
    const invalidPresentation = option.values.some((value) =>
      option.presentation_type === "color"
        ? !/^#[0-9A-Fa-f]{6}$/.test(value.swatch_hex ?? "")
        : option.presentation_type === "image"
          ? !/^https?:\/\//i.test(value.image_url ?? "")
          : false
    )
    return !option.name.trim() || duplicateName || option.values.length === 0 || labels.some((label) => !label) || new Set(labels).size !== labels.length || invalidPresentation
  })

  return (
    <section aria-labelledby="variant-options-heading" className="grid gap-4">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h2 id="variant-options-heading" className="font-semibold">Variant Options</h2>
          <p className="text-sm text-muted-foreground">
            Add only the choices relevant to this physical product. Every combination becomes a purchasable variant.
          </p>
        </div>
        <Button type="button" variant="outline" size="sm" onClick={addOption}>
          <PlusIcon aria-hidden="true" /> Add Option
        </Button>
      </div>

      {draft.length === 0 && (
        <div className="rounded-md border border-dashed p-8 text-center">
          <p className="font-medium">This product has one default variant.</p>
          <p className="mt-1 text-sm text-muted-foreground">Examples include size and color for apparel, closure for caps, capacity for bags, or finish for printed objects.</p>
        </div>
      )}

      {draft.map((option, optionIndex) => (
        <fieldset key={option.id ?? `new-${optionIndex}`} className="rounded-md border p-4">
          <legend className="sr-only">Option {optionIndex + 1}</legend>
          <div className="grid items-end gap-3 md:grid-cols-[minmax(200px,1fr)_220px_auto]">
            <Field>
              <FieldLabel htmlFor={`option-name-${optionIndex}`}>Option Name</FieldLabel>
              <Input
                id={`option-name-${optionIndex}`}
                name={`option-name-${optionIndex}`}
                autoComplete="off"
                value={option.name}
                onChange={(event) => updateOptionName(optionIndex, event.target.value)}
                placeholder="Size, Color, Material, Closure, Finish…"
              />
            </Field>
            <Field>
              <FieldLabel htmlFor={`option-presentation-${optionIndex}`}>Display As</FieldLabel>
              <select
                id={`option-presentation-${optionIndex}`}
                className={selectClassName}
                value={option.presentation_type}
                onChange={(event) => {
                  const presentation = event.target.value as OptionPresentation
                  updateOption(optionIndex, {
                    presentation_type: presentation,
                    values: option.values.map((value) => ({
                      ...value,
                      swatch_hex: presentation === "color" ? (value.swatch_hex || "#111827") : undefined,
                      image_url: presentation === "image" ? value.image_url : undefined,
                    })),
                  })
                }}
              >
                <option value="text">Text buttons</option>
                <option value="color">Color swatches</option>
                <option value="image">Image choices</option>
              </select>
            </Field>
            <Button
              type="button"
              variant="ghost"
              size="icon-sm"
              aria-label={`Remove ${option.name || `option ${optionIndex + 1}`}`}
              onClick={() => {
                setIsDirty(true)
                setDraft((current) => current.filter((_, index) => index !== optionIndex))
              }}
            >
              <Trash2Icon aria-hidden="true" />
            </Button>
          </div>

          <div className="mt-4 grid gap-2 rounded-lg border border-border/70 bg-muted/30 p-3">
            <div className="grid gap-2 text-xs font-semibold uppercase text-muted-foreground md:grid-cols-[minmax(200px,1fr)_220px_36px]">
              <span>Value</span>
              <span>{option.presentation_type === "color" ? "Swatch Color" : option.presentation_type === "image" ? "Image URL" : ""}</span>
              <span />
            </div>
            {option.values.map((value, valueIndex) => (
              <div key={value.id ?? `new-${valueIndex}`} className="grid items-center gap-2 md:grid-cols-[minmax(200px,1fr)_220px_36px]">
                <Input
                  aria-label={`${option.name || "Option"} value ${valueIndex + 1}`}
                  name={`option-${optionIndex}-value-${valueIndex}`}
                  autoComplete="off"
                  value={value.label}
                  onChange={(event) => updateValue(optionIndex, valueIndex, { label: event.target.value })}
                  placeholder="Enter value…"
                />
                {option.presentation_type === "color" ? (
                  <div className="flex items-center gap-2">
                    <input
                      type="color"
                      aria-label={`Color picker for ${value.label || `value ${valueIndex + 1}`}`}
                      className="size-9 rounded-md border bg-background p-1"
                      value={/^#[0-9A-Fa-f]{6}$/.test(value.swatch_hex ?? "") ? value.swatch_hex : "#111827"}
                      onChange={(event) => updateValue(optionIndex, valueIndex, { swatch_hex: event.target.value.toUpperCase() })}
                    />
                    <Input
                      aria-label={`Hex color for ${value.label || `value ${valueIndex + 1}`}`}
                      value={value.swatch_hex ?? ""}
                      onChange={(event) => updateValue(optionIndex, valueIndex, { swatch_hex: event.target.value })}
                      placeholder="#111827"
                      spellCheck={false}
                    />
                  </div>
                ) : option.presentation_type === "image" ? (
                  <Input
                    type="url"
                    aria-label={`Image URL for ${value.label || `value ${valueIndex + 1}`}`}
                    value={value.image_url ?? ""}
                    onChange={(event) => updateValue(optionIndex, valueIndex, { image_url: event.target.value })}
                    placeholder="https://…"
                    spellCheck={false}
                  />
                ) : <span />}
                <Button
                  type="button"
                  variant="ghost"
                  size="icon-sm"
                  disabled={option.values.length === 1}
                  aria-label={`Remove ${value.label || `value ${valueIndex + 1}`}`}
                  onClick={() => updateOption(optionIndex, { values: option.values.filter((_, index) => index !== valueIndex) })}
                >
                  <Trash2Icon aria-hidden="true" />
                </Button>
              </div>
            ))}
            <Button type="button" variant="ghost" size="sm" className="w-fit" onClick={() => addValue(optionIndex)}>
              <PlusIcon aria-hidden="true" /> Add Value
            </Button>
          </div>
        </fieldset>
      ))}

      <div className="flex flex-wrap items-center justify-between gap-3 border-t pt-4">
        <div>
          <p className={variantCount > 100 ? "font-medium text-destructive" : "font-medium"}>
            {variantCount} generated variant{variantCount === 1 ? "" : "s"}
          </p>
          <FieldDescription>Maximum 100 active combinations per product.</FieldDescription>
          {hasInvalidDraft && <p className="mt-1 text-sm text-destructive" role="alert">Complete every unique option/value and provide valid swatches or image URLs.</p>}
        </div>
        <Button type="button" onClick={save} disabled={isPending || variantCount > 100 || hasInvalidDraft}>
          {isPending ? "Saving…" : "Save Options & Generate Variants"}
        </Button>
      </div>
    </section>
  )
}
