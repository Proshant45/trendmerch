import Link from "next/link"

import type { PreorderQuoteResponse } from "@/lib/api/customer"

export function PreorderPromisePanel({
  quote,
  error,
  recoveryDropSlug,
  onRemoveStaleItems,
}: {
  quote: PreorderQuoteResponse | null
  error: string
  recoveryDropSlug?: string
  onRemoveStaleItems: () => void
}) {
  if (!quote) {
    return (
      <div role={error ? "alert" : "status"} className="rounded-xl border border-amber-500/30 bg-amber-500/5 p-4 text-xs text-amber-700">
        <p>{error || "Checking live campaign terms and price…"}</p>
        {error ? (
          <div className="mt-3 flex flex-wrap gap-4">
            <Link href={recoveryDropSlug ? `/drops/${encodeURIComponent(recoveryDropSlug)}` : "/drop"} className="font-semibold text-brand-accent-ink">Return to this drop</Link>
            <button type="button" onClick={onRemoveStaleItems} className="font-semibold text-destructive">Remove stale preorder items</button>
          </div>
        ) : null}
      </div>
    )
  }

  return (
    <div className="rounded-xl border border-border bg-muted/55 p-5 text-sm">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <p className="font-semibold text-foreground">{quote.drop_name} · {quote.drop_code}</p>
        <Link href={`/drops/${encodeURIComponent(quote.drop_slug)}`} className="font-semibold text-brand-accent-ink">View drop</Link>
      </div>
      <dl className="mt-4 grid gap-3 sm:grid-cols-2">
        <PromiseTerm label="Preorders close" value={formatCampaignDate(quote.closes_at)} />
        <PromiseTerm label="Payment rule" value={formatPaymentRule(quote.payment_rule)} />
        <PromiseTerm label="Estimated production" value={formatCampaignDate(quote.estimated_production_start)} />
        <PromiseTerm label="Estimated delivery" value={formatCampaignRange(quote.estimated_delivery_start, quote.estimated_delivery_end)} />
      </dl>
      <p className="mt-4 text-xs text-muted-foreground">Quote refreshes at {formatCampaignDate(quote.expires_at)} and does not reserve capacity.</p>
    </div>
  )
}

function PromiseTerm({ label, value }: { label: string; value: string }) {
  return <div><dt className="text-xs font-semibold uppercase tracking-wide text-muted-foreground">{label}</dt><dd className="mt-1 font-medium text-foreground">{value}</dd></div>
}

function formatCampaignDate(value?: string) {
  if (!value) return "To be confirmed"
  return new Intl.DateTimeFormat("en-BD", { timeZone: "Asia/Dhaka", dateStyle: "medium", timeStyle: "short" }).format(new Date(value))
}

function formatCampaignRange(start?: string, end?: string) {
  if (!start && !end) return "To be confirmed"
  if (!start) return `By ${formatCampaignDate(end)}`
  if (!end) return `From ${formatCampaignDate(start)}`
  return `${formatCampaignDate(start)} – ${formatCampaignDate(end)}`
}

function formatPaymentRule(rule: PreorderQuoteResponse["payment_rule"]) {
  return { full_payment: "Full payment before production", advance_required: "Advance, then manual balance", cod_remaining_allowed: "Advance, remaining cash on delivery" }[rule]
}
