"use client"

import { ArrowDownIcon, ArrowUpIcon, Loader2Icon, PlusIcon, Trash2Icon } from "lucide-react"
import { useState, useTransition } from "react"

import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Textarea } from "@/components/ui/textarea"
import { deleteProductContentSectionAction, reorderProductContentSectionsAction, saveProductContentSectionAction } from "@/features/catalog/actions/catalog-actions"
import type { ProductContentSection } from "@/lib/domain/catalog"

export function ProductContentManager({ productId, initialSections }: { productId: string; initialSections: ProductContentSection[] }) {
  const [sections, setSections] = useState(initialSections)
  const [message, setMessage] = useState("")
  const [pending, startTransition] = useTransition()

  function move(index: number, direction: -1 | 1) {
    const destination = index + direction
    if (destination < 0 || destination >= sections.length) return
    const next = [...sections]
    ;[next[index], next[destination]] = [next[destination], next[index]]
    setSections(next.map((section, sort_order) => ({ ...section, sort_order })))
    startTransition(async () => {
      const result = await reorderProductContentSectionsAction(productId, next.map((section) => section.id))
      setMessage(result.ok ? "Section order saved." : result.message)
      if (!result.ok) setSections(sections)
    })
  }

  return (
    <div className="grid gap-4">
      <div><h3 className="font-semibold">Storefront content sections</h3><p className="mt-1 text-sm text-muted-foreground">Add ordered blocks for materials, fit, care, shipping, highlights, or custom information.</p></div>
      {sections.map((section, index) => (
        <form key={section.id} className="grid gap-3 rounded-md border p-4" action={(formData) => startTransition(async () => {
          const result = await saveProductContentSectionAction(productId, section.id, { section_type: formData.get("section_type"), title: formData.get("title"), body: formData.get("body"), sort_order: section.sort_order })
          setMessage(result.ok ? "Section saved." : result.message)
        })}>
          <div className="grid gap-3 sm:grid-cols-[1fr_2fr_auto]">
            <Input name="section_type" defaultValue={section.section_type} aria-label="Section type" required />
            <Input name="title" defaultValue={section.title} aria-label="Section title" required />
            <div className="flex gap-1">
              <Button type="button" size="icon-sm" variant="outline" disabled={pending || index === 0} onClick={() => move(index, -1)} aria-label="Move section up"><ArrowUpIcon /></Button>
              <Button type="button" size="icon-sm" variant="outline" disabled={pending || index === sections.length - 1} onClick={() => move(index, 1)} aria-label="Move section down"><ArrowDownIcon /></Button>
              <Button type="button" size="icon-sm" variant="destructive" disabled={pending} onClick={() => startTransition(async () => {
                const result = await deleteProductContentSectionAction(productId, section.id)
                if (result.ok) setSections((current) => current.filter((item) => item.id !== section.id))
                setMessage(result.ok ? "Section deleted." : result.message)
              })} aria-label="Delete section"><Trash2Icon /></Button>
            </div>
          </div>
          <Textarea name="body" defaultValue={section.body} aria-label="Section content" rows={4} required />
          <div className="flex justify-end"><Button type="submit" size="sm" disabled={pending}>{pending ? <Loader2Icon className="animate-spin" /> : null} Save section</Button></div>
        </form>
      ))}
      <form className="grid gap-3 rounded-md border border-dashed p-4" action={(formData) => startTransition(async () => {
        const result = await saveProductContentSectionAction(productId, null, { section_type: formData.get("section_type"), title: formData.get("title"), body: formData.get("body"), sort_order: sections.length })
        setMessage(result.ok ? "Section added. Refreshing…" : result.message)
        if (result.ok) window.location.reload()
      })}>
        <div className="grid gap-3 sm:grid-cols-2"><Input aria-label="New section type" name="section_type" placeholder="Section type, e.g. highlights" required /><Input aria-label="New section title" name="title" placeholder="Customer-facing title" required /></div>
        <Textarea aria-label="New section content" name="body" placeholder="Section content" rows={3} required />
        <div className="flex justify-end"><Button type="submit" size="sm" variant="outline" disabled={pending}><PlusIcon /> Add section</Button></div>
      </form>
      {message ? <p className="text-sm text-muted-foreground" role="status">{message}</p> : null}
    </div>
  )
}
