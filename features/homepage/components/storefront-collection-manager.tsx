"use client"

import {
  ArrowDownIcon,
  ArrowUpIcon,
  CheckCircle2Icon,
  FolderPlusIcon,
  LayersIcon,
  Loader2Icon,
  PlusIcon,
  Trash2Icon,
  XIcon,
} from "lucide-react"
import { useState } from "react"
import { toast } from "sonner"

import { StatusBadge } from "@/components/admin/status-badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import {
  archiveStorefrontCollectionAction,
  createStorefrontCollectionAction,
  reorderHomepageSectionsAction,
  replaceStorefrontCollectionProductsAction,
  updateHomepageSectionAction,
  updateStorefrontCollectionAction,
} from "@/features/homepage/actions/storefront-collection-actions"
import type { Product } from "@/lib/domain/catalog"
import type {
  HomepageSection,
  StorefrontCollection,
  StorefrontCollectionInput,
} from "@/lib/domain/homepage"

function move<T>(items: T[], from: number, to: number) {
  const next = [...items]
  const [item] = next.splice(from, 1)
  if (item !== undefined) next.splice(to, 0, item)
  return next
}

function localDate(value?: string) {
  return value ? new Date(value).toISOString().slice(0, 16) : ""
}

function isProductEligibleForCollection(product?: Product): boolean {
  if (!product) return false
  return product.status !== "archived" && product.selling_mode === "ready_stock"
}

function collectionInput(
  data: FormData,
  status: StorefrontCollectionInput["status"]
): StorefrontCollectionInput {
  return {
    name: String(data.get("name") ?? ""),
    slug: String(data.get("slug") ?? ""),
    description: String(data.get("description") ?? ""),
    status,
    starts_at: data.get("starts_at")
      ? new Date(String(data.get("starts_at"))).toISOString()
      : undefined,
    ends_at: data.get("ends_at")
      ? new Date(String(data.get("ends_at"))).toISOString()
      : undefined,
  }
}

export function StorefrontCollectionManager({
  initialCollections,
  initialSections,
  products,
}: {
  initialCollections: StorefrontCollection[]
  initialSections: HomepageSection[]
  products: Product[]
}) {
  const [collections, setCollections] = useState(initialCollections)
  const [sections, setSections] = useState(initialSections)
  const [busy, setBusy] = useState(false)

  async function create(form: HTMLFormElement) {
    setBusy(true)
    try {
      const result = await createStorefrontCollectionAction(
        collectionInput(new FormData(form), "draft")
      )
      if (!result.ok) throw new Error(result.message)
      setCollections((current) => [result.data, ...current])
      form.reset()
      toast.success(`Collection "${result.data.name}" created as draft.`)
    } catch (error) {
      toast.error(error instanceof Error ? error.message : "Could not create collection.")
    } finally {
      setBusy(false)
    }
  }

  async function reorder(index: number, direction: -1 | 1) {
    const next = move(sections, index, index + direction)
    setBusy(true)
    try {
      const result = await reorderHomepageSectionsAction(
        next.map((section) => section.id)
      )
      if (!result.ok) throw new Error(result.message)
      setSections(result.data)
      toast.success("Homepage layout order updated.")
    } catch (error) {
      toast.error(error instanceof Error ? error.message : "Could not reorder sections.")
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="grid gap-8">
      <Card>
        <CardHeader className="border-b">
          <CardTitle className="text-base font-semibold flex items-center gap-2">
            <LayersIcon aria-hidden className="size-4 text-muted-foreground" />
            Homepage Section Ordering & Visibility
          </CardTitle>
          <p className="mt-1 text-xs text-muted-foreground">
            Configure section titles, subtitles, visibility toggles, and action labels below the hero banner. Click Save on any section to persist updates.
          </p>
        </CardHeader>
        <CardContent className="divide-y p-0">
          {sections.map((section, index) => (
            <SectionRow
              key={section.id}
              section={section}
              first={index === 0}
              last={index === sections.length - 1}
              busy={busy}
              onMove={(direction) => void reorder(index, direction)}
              onChange={(value) =>
                setSections((current) =>
                  current.map((item) => (item.id === value.id ? value : item))
                )
              }
            />
          ))}
        </CardContent>
      </Card>

      <Card>
        <CardHeader className="border-b">
          <CardTitle className="text-base font-semibold flex items-center gap-2">
            <FolderPlusIcon aria-hidden className="size-4 text-muted-foreground" />
            Curated Ready-Stock Collections
          </CardTitle>
          <p className="mt-1 text-xs text-muted-foreground">
            Create featured collections (e.g. Anime Essentials, Meme Merch) and assign ready-stock products.
          </p>
        </CardHeader>
        <CardContent className="grid gap-6 pt-5">
          <form
            className="grid gap-4 rounded-lg border p-4 bg-muted/20"
            onSubmit={(event) => {
              event.preventDefault()
              void create(event.currentTarget)
            }}
          >
            <h3 className="text-sm font-semibold text-foreground">Create New Collection Draft</h3>
            <CollectionFields />
            <div className="flex justify-end pt-2">
              <Button type="submit" size="sm" disabled={busy}>
                {busy ? <Loader2Icon className="animate-spin" aria-hidden /> : <PlusIcon aria-hidden />}
                Create collection draft
              </Button>
            </div>
          </form>

          <div className="grid gap-6">
            {collections.map((collection) => (
              <CollectionEditor
                key={collection.id}
                collection={collection}
                products={products}
                onChange={(value) =>
                  setCollections((current) =>
                    current.map((item) => (item.id === value.id ? value : item))
                  )
                }
                onArchive={() =>
                  setCollections((current) =>
                    current.filter((item) => item.id !== collection.id)
                  )
                }
              />
            ))}

            {collections.length === 0 && (
              <div className="flex flex-col items-center justify-center rounded-xl border border-dashed py-8 text-center">
                <p className="text-xs text-muted-foreground">
                  No curated storefront collections created yet.
                </p>
              </div>
            )}
          </div>
        </CardContent>
      </Card>
    </div>
  )
}

function SectionRow({
  section,
  first,
  last,
  busy,
  onMove,
  onChange,
}: {
  section: HomepageSection
  first: boolean
  last: boolean
  busy: boolean
  onMove: (direction: -1 | 1) => void
  onChange: (section: HomepageSection) => void
}) {
  const [saving, setSaving] = useState(false)
  const [savedTime, setSavedTime] = useState<string | null>(null)

  return (
    <form
      className="grid gap-4 p-4 lg:grid-cols-[1fr_1fr_auto] lg:items-end hover:bg-muted/10 transition-colors"
      onSubmit={async (event) => {
        event.preventDefault()
        const data = new FormData(event.currentTarget)
        setSaving(true)
        try {
          const result = await updateHomepageSectionAction(section.id, {
            title: String(data.get("title") ?? ""),
            description: String(data.get("description") ?? ""),
            action_label: String(data.get("action_label") ?? ""),
            enabled: data.get("enabled") === "on",
          })
          if (!result.ok) throw new Error(result.message)
          onChange(result.data)
          setSavedTime(new Date().toLocaleTimeString())
          toast.success(`Section "${result.data.title}" saved.`)
        } catch (error) {
          toast.error(error instanceof Error ? error.message : "Could not update section.")
        } finally {
          setSaving(false)
        }
      }}
    >
      <div className="grid gap-3">
        <div className="flex items-center justify-between gap-2">
          <div className="flex items-center gap-2">
            <StatusBadge
              label={section.kind.replaceAll("_", " ")}
              tone="blue"
            />
            <StatusBadge
              label={section.enabled ? "Visible" : "Hidden"}
              tone={section.enabled ? "green" : "gray"}
            />
            {savedTime && (
              <span className="flex items-center gap-1 text-[10px] text-success font-medium">
                <CheckCircle2Icon className="size-3" aria-hidden /> Saved {savedTime}
              </span>
            )}
          </div>
          <label className="flex items-center gap-2 text-xs font-medium cursor-pointer">
            <input
              name="enabled"
              type="checkbox"
              defaultChecked={section.enabled}
              className="size-4 accent-brand-accent-ink"
            />
            Show on Homepage
          </label>
        </div>

        <div className="grid gap-1.5">
          <Label htmlFor={`${section.id}-title`}>Section Title</Label>
          <Input
            id={`${section.id}-title`}
            name="title"
            defaultValue={section.title}
            required
          />
        </div>
      </div>

      <div className="grid gap-3">
        <div className="grid gap-1.5">
          <Label htmlFor={`${section.id}-description`}>Subtitle / Description</Label>
          <Input
            id={`${section.id}-description`}
            name="description"
            defaultValue={section.description}
          />
        </div>
        <div className="grid gap-1.5">
          <Label htmlFor={`${section.id}-action`}>Button Action Label</Label>
          <Input
            id={`${section.id}-action`}
            name="action_label"
            defaultValue={section.action_label}
          />
        </div>
      </div>

      <div className="flex items-center gap-1.5 pt-2 lg:pt-0">
        <Button
          type="button"
          variant="outline"
          size="icon-sm"
          aria-label={`Move ${section.title} up`}
          disabled={first || busy || saving}
          onClick={() => onMove(-1)}
        >
          <ArrowUpIcon aria-hidden />
        </Button>
        <Button
          type="button"
          variant="outline"
          size="icon-sm"
          aria-label={`Move ${section.title} down`}
          disabled={last || busy || saving}
          onClick={() => onMove(1)}
        >
          <ArrowDownIcon aria-hidden />
        </Button>
        <Button type="submit" size="sm" disabled={saving || busy}>
          {saving ? <Loader2Icon className="animate-spin" aria-hidden /> : null}
          {saving ? "Saving…" : "Save section"}
        </Button>
      </div>
    </form>
  )
}

function CollectionEditor({
  collection,
  products,
  onChange,
  onArchive,
}: {
  collection: StorefrontCollection
  products: Product[]
  onChange: (collection: StorefrontCollection) => void
  onArchive: () => void
}) {
  const [busy, setBusy] = useState(false)
  const [savingProducts, setSavingProducts] = useState(false)
  const [selected, setSelected] = useState(
    collection.products.map((item) => item.product_id)
  )
  const [productQuery, setProductQuery] = useState("")

  async function saveDetails(form: HTMLFormElement) {
    const data = new FormData(form)
    setBusy(true)
    try {
      const result = await updateStorefrontCollectionAction(
        collection.id,
        collectionInput(
          data,
          String(data.get("status")) as StorefrontCollectionInput["status"]
        )
      )
      if (!result.ok) throw new Error(result.message)
      onChange(result.data)
      toast.success(`Collection "${result.data.name}" details saved.`)
    } catch (error) {
      toast.error(error instanceof Error ? error.message : "Could not update collection.")
    } finally {
      setBusy(false)
    }
  }

  async function saveProducts() {
    setSavingProducts(true)
    try {
      const result = await replaceStorefrontCollectionProductsAction(
        collection.id,
        selected
      )
      if (!result.ok) throw new Error(result.message)
      onChange(result.data)
      toast.success(`Product order for "${collection.name}" saved.`)
    } catch (error) {
      toast.error(error instanceof Error ? error.message : "Could not save collection products.")
    } finally {
      setSavingProducts(false)
    }
  }

  const eligibleProducts = products.filter(
    (product) =>
      product.status !== "archived" &&
      product.selling_mode === "ready_stock" &&
      product.name.toLowerCase().includes(productQuery.toLowerCase())
  )

  return (
    <Card className="overflow-hidden">
      <form
        className="grid gap-4 p-4"
        onSubmit={(event) => {
          event.preventDefault()
          void saveDetails(event.currentTarget)
        }}
      >
        <div className="flex flex-wrap items-center justify-between gap-4 border-b pb-3">
          <div className="flex items-center gap-2">
            <h3 className="font-semibold text-foreground">{collection.name}</h3>
            <StatusBadge
              label={collection.status}
              tone={collection.status === "active" ? "green" : "gray"}
            />
          </div>
          <div className="flex items-center gap-2">
            <Label htmlFor={`${collection.id}-status`} className="text-xs font-semibold">
              Status
            </Label>
            <select
              id={`${collection.id}-status`}
              name="status"
              defaultValue={collection.status}
              className="h-8 rounded-md border border-input bg-background px-2.5 text-xs outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink"
            >
              <option value="draft">Draft</option>
              <option value="active">Active</option>
            </select>
          </div>
        </div>

        <CollectionFields collection={collection} />

        <div className="flex items-center justify-between border-t pt-4">
          <Button
            type="button"
            variant="outline"
            size="sm"
            disabled={busy}
            onClick={async () => {
              if (!confirm("Archive this collection?")) return
              setBusy(true)
              try {
                const result = await archiveStorefrontCollectionAction(collection.id)
                if (!result.ok) throw new Error(result.message)
                onArchive()
                toast.success("Collection archived.")
              } catch (error) {
                toast.error(error instanceof Error ? error.message : "Could not archive collection.")
              } finally {
                setBusy(false)
              }
            }}
          >
            <Trash2Icon aria-hidden /> Archive
          </Button>
          <Button type="submit" size="sm" disabled={busy}>
            {busy && <Loader2Icon className="animate-spin" aria-hidden />} Save details
          </Button>
        </div>
      </form>

      <div className="border-t bg-muted/10 p-4">
        <h4 className="text-xs font-bold uppercase tracking-wider text-muted-foreground">
          Assigned Ready-Stock Products ({selected.length})
        </h4>

        <div className="mt-3">
          <Input
            id={`${collection.id}-product-search`}
            value={productQuery}
            onChange={(event) => setProductQuery(event.target.value)}
            placeholder="Filter ready-stock products to add..."
            className="text-xs"
          />
        </div>

        <div className="mt-3 grid max-h-48 gap-2 overflow-y-auto rounded-lg border p-2 bg-background sm:grid-cols-2">
          {eligibleProducts.map((product) => (
            <label
              key={product.id}
              className="flex items-center gap-2.5 rounded-md p-2 text-xs hover:bg-muted/50 cursor-pointer"
            >
              <input
                type="checkbox"
                checked={selected.includes(product.id)}
                onChange={(event) =>
                  setSelected((current) =>
                    event.target.checked
                      ? [...current, product.id]
                      : current.filter((id) => id !== product.id)
                  )
                }
                className="size-4 accent-brand-accent-ink"
              />
              <span className="truncate font-medium text-foreground">{product.name}</span>
            </label>
          ))}
          {eligibleProducts.length === 0 && (
            <p className="col-span-2 text-center text-xs text-muted-foreground py-4">
              No matching ready-stock products found.
            </p>
          )}
        </div>

        {selected.length > 0 && (
          <div className="mt-4">
            <p className="text-xs font-semibold text-foreground mb-2">
              Collection Display Order:
            </p>
            <ol className="divide-y rounded-lg border bg-background">
              {selected.map((id, index) => {
                const product = products.find((item) => item.id === id)
                const name = product?.name ?? id
                const ineligible = !isProductEligibleForCollection(product)

                return (
                  <li key={id} className="flex items-center justify-between gap-2 p-2 px-3 text-xs">
                    <span className="min-w-0 flex-1 truncate">
                      <span className="font-mono text-muted-foreground mr-2">{index + 1}.</span>
                      <span className="font-medium text-foreground">{name}</span>
                      {ineligible && (
                        <span className="ml-2 text-destructive font-semibold">
                          (Not eligible)
                        </span>
                      )}
                    </span>
                    <div className="flex items-center gap-1 shrink-0">
                      <Button
                        type="button"
                        variant="outline"
                        size="icon-sm"
                        aria-label={`Move ${name} up`}
                        disabled={index === 0}
                        onClick={() => setSelected((current) => move(current, index, index - 1))}
                      >
                        <ArrowUpIcon aria-hidden />
                      </Button>
                      <Button
                        type="button"
                        variant="outline"
                        size="icon-sm"
                        aria-label={`Move ${name} down`}
                        disabled={index === selected.length - 1}
                        onClick={() => setSelected((current) => move(current, index, index + 1))}
                      >
                        <ArrowDownIcon aria-hidden />
                      </Button>
                      <Button
                        type="button"
                        variant="ghost"
                        size="icon-sm"
                        aria-label={`Remove ${name} from collection`}
                        onClick={() =>
                          setSelected((current) => current.filter((item) => item !== id))
                        }
                      >
                        <XIcon aria-hidden className="size-3.5 text-muted-foreground hover:text-destructive" />
                      </Button>
                    </div>
                  </li>
                )
              })}
            </ol>
          </div>
        )}

        <div className="mt-4 flex justify-end">
          <Button
            size="sm"
            type="button"
            disabled={savingProducts || busy}
            onClick={() => void saveProducts()}
          >
            {savingProducts && <Loader2Icon className="animate-spin" aria-hidden />}
            Save product order
          </Button>
        </div>
      </div>
    </Card>
  )
}

function CollectionFields({
  collection,
}: {
  collection?: StorefrontCollection
}) {
  return (
    <div className="grid gap-4 sm:grid-cols-2">
      <div className="grid gap-1.5">
        <Label htmlFor={`${collection?.id ?? "new"}-name`}>Collection Name</Label>
        <Input
          id={`${collection?.id ?? "new"}-name`}
          name="name"
          defaultValue={collection?.name}
          placeholder="E.g. Summer Essentials"
          required
        />
      </div>
      <div className="grid gap-1.5">
        <Label htmlFor={`${collection?.id ?? "new"}-slug`}>URL Slug</Label>
        <Input
          id={`${collection?.id ?? "new"}-slug`}
          name="slug"
          defaultValue={collection?.slug}
          placeholder="summer-essentials"
          required
        />
      </div>
      <div className="grid gap-1.5 sm:col-span-2">
        <Label htmlFor={`${collection?.id ?? "new"}-description`}>Description</Label>
        <Input
          id={`${collection?.id ?? "new"}-description`}
          name="description"
          defaultValue={collection?.description}
          placeholder="Brief summary of this collection..."
        />
      </div>
      <div className="grid gap-1.5">
        <Label htmlFor={`${collection?.id ?? "new"}-starts`}>Start Date (Optional)</Label>
        <Input
          id={`${collection?.id ?? "new"}-starts`}
          name="starts_at"
          type="datetime-local"
          defaultValue={localDate(collection?.starts_at)}
        />
      </div>
      <div className="grid gap-1.5">
        <Label htmlFor={`${collection?.id ?? "new"}-ends`}>End Date (Optional)</Label>
        <Input
          id={`${collection?.id ?? "new"}-ends`}
          name="ends_at"
          type="datetime-local"
          defaultValue={localDate(collection?.ends_at)}
        />
      </div>
    </div>
  )
}
