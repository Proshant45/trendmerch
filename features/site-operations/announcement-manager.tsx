"use client"

import { useState, useTransition } from "react"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import type { AdminAnnouncement } from "@/lib/api/site-operations"
import { deleteAnnouncementAction, reorderAnnouncementsAction, saveAnnouncementAction } from "./actions"

export function AnnouncementManager({ initial }: { initial: AdminAnnouncement[] }) {
  const [items, setItems] = useState(initial)
  const [pending, start] = useTransition()
  const [message, setMessage] = useState("")
  const [label, setLabel] = useState("")
  const [url, setURL] = useState("")
  const [startsAt, setStartsAt] = useState("")
  const [endsAt, setEndsAt] = useState("")
  const input = (item: AdminAnnouncement, changes: Partial<AdminAnnouncement> = {}) => ({ message: item.message, action_label: item.action_label ?? "", action_url: item.action_url ?? "", enabled: item.enabled, starts_at: item.starts_at ?? "", ends_at: item.ends_at ?? "", sort_order: item.sort_order, ...changes })
  const add = () => start(async () => { await saveAnnouncementAction(null, { message, action_label: label, action_url: url, enabled: true, starts_at: startsAt ? new Date(startsAt).toISOString() : "", ends_at: endsAt ? new Date(endsAt).toISOString() : "", sort_order: items.length }); location.reload() })
  const move = (index: number, direction: number) => { const next = [...items]; const target = index + direction; if (target < 0 || target >= next.length) return; [next[index], next[target]] = [next[target], next[index]]; setItems(next); start(async () => reorderAnnouncementsAction(next.map((item) => item.id))) }
  return <div className="grid gap-6">
    <div className="grid gap-3 rounded-xl border p-4"><h2 className="font-semibold">Add announcement</h2><Input value={message} onChange={(event) => setMessage(event.target.value)} maxLength={240} placeholder="Announcement message" /><div className="grid gap-3 sm:grid-cols-2"><Input value={label} onChange={(event) => setLabel(event.target.value)} placeholder="Action label (optional)" /><Input value={url} onChange={(event) => setURL(event.target.value)} placeholder="Action URL (optional)" /><label className="grid gap-1 text-xs font-medium">Starts<input className="min-h-10 rounded-md border bg-background px-3 text-sm" type="datetime-local" value={startsAt} onChange={(event) => setStartsAt(event.target.value)} /></label><label className="grid gap-1 text-xs font-medium">Ends<input className="min-h-10 rounded-md border bg-background px-3 text-sm" type="datetime-local" value={endsAt} onChange={(event) => setEndsAt(event.target.value)} /></label></div><Button disabled={pending || !message.trim() || (Boolean(label) !== Boolean(url))} onClick={add}>Add announcement</Button></div>
    <div className="grid gap-3">{items.map((item, index) => <div key={item.id} className="flex flex-wrap items-center gap-2 rounded-xl border p-4"><div className="min-w-64 flex-1"><p className="font-medium">{item.message}</p><p className="text-xs text-muted-foreground">{item.enabled ? "Enabled" : "Disabled"}{item.starts_at ? ` · starts ${new Date(item.starts_at).toLocaleString()}` : ""}{item.ends_at ? ` · ends ${new Date(item.ends_at).toLocaleString()}` : ""}</p></div><Button variant="outline" size="sm" onClick={() => move(index, -1)} disabled={pending || index === 0}>↑</Button><Button variant="outline" size="sm" onClick={() => move(index, 1)} disabled={pending || index === items.length - 1}>↓</Button><Button variant="outline" size="sm" onClick={() => { const next = window.prompt("Announcement message", item.message); if (next?.trim()) start(async () => { await saveAnnouncementAction(item.id, input(item, { message: next })); location.reload() }) }}>Edit</Button><Button variant="outline" size="sm" onClick={() => start(async () => { await saveAnnouncementAction(item.id, input(item, { enabled: !item.enabled })); location.reload() })}>{item.enabled ? "Disable" : "Enable"}</Button><Button variant="destructive" size="sm" onClick={() => start(async () => { await deleteAnnouncementAction(item.id); setItems((value) => value.filter((entry) => entry.id !== item.id)) })}>Delete</Button></div>)}</div>
  </div>
}
