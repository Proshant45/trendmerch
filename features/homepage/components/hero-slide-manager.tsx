"use client"

import Image from "next/image"
import { ImageIcon, Loader2Icon, PlusIcon, Trash2Icon } from "lucide-react"
import { useState } from "react"
import { toast } from "sonner"

import { StatusBadge } from "@/components/admin/status-badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { prepareProductImageUpload } from "@/features/catalog/image-upload"
import {
  archiveHeroSlideAction,
  createHeroSlideAction,
  requestHeroImageUploadURLAction,
  updateHeroSlideAction,
} from "@/features/homepage/actions/hero-slide-actions"
import { HERO_SLIDE_STATUSES, type AdminHeroSlide, type HeroSlideInput } from "@/lib/domain/homepage"

type Asset = { objectKey: string; url: string }
const emptySlide: HeroSlideInput = {
  alt_text: "",
  destination_url: "/shop",
  sort_order: 0,
  status: "inactive",
}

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
  const upload = await requestHeroImageUploadURLAction({
    filename: prepared.filename,
    content_type: prepared.contentType,
    content_length: prepared.contentLength,
  })
  if (!upload.ok) throw new Error(upload.message)
  const response = await fetch(upload.data.upload_url, {
    method: "PUT",
    headers: { "Content-Type": prepared.contentType },
    body: prepared.blob,
  })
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
        desktop_object_key: desktopAsset?.objectKey,
        desktop_image_url: desktopAsset?.url,
        mobile_object_key: mobileAsset?.objectKey,
        mobile_image_url: mobileAsset?.url,
        alt_text: String(data.get("alt_text") ?? ""),
        destination_url: String(data.get("destination_url") ?? "/shop"),
        sort_order: Number(data.get("sort_order") ?? 0),
        status: String(data.get("status")) as HeroSlideInput["status"],
      }
      const result = await createHeroSlideAction(input)
      if (!result.ok) throw new Error(result.message)
      setSlides((current) => normalizeSlides([...current, result.data]))
      form.reset()
      toast.success("Hero slide created.")
    } catch (error) {
      toast.error(error instanceof Error ? error.message : "Could not create slide.")
    } finally {
      setCreating(false)
    }
  }

  return (
    <div className="grid gap-6">
      <Card>
        <CardHeader className="border-b">
          <CardTitle className="text-base font-semibold flex items-center gap-2">
            <PlusIcon aria-hidden className="size-4 text-muted-foreground" />
            Add Hero Carousel Banner
          </CardTitle>
          <p className="mt-1 text-xs text-muted-foreground">
            Desktop artwork, alt text description, and target destination URL are required before publishing.
          </p>
        </CardHeader>
        <CardContent className="pt-5">
          <form
            className="grid gap-4"
            onSubmit={(event) => {
              event.preventDefault()
              void create(event.currentTarget)
            }}
          >
            <SlideFields prefix="new" disabled={creating} />
            <div className="flex justify-end pt-2">
              <Button type="submit" disabled={creating}>
                {creating ? <Loader2Icon className="animate-spin" aria-hidden /> : <PlusIcon aria-hidden />}
                Add slide
              </Button>
            </div>
          </form>
        </CardContent>
      </Card>

      <div className="grid gap-6 lg:grid-cols-2">
        {slides.map((slide) => (
          <HeroSlideCard
            key={slide.id}
            slide={slide}
            onChange={(next) =>
              setSlides((current) =>
                normalizeSlides(current.map((item) => (item.id === next.id ? next : item)))
              )
            }
            onArchive={() =>
              setSlides((current) => current.filter((item) => item.id !== slide.id))
            }
          />
        ))}
      </div>

      {slides.length === 0 && (
        <div className="flex flex-col items-center justify-center rounded-xl border border-dashed py-12 text-center">
          <ImageIcon className="size-8 text-muted-foreground/60" aria-hidden />
          <h3 className="mt-3 text-sm font-semibold text-foreground">No hero slides added yet</h3>
          <p className="mt-1 text-xs text-muted-foreground">
            Add your first campaign artwork above. Inactive slides stay hidden from customers.
          </p>
        </div>
      )}
    </div>
  )
}

function HeroSlideCard({
  slide,
  onChange,
  onArchive,
}: {
  slide: AdminHeroSlide
  onChange: (slide: AdminHeroSlide) => void
  onArchive: () => void
}) {
  const [busy, setBusy] = useState(false)

  async function save(form: HTMLFormElement) {
    setBusy(true)
    try {
      const data = new FormData(form)
      const desktop = data.get("desktop") as File
      const mobile = data.get("mobile") as File
      const desktopAsset = desktop?.size ? await uploadAsset(desktop) : undefined
      const mobileAsset = mobile?.size ? await uploadAsset(mobile) : undefined
      const input: HeroSlideInput = {
        desktop_object_key: desktopAsset?.objectKey ?? slide.desktop_object_key,
        desktop_image_url: desktopAsset?.url ?? slide.desktop_image_url,
        mobile_object_key: mobileAsset?.objectKey ?? slide.mobile_object_key,
        mobile_image_url: mobileAsset?.url ?? slide.mobile_image_url,
        alt_text: String(data.get("alt_text") ?? ""),
        destination_url: String(data.get("destination_url") ?? ""),
        sort_order: Number(data.get("sort_order") ?? 0),
        status: String(data.get("status")) as HeroSlideInput["status"],
      }
      const result = await updateHeroSlideAction(slide.id, input)
      if (!result.ok) throw new Error(result.message)
      onChange(result.data)
      toast.success("Hero slide updated.")
    } catch (error) {
      toast.error(error instanceof Error ? error.message : "Could not update slide.")
    } finally {
      setBusy(false)
    }
  }

  async function archive() {
    if (!confirm("Archive this hero slide?")) return
    setBusy(true)
    const result = await archiveHeroSlideAction(slide.id)
    setBusy(false)
    if (!result.ok) return toast.error(result.message)
    onArchive()
    toast.success("Hero slide archived.")
  }

  async function removeMobile() {
    setBusy(true)
    const result = await updateHeroSlideAction(slide.id, {
      desktop_object_key: slide.desktop_object_key,
      desktop_image_url: slide.desktop_image_url,
      mobile_object_key: "",
      mobile_image_url: "",
      alt_text: slide.alt_text,
      destination_url: slide.destination_url,
      sort_order: slide.sort_order,
      status: slide.status,
    })
    setBusy(false)
    if (!result.ok) return toast.error(result.message)
    onChange(result.data)
    toast.success("Mobile crop removed.")
  }

  return (
    <Card className="overflow-hidden">
      {/* Sleek landscape aspect ratio preview */}
      <div className="relative aspect-[16/7] w-full bg-muted/60 border-b">
        {slide.desktop_image_url ? (
          <Image
            src={slide.desktop_image_url}
            alt={slide.alt_text || "Hero slide desktop preview"}
            fill
            sizes="(min-width: 1024px) 50vw, 100vw"
            className="object-cover"
          />
        ) : (
          <div className="flex h-full w-full items-center justify-center text-muted-foreground">
            <ImageIcon className="size-8" aria-hidden />
          </div>
        )}

        <div className="absolute top-3 left-3">
          <StatusBadge
            label={slide.status === "active" ? "Active" : "Inactive"}
            tone={slide.status === "active" ? "green" : "gray"}
          />
        </div>

        {slide.mobile_image_url && (
          <div className="absolute bottom-3 right-3 w-20 overflow-hidden rounded-md border-2 border-background bg-background shadow-md">
            <div className="relative aspect-square">
              <Image
                src={slide.mobile_image_url}
                alt="Mobile artwork"
                fill
                sizes="80px"
                className="object-cover"
              />
            </div>
            <Button
              type="button"
              variant="secondary"
              size="xs"
              className="w-full rounded-none text-[10px] h-6"
              onClick={() => void removeMobile()}
              disabled={busy}
            >
              Remove
            </Button>
          </div>
        )}
      </div>

      <CardContent className="p-4">
        <form
          className="grid gap-4"
          onSubmit={(event) => {
            event.preventDefault()
            void save(event.currentTarget)
          }}
        >
          <SlideFields prefix={slide.id} slide={slide} disabled={busy} />
          <div className="flex items-center justify-between border-t pt-4">
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={() => void archive()}
              disabled={busy}
            >
              <Trash2Icon aria-hidden /> Archive
            </Button>
            <Button type="submit" size="sm" disabled={busy}>
              {busy && <Loader2Icon className="animate-spin" aria-hidden />} Save changes
            </Button>
          </div>
        </form>
      </CardContent>
    </Card>
  )
}

function SlideFields({
  prefix,
  slide,
  disabled,
}: {
  prefix: string
  slide?: AdminHeroSlide
  disabled: boolean
}) {
  return (
    <div className="grid gap-4">
      <div className="grid gap-4 sm:grid-cols-2">
        <div className="grid gap-1.5">
          <Label htmlFor={`${prefix}-desktop`}>Desktop Artwork</Label>
          <Input
            id={`${prefix}-desktop`}
            name="desktop"
            type="file"
            accept="image/jpeg,image/png,image/webp,image/gif"
            disabled={disabled}
            className="text-xs"
          />
        </div>
        <div className="grid gap-1.5">
          <Label htmlFor={`${prefix}-mobile`}>Mobile Crop (Optional)</Label>
          <Input
            id={`${prefix}-mobile`}
            name="mobile"
            type="file"
            accept="image/jpeg,image/png,image/webp,image/gif"
            disabled={disabled}
            className="text-xs"
          />
        </div>
      </div>

      <div className="grid gap-1.5">
        <Label htmlFor={`${prefix}-alt`}>Image Description (Alt Text)</Label>
        <Input
          id={`${prefix}-alt`}
          name="alt_text"
          defaultValue={slide?.alt_text}
          placeholder="Campaign artwork description..."
          disabled={disabled}
        />
      </div>

      <div className="grid gap-1.5">
        <Label htmlFor={`${prefix}-destination`}>Destination Link</Label>
        <Input
          id={`${prefix}-destination`}
          name="destination_url"
          defaultValue={slide?.destination_url ?? "/shop"}
          placeholder="/shop?category=t-shirts"
          disabled={disabled}
        />
        <p className="text-[11px] text-muted-foreground">
          Must begin with / (e.g. /shop, /drop/summer-2026).
        </p>
      </div>

      <div className="grid gap-4 sm:grid-cols-2">
        <div className="grid gap-1.5">
          <Label htmlFor={`${prefix}-sort`}>Sort Order</Label>
          <Input
            id={`${prefix}-sort`}
            name="sort_order"
            type="number"
            min="0"
            defaultValue={slide?.sort_order ?? 0}
            disabled={disabled}
            required
          />
        </div>
        <div className="grid gap-1.5">
          <Label htmlFor={`${prefix}-status`}>Status</Label>
          <select
            id={`${prefix}-status`}
            name="status"
            defaultValue={slide?.status ?? "inactive"}
            disabled={disabled}
            className="h-9 rounded-md border border-input bg-background px-3 text-xs outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink"
          >
            {HERO_SLIDE_STATUSES.map((status) => (
              <option key={status} value={status}>
                {status === "active" ? "Active" : "Inactive"}
              </option>
            ))}
          </select>
        </div>
      </div>
    </div>
  )
}
