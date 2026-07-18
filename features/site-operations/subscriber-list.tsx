"use client"

import { useTransition } from "react"
import { Button } from "@/components/ui/button"
import type { EmailSubscription } from "@/lib/api/site-operations"
import { setSubscriptionStatusAction } from "./actions"

export function SubscriberList({ rows, exportQuery = "" }: { rows: EmailSubscription[]; exportQuery?: string }) {
  const [pending, start] = useTransition()
  return <div className="grid gap-3"><a className="w-fit rounded-md border px-3 py-2 text-sm font-medium" href={`/api/subscribers/export${exportQuery}`}>Export CSV</a>{rows.map((row) => <div key={row.id} className="flex items-center justify-between gap-4 rounded-xl border p-4"><div className="min-w-0"><p className="truncate font-medium">{row.email}</p><p className="text-xs text-muted-foreground">{row.source} · consented {new Date(row.consented_at).toLocaleString()}</p></div><Button variant="outline" size="sm" disabled={pending} onClick={() => { const next = row.status === "active" ? "unsubscribed" : "active"; const source = next === "active" ? window.prompt("Describe where and how renewed consent was received:") ?? undefined : undefined; if (next === "active" && !source) return; start(async () => setSubscriptionStatusAction(row.id, next, source)) }}>{row.status === "active" ? "Unsubscribe" : "Reactivate with consent evidence"}</Button></div>)}</div>
}
