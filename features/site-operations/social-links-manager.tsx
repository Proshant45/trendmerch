"use client"

import { useState, useTransition } from "react"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import type { BusinessSocialLink } from "@/lib/api/site-operations"
import { deleteSocialLinkAction, reorderSocialLinksAction, saveSocialLinkAction } from "./actions"

export function SocialLinksManager({ initial }: { initial: BusinessSocialLink[] }) {
  const [items, setItems] = useState(initial)
  const [platform, setPlatform] = useState<BusinessSocialLink["platform"]>("facebook")
  const [url, setURL] = useState("")
  const [pending, start] = useTransition()
  const move = (index: number, direction: number) => { const next = [...items]; const target = index + direction; if (target < 0 || target >= next.length) return; [next[index], next[target]] = [next[target], next[index]]; setItems(next); start(async () => reorderSocialLinksAction(next.map((item) => item.id))) }
  return <div className="grid gap-4">
    <div className="grid gap-3 sm:grid-cols-[10rem_1fr_auto]"><select className="min-h-10 rounded-md border bg-background px-3 text-sm capitalize" value={platform} onChange={(event) => setPlatform(event.target.value as BusinessSocialLink["platform"])}>{["facebook", "instagram", "tiktok", "youtube", "whatsapp"].map((value) => <option key={value}>{value}</option>)}</select><Input type="url" value={url} onChange={(event) => setURL(event.target.value)} placeholder="https://…" /><Button disabled={pending || !url} onClick={() => start(async () => { await saveSocialLinkAction(null, { platform, url, enabled: true, sort_order: items.length }); location.reload() })}>Add</Button></div>
    {items.map((item, index) => <div key={item.id} className="flex flex-wrap items-center gap-2 rounded-lg border p-3"><span className="min-w-48 flex-1 truncate text-sm"><b className="capitalize">{item.platform}</b> · {item.url} · {item.enabled ? "enabled" : "disabled"}</span><Button size="sm" variant="outline" disabled={index === 0} onClick={() => move(index, -1)}>↑</Button><Button size="sm" variant="outline" disabled={index === items.length - 1} onClick={() => move(index, 1)}>↓</Button><Button size="sm" variant="outline" onClick={() => start(async () => { await saveSocialLinkAction(item.id, { platform: item.platform, url: item.url, enabled: !item.enabled, sort_order: item.sort_order }); location.reload() })}>{item.enabled ? "Disable" : "Enable"}</Button><Button size="sm" variant="destructive" onClick={() => start(async () => { await deleteSocialLinkAction(item.id); setItems((value) => value.filter((entry) => entry.id !== item.id)) })}>Delete</Button></div>)}
  </div>
}
