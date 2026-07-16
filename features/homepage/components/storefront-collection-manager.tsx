"use client"

import { ArrowDownIcon, ArrowUpIcon, Loader2Icon, PlusIcon, Trash2Icon } from "lucide-react"
import { useState } from "react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { archiveStorefrontCollectionAction, createStorefrontCollectionAction, reorderHomepageSectionsAction, replaceStorefrontCollectionProductsAction, updateHomepageSectionAction, updateStorefrontCollectionAction } from "@/features/homepage/actions/storefront-collection-actions"
import type { Product } from "@/lib/domain/catalog"
import type { HomepageSection, StorefrontCollection, StorefrontCollectionInput } from "@/lib/domain/homepage"

function move<T>(items: T[], from: number, to: number) { const next = [...items]; const [item] = next.splice(from, 1); if (item !== undefined) next.splice(to, 0, item); return next }
function localDate(value?: string) { return value ? new Date(value).toISOString().slice(0, 16) : "" }
function collectionInput(data: FormData, status: StorefrontCollectionInput["status"]): StorefrontCollectionInput { return { name: String(data.get("name") ?? ""), slug: String(data.get("slug") ?? ""), description: String(data.get("description") ?? ""), status, starts_at: data.get("starts_at") ? new Date(String(data.get("starts_at"))).toISOString() : undefined, ends_at: data.get("ends_at") ? new Date(String(data.get("ends_at"))).toISOString() : undefined } }

export function StorefrontCollectionManager({ initialCollections, initialSections, products }: { initialCollections: StorefrontCollection[]; initialSections: HomepageSection[]; products: Product[] }) {
  const [collections, setCollections] = useState(initialCollections)
  const [sections, setSections] = useState(initialSections)
  const [busy, setBusy] = useState(false)

  async function create(form: HTMLFormElement) { setBusy(true); const result = await createStorefrontCollectionAction(collectionInput(new FormData(form), "draft")); setBusy(false); if (!result.ok) return toast.error(result.message); setCollections((current) => [result.data, ...current]); form.reset(); toast.success("Collection created as a draft.") }
  async function reorder(index: number, direction: -1 | 1) { const next = move(sections, index, index + direction); setBusy(true); const result = await reorderHomepageSectionsAction(next.map((section) => section.id)); setBusy(false); if (!result.ok) return toast.error(result.message); setSections(result.data); toast.success("Homepage order updated.") }

  return <div className="grid gap-8">
    <section aria-labelledby="homepage-layout-title">
      <div className="mb-4"><h2 id="homepage-layout-title" className="text-lg font-semibold">Homepage layout</h2><p className="mt-1 text-sm text-muted-foreground">Edit section copy, visibility, and order below the fixed hero.</p></div>
      <div className="divide-y rounded-lg border">{sections.map((section, index) => <SectionRow key={section.id} section={section} first={index === 0} last={index === sections.length - 1} busy={busy} onMove={(direction) => void reorder(index, direction)} onChange={(value) => setSections((current) => current.map((item) => item.id === value.id ? value : item))} />)}</div>
    </section>

    <section aria-labelledby="collections-title">
      <div className="mb-4"><h2 id="collections-title" className="text-lg font-semibold">Curated collections</h2><p className="mt-1 text-sm text-muted-foreground">Create ready-stock collections such as Limited collection and place them in the homepage order.</p></div>
      <form className="grid gap-4 rounded-lg border p-4" onSubmit={(event) => { event.preventDefault(); void create(event.currentTarget) }}><h3 className="font-semibold">New collection</h3><CollectionFields /><Button className="justify-self-end" disabled={busy}><PlusIcon aria-hidden /> Create draft</Button></form>
      <div className="mt-4 grid gap-4">{collections.map((collection) => <CollectionEditor key={collection.id} collection={collection} products={products} onChange={(value) => setCollections((current) => current.map((item) => item.id === value.id ? value : item))} onArchive={() => setCollections((current) => current.filter((item) => item.id !== collection.id))} />)}{collections.length === 0 && <p className="rounded-lg border border-dashed p-8 text-center text-sm text-muted-foreground">No curated collections yet.</p>}</div>
    </section>
  </div>
}

function SectionRow({ section, first, last, busy, onMove, onChange }: { section: HomepageSection; first: boolean; last: boolean; busy: boolean; onMove: (direction: -1 | 1) => void; onChange: (section: HomepageSection) => void }) {
  const [saving, setSaving] = useState(false)
  return <form className="grid gap-4 p-4 lg:grid-cols-[1fr_1fr_auto] lg:items-end" onSubmit={async (event) => { event.preventDefault(); const data = new FormData(event.currentTarget); setSaving(true); const result = await updateHomepageSectionAction(section.id, { title: data.get("title"), description: data.get("description"), action_label: data.get("action_label"), enabled: data.get("enabled") === "on" }); setSaving(false); if (!result.ok) return toast.error(result.message); onChange(result.data); toast.success("Section updated.") }}>
    <div className="grid gap-3"><div className="flex items-center gap-2"><span className="text-xs font-semibold text-muted-foreground">{section.kind.replaceAll("_", " ")}</span><label className="ml-auto flex items-center gap-2 text-sm"><input name="enabled" type="checkbox" defaultChecked={section.enabled} /> Visible</label></div><div><Label htmlFor={`${section.id}-title`}>Title</Label><Input id={`${section.id}-title`} name="title" defaultValue={section.title} required /></div></div>
    <div className="grid gap-3"><div><Label htmlFor={`${section.id}-description`}>Description</Label><Input id={`${section.id}-description`} name="description" defaultValue={section.description} /></div><div><Label htmlFor={`${section.id}-action`}>Action label</Label><Input id={`${section.id}-action`} name="action_label" defaultValue={section.action_label} /></div></div>
    <div className="flex gap-2"><Button type="button" variant="outline" size="icon" aria-label={`Move ${section.title} up`} disabled={first || busy} onClick={() => onMove(-1)}><ArrowUpIcon aria-hidden /></Button><Button type="button" variant="outline" size="icon" aria-label={`Move ${section.title} down`} disabled={last || busy} onClick={() => onMove(1)}><ArrowDownIcon aria-hidden /></Button><Button disabled={saving}>{saving && <Loader2Icon className="animate-spin" aria-hidden />} Save</Button></div>
  </form>
}

function CollectionEditor({ collection, products, onChange, onArchive }: { collection: StorefrontCollection; products: Product[]; onChange: (collection: StorefrontCollection) => void; onArchive: () => void }) {
  const [busy, setBusy] = useState(false)
  const [selected, setSelected] = useState(collection.products.map((item) => item.product_id))
  const [productQuery, setProductQuery] = useState("")
  async function saveDetails(form: HTMLFormElement) { const data = new FormData(form); setBusy(true); const result = await updateStorefrontCollectionAction(collection.id, collectionInput(data, String(data.get("status")) as StorefrontCollectionInput["status"])); setBusy(false); if (!result.ok) return toast.error(result.message); onChange(result.data); toast.success("Collection updated.") }
  async function saveProducts() { setBusy(true); const result = await replaceStorefrontCollectionProductsAction(collection.id, selected); setBusy(false); if (!result.ok) return toast.error(result.message); onChange(result.data); toast.success("Collection products updated.") }
  const eligibleProducts = products.filter((product) => product.status !== "archived" && product.selling_mode === "ready_stock" && product.name.toLowerCase().includes(productQuery.toLowerCase()))
  return <article className="rounded-lg border p-4"><form className="grid gap-4" onSubmit={(event) => { event.preventDefault(); void saveDetails(event.currentTarget) }}><div className="flex items-end justify-between gap-4"><h3 className="font-semibold">{collection.name}</h3><div><Label htmlFor={`${collection.id}-status`}>Status</Label><select id={`${collection.id}-status`} name="status" defaultValue={collection.status} className="block h-8 rounded-md border bg-background px-2 text-sm"><option value="draft">Draft</option><option value="active">Active</option></select></div></div><CollectionFields collection={collection} /><div className="flex justify-between"><Button type="button" variant="outline" disabled={busy} onClick={async () => { if (!confirm("Archive this collection?")) return; setBusy(true); const result = await archiveStorefrontCollectionAction(collection.id); setBusy(false); if (!result.ok) return toast.error(result.message); onArchive(); toast.success("Collection archived.") }}><Trash2Icon aria-hidden /> Archive</Button><Button disabled={busy}>Save details</Button></div></form>
    <div className="mt-5 border-t pt-5"><h4 className="text-sm font-semibold">Products</h4><div className="mt-3"><Label htmlFor={`${collection.id}-product-search`}>Find ready-stock products</Label><Input id={`${collection.id}-product-search`} value={productQuery} onChange={(event) => setProductQuery(event.target.value)} placeholder="Search by product name" /></div><div className="mt-3 grid max-h-64 gap-2 overflow-y-auto sm:grid-cols-2">{eligibleProducts.map((product) => <label key={product.id} className="flex min-h-10 items-center gap-2 rounded-md bg-secondary px-3 text-sm"><input type="checkbox" checked={selected.includes(product.id)} onChange={(event) => setSelected((current) => event.target.checked ? [...current, product.id] : current.filter((id) => id !== product.id))} />{product.name}</label>)}</div><ol className="mt-4 divide-y rounded-md border">{selected.map((id, index) => { const product = products.find((item) => item.id === id); const name = product?.name ?? id; const warning = !product || product.status === "archived" || product.selling_mode !== "ready_stock"; return <li key={id} className="flex min-h-11 items-center gap-2 px-3 text-sm"><span className="flex-1">{index + 1}. {name}{warning ? <span className="ml-2 text-destructive">Not publicly eligible</span> : null}</span><Button type="button" variant="ghost" size="icon" aria-label={`Move ${name} up`} disabled={index === 0} onClick={() => setSelected((current) => move(current, index, index - 1))}><ArrowUpIcon aria-hidden /></Button><Button type="button" variant="ghost" size="icon" aria-label={`Move ${name} down`} disabled={index === selected.length - 1} onClick={() => setSelected((current) => move(current, index, index + 1))}><ArrowDownIcon aria-hidden /></Button></li> })}</ol><Button className="mt-4" type="button" disabled={busy} onClick={() => void saveProducts()}>Save product order</Button></div>
  </article>
}

function CollectionFields({ collection }: { collection?: StorefrontCollection }) { return <div className="grid gap-4 sm:grid-cols-2"><div><Label htmlFor={`${collection?.id ?? "new"}-name`}>Name</Label><Input id={`${collection?.id ?? "new"}-name`} name="name" defaultValue={collection?.name} required /></div><div><Label htmlFor={`${collection?.id ?? "new"}-slug`}>Slug</Label><Input id={`${collection?.id ?? "new"}-slug`} name="slug" defaultValue={collection?.slug} placeholder="limited-collection" required /></div><div className="sm:col-span-2"><Label htmlFor={`${collection?.id ?? "new"}-description`}>Description</Label><Input id={`${collection?.id ?? "new"}-description`} name="description" defaultValue={collection?.description} /></div><div><Label htmlFor={`${collection?.id ?? "new"}-starts`}>Starts (optional)</Label><Input id={`${collection?.id ?? "new"}-starts`} name="starts_at" type="datetime-local" defaultValue={localDate(collection?.starts_at)} /></div><div><Label htmlFor={`${collection?.id ?? "new"}-ends`}>Ends (optional)</Label><Input id={`${collection?.id ?? "new"}-ends`} name="ends_at" type="datetime-local" defaultValue={localDate(collection?.ends_at)} /></div></div> }
