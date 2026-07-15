"use client"

import Image from "next/image"
import { ImageIcon, Loader2Icon, PlusIcon, Trash2Icon } from "lucide-react"
import { useState } from "react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { prepareProductImageUpload } from "@/features/catalog/image-upload"
import { archiveHeroSlideAction, createHeroSlideAction, requestHeroImageUploadURLAction, updateHeroSlideAction } from "@/features/homepage/actions/hero-slide-actions"
import { HERO_SLIDE_STATUSES, type AdminHeroSlide, type HeroSlideInput } from "@/lib/domain/homepage"

type Asset = { objectKey: string; url: string }
const emptySlide: HeroSlideInput = { alt_text: "", destination_url: "/shop", sort_order: 0, status: "inactive" }

function normalizeSlides(slides: AdminHeroSlide[]) {
  const seen = new Set<string>()

  return slides
    .filter((slide) => {
      if (seen.has(slide.id)) return false
      seen.add(slide.id)
      return true
    })
    .sort((a, b) => a.sort_order - b.sort_order)
}

async function uploadAsset(file: File): Promise<Asset> {
  const prepared = await prepareProductImageUpload(file)
  const upload = await requestHeroImageUploadURLAction({ filename: prepared.filename, content_type: prepared.contentType, content_length: prepared.contentLength })
  if (!upload.ok) throw new Error(upload.message)
  const response = await fetch(upload.data.upload_url, { method: "PUT", headers: { "Content-Type": prepared.contentType }, body: prepared.blob })
  if (!response.ok) throw new Error(`Storage upload failed (${response.status}).`)
  return { objectKey: upload.data.object_key, url: upload.data.public_url }
}

export function HeroSlideManager({ initialSlides }: { initialSlides: AdminHeroSlide[] }) {
  const [slides, setSlides] = useState(() => normalizeSlides(initialSlides))
  const [creating, setCreating] = useState(false)

  async function create(form: HTMLFormElement) {
    const data = new FormData(form)
    const desktop = data.get("desktop") as File
    const mobile = data.get("mobile") as File
    setCreating(true)
    try {
      const desktopAsset = desktop?.size ? await uploadAsset(desktop) : undefined
      const mobileAsset = mobile?.size ? await uploadAsset(mobile) : undefined
      const input: HeroSlideInput = {
        ...emptySlide,
        desktop_object_key: desktopAsset?.objectKey, desktop_image_url: desktopAsset?.url,
        mobile_object_key: mobileAsset?.objectKey, mobile_image_url: mobileAsset?.url,
        alt_text: String(data.get("alt_text") ?? ""), destination_url: String(data.get("destination_url") ?? "/shop"),
        sort_order: Number(data.get("sort_order") ?? 0), status: String(data.get("status")) as HeroSlideInput["status"],
      }
      const result = await createHeroSlideAction(input)
      if (!result.ok) throw new Error(result.message)
      setSlides((current) => normalizeSlides([...current, result.data]))
      form.reset(); toast.success("Hero slide created.")
    } catch (error) { toast.error(error instanceof Error ? error.message : "Could not create slide.") }
    finally { setCreating(false) }
  }

  return (
    <div className="grid gap-6">
      <form className="grid gap-4 rounded-lg border p-4" onSubmit={(event) => { event.preventDefault(); void create(event.currentTarget) }}>
        <div><h2 className="font-semibold">Add hero slide</h2><p className="mt-1 text-sm text-muted-foreground">Inactive drafts may be incomplete. Desktop artwork, description, and destination are required before activation; the mobile crop stays optional.</p></div>
        <SlideFields prefix="new" disabled={creating} />
        <Button type="submit" className="justify-self-end" disabled={creating}>{creating ? <Loader2Icon className="animate-spin" aria-hidden /> : <PlusIcon aria-hidden />} Add slide</Button>
      </form>
      <div className="grid gap-4 xl:grid-cols-2">
        {slides.map((slide) => <HeroSlideCard key={slide.id} slide={slide} onChange={(next) => setSlides((current) => normalizeSlides(current.map((item) => item.id === next.id ? next : item)))} onArchive={() => setSlides((current) => current.filter((item) => item.id !== slide.id))} />)}
      </div>
      {slides.length === 0 && <div className="grid place-items-center rounded-lg border border-dashed py-12 text-center"><ImageIcon className="size-8 text-muted-foreground" aria-hidden /><p className="mt-3 font-medium">No hero slides yet</p><p className="mt-1 text-sm text-muted-foreground">Add the first campaign above. Inactive slides are never shown publicly.</p></div>}
    </div>
  )
}

function HeroSlideCard({ slide, onChange, onArchive }: { slide: AdminHeroSlide; onChange: (slide: AdminHeroSlide) => void; onArchive: () => void }) {
  const [busy, setBusy] = useState(false)
  async function save(form: HTMLFormElement) {
    setBusy(true)
    try {
      const data = new FormData(form); const desktop = data.get("desktop") as File; const mobile = data.get("mobile") as File
      const desktopAsset = desktop?.size ? await uploadAsset(desktop) : undefined
      const mobileAsset = mobile?.size ? await uploadAsset(mobile) : undefined
      const input: HeroSlideInput = {
        desktop_object_key: desktopAsset?.objectKey ?? slide.desktop_object_key,
        desktop_image_url: desktopAsset?.url ?? slide.desktop_image_url,
        mobile_object_key: mobileAsset?.objectKey ?? slide.mobile_object_key,
        mobile_image_url: mobileAsset?.url ?? slide.mobile_image_url,
        alt_text: String(data.get("alt_text") ?? ""), destination_url: String(data.get("destination_url") ?? ""),
        sort_order: Number(data.get("sort_order") ?? 0), status: String(data.get("status")) as HeroSlideInput["status"],
      }
      const result = await updateHeroSlideAction(slide.id, input)
      if (!result.ok) throw new Error(result.message)
      onChange(result.data); toast.success("Hero slide updated.")
    } catch (error) { toast.error(error instanceof Error ? error.message : "Could not update slide.") }
    finally { setBusy(false) }
  }
  async function archive() {
    if (!confirm("Archive this hero slide?")) return
    setBusy(true); const result = await archiveHeroSlideAction(slide.id); setBusy(false)
    if (!result.ok) return toast.error(result.message)
    onArchive(); toast.success("Hero slide archived.")
  }
  async function removeMobile() {
    setBusy(true)
    const result = await updateHeroSlideAction(slide.id, {
      desktop_object_key: slide.desktop_object_key, desktop_image_url: slide.desktop_image_url,
      mobile_object_key: "", mobile_image_url: "", alt_text: slide.alt_text,
      destination_url: slide.destination_url, sort_order: slide.sort_order, status: slide.status,
    })
    setBusy(false)
    if (!result.ok) return toast.error(result.message)
    onChange(result.data); toast.success("Mobile crop removed.")
  }
  return <form className="overflow-hidden rounded-lg border" onSubmit={(event) => { event.preventDefault(); void save(event.currentTarget) }}>
    <div className="relative aspect-[4/5] bg-muted">{slide.desktop_image_url ? <Image src={slide.desktop_image_url} alt="" fill sizes="(min-width: 1280px) 40vw, 90vw" className="object-cover" /> : <ImageIcon className="absolute left-1/2 top-1/2 size-8 -translate-x-1/2 -translate-y-1/2 text-muted-foreground" aria-hidden />}{slide.mobile_image_url && <div className="absolute bottom-3 right-3 w-24 overflow-hidden rounded-md border-2 border-background bg-muted shadow-sm"><div className="relative aspect-square"><Image src={slide.mobile_image_url} alt="" fill sizes="96px" className="object-cover" /></div><Button type="button" variant="secondary" size="sm" className="w-full rounded-none" onClick={() => void removeMobile()} disabled={busy}>Remove</Button></div>}</div>
    <div className="grid gap-4 p-4"><SlideFields prefix={slide.id} slide={slide} disabled={busy} /><div className="flex justify-between"><Button type="button" variant="outline" onClick={() => void archive()} disabled={busy}><Trash2Icon aria-hidden /> Archive</Button><Button type="submit" disabled={busy}>{busy && <Loader2Icon className="animate-spin" aria-hidden />} Save changes</Button></div></div>
  </form>
}

function SlideFields({ prefix, slide, disabled }: { prefix: string; slide?: AdminHeroSlide; disabled: boolean }) {
  return <div className="grid gap-4">
    <div className="grid gap-4 sm:grid-cols-2"><div className="grid gap-1.5"><Label htmlFor={`${prefix}-desktop`}>Desktop artwork</Label><Input id={`${prefix}-desktop`} name="desktop" type="file" accept="image/jpeg,image/png,image/webp,image/gif" disabled={disabled} /></div><div className="grid gap-1.5"><Label htmlFor={`${prefix}-mobile`}>Mobile crop (optional)</Label><Input id={`${prefix}-mobile`} name="mobile" type="file" accept="image/jpeg,image/png,image/webp,image/gif" disabled={disabled} /></div></div>
    <div className="grid gap-1.5"><Label htmlFor={`${prefix}-alt`}>Image description</Label><Input id={`${prefix}-alt`} name="alt_text" defaultValue={slide?.alt_text} placeholder="Campaign artwork showing…" disabled={disabled} /></div>
    <div className="grid gap-1.5"><Label htmlFor={`${prefix}-destination`}>Destination</Label><Input id={`${prefix}-destination`} name="destination_url" defaultValue={slide?.destination_url ?? "/shop"} placeholder="/shop?category=t-shirts" disabled={disabled} /><p className="text-xs text-muted-foreground">Required when active. Internal paths only, beginning with /.</p></div>
    <div className="grid gap-4 sm:grid-cols-2"><div className="grid gap-1.5"><Label htmlFor={`${prefix}-sort`}>Sort order</Label><Input id={`${prefix}-sort`} name="sort_order" type="number" min="0" defaultValue={slide?.sort_order ?? 0} disabled={disabled} required /></div><div className="grid gap-1.5"><Label htmlFor={`${prefix}-status`}>Status</Label><select id={`${prefix}-status`} name="status" defaultValue={slide?.status ?? "inactive"} disabled={disabled} className="h-8 rounded-lg border border-input bg-transparent px-2.5 text-sm">{HERO_SLIDE_STATUSES.map((status) => <option key={status} value={status}>{status === "active" ? "Active" : "Inactive"}</option>)}</select></div></div>
  </div>
}
