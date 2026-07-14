"use client"

import Image from "next/image"
import { ImageIcon, Loader2Icon, Trash2Icon, UploadIcon } from "lucide-react"
import { useId, useState } from "react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import {
  deleteCategoryImageAction,
  requestCategoryImageUploadURLAction,
  setCategoryImageAction,
} from "@/features/catalog/actions/catalog-actions"
import { prepareProductImageUpload } from "@/features/catalog/image-upload"
import type { Category } from "@/lib/domain/catalog"

export function CategoryImageEditor({ category, onChange }: { category: Category; onChange: (category: Category) => void }) {
  const inputId = useId()
  const [altText, setAltText] = useState(category.image_alt_text ?? "")
  const [savedAltText, setSavedAltText] = useState(category.image_alt_text ?? "")
  const [busy, setBusy] = useState(false)

  async function upload(file: File) {
    setBusy(true)
    try {
      const prepared = await prepareProductImageUpload(file)
      const upload = await requestCategoryImageUploadURLAction(category.id, {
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
      const saved = await setCategoryImageAction(category.id, {
        object_key: upload.data.object_key,
        url: upload.data.public_url,
        alt_text: altText,
      })
      if (!saved.ok) throw new Error(saved.message)
      onChange(saved.data)
      setSavedAltText(altText)
      toast.success("Category image updated.")
    } catch (error) {
      toast.error(error instanceof Error ? error.message : "Could not upload category image.")
    } finally {
      setBusy(false)
    }
  }

  async function remove() {
    setBusy(true)
    const result = await deleteCategoryImageAction(category.id)
    setBusy(false)
    if (!result.ok) return toast.error(result.message)
    onChange(result.data)
    setAltText("")
    setSavedAltText("")
    toast.success("Category image removed.")
  }

  async function saveDescription() {
    if (!category.image_object_key || !category.image_url) return
    setBusy(true)
    const result = await setCategoryImageAction(category.id, { object_key: category.image_object_key, url: category.image_url, alt_text: altText })
    setBusy(false)
    if (!result.ok) return toast.error(result.message)
    onChange(result.data)
    setSavedAltText(altText)
    toast.success("Image description saved.")
  }

  return (
    <div className="grid gap-3 rounded-md border p-3">
      <div className="flex items-center gap-3">
        <div className="relative grid aspect-[4/5] w-20 shrink-0 place-items-center overflow-hidden rounded-md bg-muted">
          {category.image_url ? (
            <Image src={category.image_url} alt="" fill sizes="80px" className="object-cover" />
          ) : (
            <ImageIcon className="size-6 text-muted-foreground" aria-hidden />
          )}
        </div>
        <div className="min-w-0 flex-1 space-y-2">
          <div>
            <Label htmlFor={inputId}>Storefront card image</Label>
            <p className="text-xs text-muted-foreground">Use a portrait product or lifestyle image. JPEG, PNG, WebP, or GIF; maximum 5 MB.</p>
          </div>
          <Input
            id={inputId}
            type="file"
            accept="image/jpeg,image/png,image/webp,image/gif"
            disabled={busy}
            onChange={(event) => {
              const file = event.target.files?.[0]
              event.target.value = ""
              if (file) void upload(file)
            }}
          />
        </div>
      </div>
      <div className="grid gap-1.5">
        <Label htmlFor={`${inputId}-alt`}>Image description (optional)</Label>
        <Input id={`${inputId}-alt`} value={altText} onChange={(event) => setAltText(event.target.value)} placeholder={`${category.name} merchandise`} disabled={busy} />
      </div>
      <div className="flex justify-between gap-2">
        {category.image_url ? <Button type="button" variant="outline" size="sm" disabled={busy} onClick={() => void remove()}><Trash2Icon aria-hidden /> Remove</Button> : <span />}
        {category.image_url && altText !== savedAltText ? <Button type="button" size="sm" disabled={busy} onClick={() => void saveDescription()}>Save description</Button> : <span className="inline-flex items-center gap-2 text-xs text-muted-foreground">{busy ? <><Loader2Icon className="size-3.5 animate-spin" aria-hidden /> Saving…</> : <><UploadIcon className="size-3.5" aria-hidden /> Image ready</>}</span>}
      </div>
    </div>
  )
}
