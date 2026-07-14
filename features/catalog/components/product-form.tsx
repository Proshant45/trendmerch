"use client"

import { Loader2Icon } from "lucide-react"
import { useActionState, useState } from "react"

import { Button } from "@/components/ui/button"
import {
  Field,
  FieldError,
  FieldGroup,
  FieldLabel,
} from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { Textarea } from "@/components/ui/textarea"
import {
  PRODUCT_STATUSES,
  productStatusLabels,
  buildCategoryTree,
  type Category,
  type Product,
} from "@/lib/domain/catalog"
import { poishaToTaka } from "@/lib/format/money"
import {
  initialCatalogFormState,
  type CatalogFormState,
} from "@/features/catalog/catalog-form-state"

type ProductFormAction = (
  state: CatalogFormState,
  formData: FormData
) => Promise<CatalogFormState>

const selectClassName =
  "h-8 w-full rounded-lg border border-input bg-transparent px-2.5 py-1 text-sm outline-none transition-colors focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 disabled:pointer-events-none disabled:opacity-50"

export function ProductForm({
  action,
  categories,
  product,
  mode,
}: {
  action: ProductFormAction
  categories: Category[]
  product?: Product
  mode: "create" | "edit"
}) {
  const treeCategories = buildCategoryTree(categories)
  const hasCurrentCategory = !product || categories.some((category) => category.id === product.category_id)

  const [state, formAction, isPending] = useActionState(
    action,
    initialCatalogFormState
  )

  const [slug, setSlug] = useState(product?.slug ?? "")
  const [isSlugManuallyEdited, setIsSlugManuallyEdited] = useState(false)

  // Auto-slug generation from name in "create" mode
  const handleNameChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    if (mode === "create" && !isSlugManuallyEdited) {
      const generated = e.target.value
        .toLowerCase()
        .replace(/[^a-z0-9]+/g, "-")
        .replace(/^-+|-+$/g, "")
      setSlug(generated)
    }
  }

  return (
    <form action={formAction} className="grid gap-5">
      <FieldGroup>
        <div className="grid gap-5 sm:grid-cols-2">
          <Field data-invalid={Boolean(state.fieldErrors?.name)}>
            <FieldLabel htmlFor="product-name">Product Name</FieldLabel>
            <Input
              id="product-name"
              name="name"
              defaultValue={product?.name}
              onChange={handleNameChange}
              disabled={isPending}
              placeholder="e.g. Rickshaw Art Embroidered Cap"
              required
            />
            <FieldError
              errors={state.fieldErrors?.name?.map((message) => ({ message }))}
            />
          </Field>

          <Field data-invalid={Boolean(state.fieldErrors?.slug)}>
            <FieldLabel htmlFor="product-slug">Slug (URL identifier)</FieldLabel>
            <Input
              id="product-slug"
              name="slug"
              value={slug}
              onChange={(e) => {
                setSlug(e.target.value)
                setIsSlugManuallyEdited(true)
              }}
              disabled={isPending}
              placeholder="e.g. rickshaw-art-embroidered-cap"
              required
            />
            <FieldError
              errors={state.fieldErrors?.slug?.map((message) => ({ message }))}
            />
          </Field>
        </div>

        <div className="grid gap-5 sm:grid-cols-2">
          <Field data-invalid={Boolean(state.fieldErrors?.category_id)}>
            <FieldLabel htmlFor="product-category">Merchandise Category</FieldLabel>
            <select
              id="product-category"
              name="category_id"
              defaultValue={product?.category_id ?? ""}
              className={selectClassName}
              disabled={isPending}
              required
            >
              <option value="" disabled>
                Select the physical product category
              </option>
              {!hasCurrentCategory && product && (
                <option value={product.category_id} disabled>
                  Missing category — select a replacement
                </option>
              )}
              {treeCategories.map((cat) => (
                <option key={cat.id} value={cat.id}>
                  {"\u00A0".repeat(cat.depth * 2)}
                  {cat.depth > 0 ? "└─ " : ""}
                  {cat.name}
                </option>
              ))}
            </select>
            <FieldError
              errors={state.fieldErrors?.category_id?.map((message) => ({ message }))}
            />
          </Field>

          <Field data-invalid={Boolean(state.fieldErrors?.base_price)}>
            <FieldLabel htmlFor="product-price">Base Price (BDT ৳)</FieldLabel>
            <Input
              id="product-price"
              name="base_price"
              type="number"
              min="0"
              step="1"
              defaultValue={product ? poishaToTaka(product.base_price) : undefined}
              disabled={isPending}
              placeholder="e.g. 750"
              required
            />
            <FieldError
              errors={state.fieldErrors?.base_price?.map((message) => ({ message }))}
            />
          </Field>
        </div>

        {mode === "edit" && (
          <Field data-invalid={Boolean(state.fieldErrors?.status)}>
            <FieldLabel htmlFor="product-status">Status</FieldLabel>
            <select
              id="product-status"
              name="status"
              defaultValue={product?.status ?? "draft"}
              className={selectClassName}
              disabled={isPending}
              required
            >
              {PRODUCT_STATUSES.map((status) => (
                <option key={status} value={status}>
                  {productStatusLabels[status]}
                </option>
              ))}
            </select>
            <FieldError
              errors={state.fieldErrors?.status?.map((message) => ({ message }))}
            />
          </Field>
        )}

        <Field data-invalid={Boolean(state.fieldErrors?.description)}>
          <FieldLabel htmlFor="product-description">Description</FieldLabel>
          <Textarea
            id="product-description"
            name="description"
            defaultValue={product?.description}
            disabled={isPending}
            placeholder="Describe the concept, physical product, materials, decoration method, and relevant dimensions or care…"
            rows={4}
          />
          <FieldError
            errors={state.fieldErrors?.description?.map((message) => ({ message }))}
          />
        </Field>
      </FieldGroup>

      {state.message && (
        <p
          className={`rounded-md border px-3 py-2 text-sm ${
            state.ok
              ? "border-emerald-200 bg-emerald-50 text-emerald-950"
              : "border-amber-200 bg-amber-50 text-amber-900"
          }`}
          role="status"
        >
          {state.message}
        </p>
      )}

      <div className="flex justify-end gap-3">
        <Button type="submit" disabled={isPending}>
          {isPending && <Loader2Icon className="animate-spin" />}
          {mode === "create" ? "Create Product" : "Save Changes"}
        </Button>
      </div>
    </form>
  )
}
