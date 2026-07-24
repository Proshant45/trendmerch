"use client"

import { useState, useTransition } from "react"
import { useRouter } from "next/navigation"
import { MailIcon, MessageSquareIcon, PhoneIcon } from "lucide-react"

import { StatusBadge } from "@/components/admin/status-badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Textarea } from "@/components/ui/textarea"
import type { SupportRequest } from "@/lib/api/site-operations"
import type { AdminUser } from "@/lib/domain/users"
import { formatDateTime } from "@/lib/format/date"
import { addSupportEntryAction, updateSupportAction } from "./actions"

type StatusToneMap = Record<string, "amber" | "blue" | "green" | "gray" | "red">

const statusTones: StatusToneMap = {
  open: "amber",
  in_progress: "blue",
  waiting_for_customer: "blue",
  resolved: "green",
  closed: "gray",
  rejected: "red",
}

const priorityTones: StatusToneMap = {
  urgent: "red",
  high: "amber",
  normal: "gray",
  low: "gray",
}

const nextStatuses: Record<SupportRequest["status"], SupportRequest["status"][]> = {
  open: ["in_progress", "rejected"],
  in_progress: ["waiting_for_customer", "resolved", "rejected"],
  waiting_for_customer: ["in_progress", "resolved", "rejected"],
  resolved: ["closed", "open"],
  closed: ["open"],
  rejected: [],
}

type SupportUpdatePayload = {
  status?: string
  priority?: string
  assigned_user_id?: string
  next_follow_up_at?: string
  rejection_disposition?: string
}

export function SupportRequestManager({
  request,
  users,
}: {
  request: SupportRequest
  users: AdminUser[]
}) {
  const router = useRouter()
  const [pending, startTransition] = useTransition()
  const [note, setNote] = useState("")
  const [contact, setContact] = useState("")

  const mutate = (input: SupportUpdatePayload) => {
    startTransition(async () => {
      await updateSupportAction(request.id, input)
      router.refresh()
    })
  }

  return (
    <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_22rem]">
      <div className="grid gap-6">
        <Card>
          <CardHeader className="border-b">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <div>
                <CardTitle className="text-base font-semibold">
                  Customer message
                </CardTitle>
                <p className="mt-0.5 text-xs text-muted-foreground">
                  Submitted {formatDateTime(request.created_at)}
                </p>
              </div>
              <div className="flex items-center gap-2">
                <StatusBadge
                  label={request.priority}
                  tone={priorityTones[request.priority] ?? "gray"}
                />
                <StatusBadge
                  label={request.status.replaceAll("_", " ")}
                  tone={statusTones[request.status] ?? "gray"}
                />
              </div>
            </div>
          </CardHeader>
          <CardContent className="grid gap-5 pt-5">
            <div className="rounded-lg border border-border/60 bg-muted/30 p-4 text-sm leading-relaxed text-foreground">
              {request.message}
            </div>

            <dl className="grid gap-3 rounded-lg border p-4 text-xs sm:grid-cols-2">
              <div>
                <dt className="text-muted-foreground flex items-center gap-1.5 font-medium">
                  <MailIcon aria-hidden className="size-3.5" /> Email
                </dt>
                <dd className="mt-1 font-mono font-medium text-foreground">
                  {request.email || "Not provided"}
                </dd>
              </div>
              <div>
                <dt className="text-muted-foreground flex items-center gap-1.5 font-medium">
                  <PhoneIcon aria-hidden className="size-3.5" /> Phone
                </dt>
                <dd className="mt-1 font-mono font-medium text-foreground">
                  {request.phone_raw || "Not provided"}
                </dd>
              </div>
              <div>
                <dt className="text-muted-foreground font-medium">Claimed order #</dt>
                <dd className="mt-1 font-mono font-medium text-foreground">
                  {request.claimed_order_number || "None"}
                </dd>
              </div>
              <div>
                <dt className="text-muted-foreground font-medium">Verified order ID</dt>
                <dd className="mt-1 font-mono font-medium text-foreground">
                  {request.order_id || "Not linked"}
                </dd>
              </div>
            </dl>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="border-b">
            <CardTitle className="text-base font-semibold flex items-center gap-2">
              <MessageSquareIcon aria-hidden className="size-4 text-muted-foreground" />
              Activity & internal notes
            </CardTitle>
          </CardHeader>
          <CardContent className="grid gap-6 pt-5">
            <div className="grid gap-3">
              <Label htmlFor="internal-note" className="text-xs font-semibold">
                Add internal note
              </Label>
              <Textarea
                id="internal-note"
                value={note}
                onChange={(event) => setNote(event.target.value)}
                maxLength={2000}
                placeholder="Write an internal note for staff..."
                rows={3}
              />
              <div className="flex justify-end">
                <Button
                  size="sm"
                  disabled={pending || !note.trim()}
                  onClick={() =>
                    startTransition(async () => {
                      await addSupportEntryAction(request.id, {
                        entry_type: "internal_note",
                        body: note,
                      })
                      setNote("")
                      router.refresh()
                    })
                  }
                >
                  Save internal note
                </Button>
              </div>
            </div>

            <div className="grid gap-3 border-t pt-5">
              <Label htmlFor="contact-event" className="text-xs font-semibold">
                Record customer contact
              </Label>
              <Textarea
                id="contact-event"
                value={contact}
                onChange={(event) => setContact(event.target.value)}
                placeholder="Record phone or messaging conversation summary..."
                maxLength={2000}
                rows={2}
              />
              <div className="flex justify-end">
                <Button
                  variant="outline"
                  size="sm"
                  disabled={pending || !contact.trim()}
                  onClick={() =>
                    startTransition(async () => {
                      await addSupportEntryAction(request.id, {
                        entry_type: "contact_event",
                        body: contact,
                        channel: "phone",
                        outcome: "recorded",
                      })
                      setContact("")
                      router.refresh()
                    })
                  }
                >
                  Record phone contact
                </Button>
              </div>
            </div>

            {request.entries && request.entries.length > 0 && (
              <div className="grid gap-3 border-t pt-5">
                <h3 className="text-xs font-bold uppercase tracking-wider text-muted-foreground">
                  History ({request.entries.length})
                </h3>
                <div className="grid gap-3">
                  {request.entries.map((entry) => (
                    <div
                      key={entry.id}
                      className="rounded-lg border border-border/70 bg-muted/20 p-3 text-xs"
                    >
                      <p className="whitespace-pre-wrap text-foreground leading-relaxed">
                        {entry.body}
                      </p>
                      <p className="mt-2 text-[10px] text-muted-foreground">
                        <span className="font-semibold uppercase">
                          {entry.entry_type.replaceAll("_", " ")}
                        </span>
                        {entry.channel ? ` · ${entry.channel}` : ""} ·{" "}
                        {formatDateTime(entry.created_at)}
                      </p>
                    </div>
                  ))}
                </div>
              </div>
            )}
          </CardContent>
        </Card>
      </div>

      <aside className="grid gap-5">
        <Card>
          <CardHeader className="border-b">
            <CardTitle className="text-sm font-semibold">Triage & Assignment</CardTitle>
          </CardHeader>
          <CardContent className="grid gap-4 pt-4">
            <div className="grid gap-1.5">
              <Label htmlFor="support-status" className="text-xs font-semibold">
                Status
              </Label>
              <select
                id="support-status"
                className="h-9 w-full rounded-md border border-input bg-background px-3 text-xs outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink"
                value={request.status}
                disabled={pending}
                onChange={(event) =>
                  mutate(
                    event.target.value === "rejected"
                      ? { status: "rejected", rejection_disposition: "spam" }
                      : { status: event.target.value }
                  )
                }
              >
                {[request.status, ...nextStatuses[request.status]].map((val) => (
                  <option key={val} value={val}>
                    {val.replaceAll("_", " ")}
                  </option>
                ))}
              </select>
            </div>

            <div className="grid gap-1.5">
              <Label htmlFor="support-priority" className="text-xs font-semibold">
                Priority
              </Label>
              <select
                id="support-priority"
                className="h-9 w-full rounded-md border border-input bg-background px-3 text-xs outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink"
                value={request.priority}
                disabled={pending}
                onChange={(event) => mutate({ priority: event.target.value })}
              >
                {["low", "normal", "high", "urgent"].map((val) => (
                  <option key={val} value={val}>
                    {val}
                  </option>
                ))}
              </select>
            </div>

            <div className="grid gap-1.5">
              <Label htmlFor="support-assignee" className="text-xs font-semibold">
                Assigned staff
              </Label>
              <select
                id="support-assignee"
                className="h-9 w-full rounded-md border border-input bg-background px-3 text-xs outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink"
                value={request.assigned_user_id || ""}
                disabled={pending}
                onChange={(event) => mutate({ assigned_user_id: event.target.value })}
              >
                <option value="">Unassigned</option>
                {users.map((user) => (
                  <option key={user.id} value={user.id}>
                    {user.name}
                  </option>
                ))}
              </select>
            </div>

            <div className="grid gap-1.5">
              <Label htmlFor="support-followup" className="text-xs font-semibold">
                Next follow-up
              </Label>
              <Input
                id="support-followup"
                type="datetime-local"
                className="h-9 text-xs"
                defaultValue={request.next_follow_up_at?.slice(0, 16)}
                onBlur={(event) =>
                  event.target.value &&
                  mutate({ next_follow_up_at: new Date(event.target.value).toISOString() })
                }
              />
            </div>

            {request.status === "rejected" && (
              <div className="grid gap-1.5">
                <Label htmlFor="support-disposition" className="text-xs font-semibold">
                  Rejection disposition
                </Label>
                <select
                  id="support-disposition"
                  className="h-9 w-full rounded-md border border-input bg-background px-3 text-xs outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink"
                  defaultValue={request.rejection_disposition || "spam"}
                  onChange={(event) =>
                    mutate({ status: "rejected", rejection_disposition: event.target.value })
                  }
                >
                  {["spam", "duplicate", "out_of_scope", "abusive"].map((val) => (
                    <option key={val} value={val}>
                      {val.replaceAll("_", " ")}
                    </option>
                  ))}
                </select>
              </div>
            )}
          </CardContent>
        </Card>
      </aside>
    </div>
  )
}
