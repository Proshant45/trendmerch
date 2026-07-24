"use client"

import { useState, useTransition } from "react"
import { useRouter } from "next/navigation"
import {
  ArrowDownIcon,
  ArrowUpIcon,
  Loader2Icon,
  MegaphoneIcon,
  PencilIcon,
  PlusIcon,
  Trash2Icon,
} from "lucide-react"

import { StatusBadge } from "@/components/admin/status-badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import type { AdminAnnouncement } from "@/lib/api/site-operations"
import { formatDateTime } from "@/lib/format/date"
import {
  deleteAnnouncementAction,
  reorderAnnouncementsAction,
  saveAnnouncementAction,
} from "./actions"

export function AnnouncementManager({ initial }: { initial: AdminAnnouncement[] }) {
  const router = useRouter()
  const [items, setItems] = useState(initial)
  const [pending, startTransition] = useTransition()

  // Form state for creating new announcement
  const [message, setMessage] = useState("")
  const [label, setLabel] = useState("")
  const [url, setURL] = useState("")
  const [startsAt, setStartsAt] = useState("")
  const [endsAt, setEndsAt] = useState("")

  // Inline edit state
  const [editingId, setEditingId] = useState<string | null>(null)
  const [editMessage, setEditMessage] = useState("")

  const add = () => {
    startTransition(async () => {
      await saveAnnouncementAction(null, {
        message,
        action_label: label,
        action_url: url,
        enabled: true,
        starts_at: startsAt ? new Date(startsAt).toISOString() : "",
        ends_at: endsAt ? new Date(endsAt).toISOString() : "",
        sort_order: items.length,
      })
      setMessage("")
      setLabel("")
      setURL("")
      setStartsAt("")
      setEndsAt("")
      router.refresh()
    })
  }

  const move = (index: number, direction: number) => {
    const next = [...items]
    const target = index + direction
    if (target < 0 || target >= next.length) return
    ;[next[index], next[target]] = [next[target], next[index]]
    setItems(next)
    startTransition(async () => {
      await reorderAnnouncementsAction(next.map((item) => item.id))
      router.refresh()
    })
  }

  const toggleEnabled = (item: AdminAnnouncement) => {
    startTransition(async () => {
      await saveAnnouncementAction(item.id, {
        message: item.message,
        action_label: item.action_label ?? "",
        action_url: item.action_url ?? "",
        enabled: !item.enabled,
        starts_at: item.starts_at ?? "",
        ends_at: item.ends_at ?? "",
        sort_order: item.sort_order,
      })
      setItems((prev) =>
        prev.map((i) => (i.id === item.id ? { ...i, enabled: !i.enabled } : i))
      )
      router.refresh()
    })
  }

  const saveEdit = (item: AdminAnnouncement) => {
    if (!editMessage.trim()) return
    startTransition(async () => {
      await saveAnnouncementAction(item.id, {
        message: editMessage,
        action_label: item.action_label ?? "",
        action_url: item.action_url ?? "",
        enabled: item.enabled,
        starts_at: item.starts_at ?? "",
        ends_at: item.ends_at ?? "",
        sort_order: item.sort_order,
      })
      setItems((prev) =>
        prev.map((i) => (i.id === item.id ? { ...i, message: editMessage } : i))
      )
      setEditingId(null)
      router.refresh()
    })
  }

  return (
    <div className="grid gap-6">
      <Card>
        <CardHeader className="border-b">
          <CardTitle className="text-base font-semibold flex items-center gap-2">
            <PlusIcon aria-hidden className="size-4 text-muted-foreground" />
            Add new announcement banner
          </CardTitle>
        </CardHeader>
        <CardContent className="pt-5">
          <form
            className="grid gap-4"
            onSubmit={(event) => {
              event.preventDefault()
              add()
            }}
          >
            <div className="grid gap-2">
              <Label htmlFor="announcement-message">Banner Message</Label>
              <Input
                id="announcement-message"
                value={message}
                onChange={(event) => setMessage(event.target.value)}
                maxLength={240}
                placeholder="E.g. Free nationwide shipping on orders over ৳2,000!"
                required
              />
            </div>

            <div className="grid gap-4 sm:grid-cols-2">
              <div className="grid gap-2">
                <Label htmlFor="announcement-label">Action Link Label (Optional)</Label>
                <Input
                  id="announcement-label"
                  value={label}
                  onChange={(event) => setLabel(event.target.value)}
                  placeholder="E.g. Shop Collection"
                />
              </div>
              <div className="grid gap-2">
                <Label htmlFor="announcement-url">Action Link URL (Optional)</Label>
                <Input
                  id="announcement-url"
                  value={url}
                  onChange={(event) => setURL(event.target.value)}
                  placeholder="E.g. /shop"
                />
              </div>
              <div className="grid gap-2">
                <Label htmlFor="announcement-starts">Schedule Start (Optional)</Label>
                <Input
                  id="announcement-starts"
                  type="datetime-local"
                  value={startsAt}
                  onChange={(event) => setStartsAt(event.target.value)}
                />
              </div>
              <div className="grid gap-2">
                <Label htmlFor="announcement-ends">Schedule End (Optional)</Label>
                <Input
                  id="announcement-ends"
                  type="datetime-local"
                  value={endsAt}
                  onChange={(event) => setEndsAt(event.target.value)}
                />
              </div>
            </div>

            <div className="flex justify-end pt-2">
              <Button
                type="submit"
                disabled={
                  pending ||
                  !message.trim() ||
                  (Boolean(label) !== Boolean(url))
                }
              >
                {pending ? <Loader2Icon className="animate-spin" aria-hidden /> : <PlusIcon aria-hidden />}
                Add announcement
              </Button>
            </div>
          </form>
        </CardContent>
      </Card>

      <div className="grid gap-3">
        <h2 className="text-xs font-bold uppercase tracking-wider text-muted-foreground">
          Active & Scheduled Banners ({items.length})
        </h2>

        {items.map((item, index) => (
          <Card key={item.id} className="overflow-hidden">
            <CardContent className="flex flex-col gap-4 p-4 sm:flex-row sm:items-center sm:justify-between">
              <div className="min-w-0 flex-1">
                {editingId === item.id ? (
                  <form
                    className="flex items-center gap-2"
                    onSubmit={(e) => {
                      e.preventDefault()
                      saveEdit(item)
                    }}
                  >
                    <Input
                      value={editMessage}
                      onChange={(e) => setEditMessage(e.target.value)}
                      className="h-9 text-sm"
                      autoFocus
                    />
                    <Button
                      type="submit"
                      size="sm"
                      disabled={pending || !editMessage.trim()}
                    >
                      Save
                    </Button>
                    <Button
                      type="button"
                      size="sm"
                      variant="outline"
                      onClick={() => setEditingId(null)}
                    >
                      Cancel
                    </Button>
                  </form>
                ) : (
                  <>
                    <div className="flex items-center gap-2">
                      <p className="text-sm font-semibold text-foreground">
                        {item.message}
                      </p>
                      {item.action_label && (
                        <span className="rounded bg-muted px-2 py-0.5 font-mono text-[10px] text-muted-foreground">
                          {item.action_label} → {item.action_url}
                        </span>
                      )}
                    </div>
                    <div className="mt-1 flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
                      <StatusBadge
                        label={item.enabled ? "Active" : "Disabled"}
                        tone={item.enabled ? "green" : "gray"}
                      />
                      {item.starts_at && (
                        <span>Starts {formatDateTime(item.starts_at)}</span>
                      )}
                      {item.ends_at && (
                        <span>Ends {formatDateTime(item.ends_at)}</span>
                      )}
                    </div>
                  </>
                )}
              </div>

              <div className="flex items-center gap-1.5 shrink-0">
                <Button
                  type="button"
                  variant="outline"
                  size="icon-sm"
                  aria-label="Move up"
                  onClick={() => move(index, -1)}
                  disabled={pending || index === 0}
                >
                  <ArrowUpIcon aria-hidden />
                </Button>
                <Button
                  type="button"
                  variant="outline"
                  size="icon-sm"
                  aria-label="Move down"
                  onClick={() => move(index, 1)}
                  disabled={pending || index === items.length - 1}
                >
                  <ArrowDownIcon aria-hidden />
                </Button>
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  onClick={() => {
                    setEditingId(item.id)
                    setEditMessage(item.message)
                  }}
                >
                  <PencilIcon aria-hidden />
                  Edit
                </Button>
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  disabled={pending}
                  onClick={() => toggleEnabled(item)}
                >
                  {item.enabled ? "Disable" : "Enable"}
                </Button>
                <Button
                  type="button"
                  variant="destructive"
                  size="icon-sm"
                  aria-label="Delete announcement"
                  disabled={pending}
                  onClick={() =>
                    startTransition(async () => {
                      await deleteAnnouncementAction(item.id)
                      setItems((prev) => prev.filter((entry) => entry.id !== item.id))
                      router.refresh()
                    })
                  }
                >
                  <Trash2Icon aria-hidden />
                </Button>
              </div>
            </CardContent>
          </Card>
        ))}

        {items.length === 0 && (
          <div className="flex flex-col items-center justify-center rounded-xl border border-dashed py-12 text-center">
            <MegaphoneIcon aria-hidden className="size-8 text-muted-foreground/60" />
            <h3 className="mt-3 text-sm font-semibold text-foreground">
              No announcements configured
            </h3>
            <p className="mt-1 text-xs text-muted-foreground">
              Add a banner message above to display top site announcements.
            </p>
          </div>
        )}
      </div>
    </div>
  )
}
