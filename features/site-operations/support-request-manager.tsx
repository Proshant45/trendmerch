"use client"

import { useState, useTransition } from "react"
import { Button } from "@/components/ui/button"
import { Textarea } from "@/components/ui/textarea"
import type { AdminUser } from "@/lib/domain/users"
import type { SupportRequest } from "@/lib/api/site-operations"
import { addSupportEntryAction, updateSupportAction } from "./actions"

export function SupportRequestManager({ request, users }: { request: SupportRequest; users: AdminUser[] }) {
  const [pending, start] = useTransition()
  const [note, setNote] = useState("")
  const [contact, setContact] = useState("")
  const mutate = (input: Record<string, unknown>) => start(async () => { await updateSupportAction(request.id, input); location.reload() })
  const nextStatuses: Record<SupportRequest["status"], SupportRequest["status"][]> = { open: ["in_progress", "rejected"], in_progress: ["waiting_for_customer", "resolved", "rejected"], waiting_for_customer: ["in_progress", "resolved", "rejected"], resolved: ["closed", "open"], closed: ["open"], rejected: [] }
  return <div className="grid gap-6">
    <section className="grid gap-4 rounded-xl border p-5">
      <div className="grid gap-2 sm:grid-cols-2"><p><b>Email:</b> {request.email}</p><p><b>Phone:</b> {request.phone_raw}</p><p><b>Claimed order:</b> {request.claimed_order_number || "None"}</p><p><b>Verified order:</b> {request.order_id || "Not linked"}</p></div>
      <p className="rounded-lg bg-muted p-4 text-sm leading-6">{request.message}</p>
      <div className="grid gap-3 sm:grid-cols-3">
        <label className="grid gap-1 text-xs font-medium">Status<select className="min-h-10 rounded-md border bg-background px-3 text-sm" value={request.status} onChange={(event) => mutate(event.target.value === "rejected" ? { status: "rejected", rejection_disposition: "spam" } : { status: event.target.value })}>{[request.status, ...nextStatuses[request.status]].map((value) => <option key={value}>{value}</option>)}</select></label>
        <label className="grid gap-1 text-xs font-medium">Priority<select className="min-h-10 rounded-md border bg-background px-3 text-sm" value={request.priority} onChange={(event) => mutate({ priority: event.target.value })}>{["low", "normal", "high", "urgent"].map((value) => <option key={value}>{value}</option>)}</select></label>
        <label className="grid gap-1 text-xs font-medium">Assignee<select className="min-h-10 rounded-md border bg-background px-3 text-sm" value={request.assigned_user_id || ""} onChange={(event) => mutate({ assigned_user_id: event.target.value })}><option value="">Unassigned</option>{users.map((user) => <option key={user.id} value={user.id}>{user.name}</option>)}</select></label>
        <label className="grid gap-1 text-xs font-medium">Next follow-up<input className="min-h-10 rounded-md border bg-background px-3 text-sm" type="datetime-local" defaultValue={request.next_follow_up_at?.slice(0, 16)} onBlur={(event) => event.target.value && mutate({ next_follow_up_at: new Date(event.target.value).toISOString() })} /></label>
        {request.status === "rejected" ? <label className="grid gap-1 text-xs font-medium">Rejection disposition<select className="min-h-10 rounded-md border bg-background px-3 text-sm" defaultValue={request.rejection_disposition || "spam"} onChange={(event) => mutate({ status: "rejected", rejection_disposition: event.target.value })}>{["spam", "duplicate", "out_of_scope", "abusive"].map((value) => <option key={value}>{value}</option>)}</select></label> : null}
      </div>
    </section>
    <section className="grid gap-3 rounded-xl border p-5">
      <h2 className="font-semibold">Internal note</h2><Textarea value={note} onChange={(event) => setNote(event.target.value)} maxLength={2000} /><Button disabled={pending || !note.trim()} onClick={() => start(async () => { await addSupportEntryAction(request.id, { entry_type: "internal_note", body: note }); location.reload() })}>Add note</Button>
      <h2 className="border-t pt-4 font-semibold">Manual contact event</h2><Textarea value={contact} onChange={(event) => setContact(event.target.value)} placeholder="What was attempted or discussed?" maxLength={2000} /><Button variant="outline" disabled={pending || !contact.trim()} onClick={() => start(async () => { await addSupportEntryAction(request.id, { entry_type: "contact_event", body: contact, channel: "phone", outcome: "recorded" }); location.reload() })}>Record phone contact</Button>
      {request.entries?.map((entry) => <div key={entry.id} className="border-t pt-3 text-sm"><p>{entry.body}</p><p className="mt-1 text-xs text-muted-foreground">{entry.entry_type.replaceAll("_", " ")}{entry.channel ? ` · ${entry.channel}` : ""} · {new Date(entry.created_at).toLocaleString()}</p></div>)}
    </section>
  </div>
}
