import Link from "next/link"
import {
  ArrowUpRightIcon,
  DownloadIcon,
  FileCheck2Icon,
  FileMinus2Icon,
  ReceiptTextIcon,
} from "lucide-react"

import { StatusBadge } from "@/components/admin/status-badge"
import type {
  FinancialDocumentSummary,
  FinancialDocumentType,
} from "@/lib/api/documents"
import { formatDateTime } from "@/lib/format/date"
import { formatBDT } from "@/lib/format/money"

const labels: Record<FinancialDocumentType, string> = {
  invoice: "Invoice",
  receipt: "Payment receipt",
  credit_note: "Credit note",
  refund_receipt: "Refund receipt",
}

const icons = {
  invoice: FileCheck2Icon,
  receipt: ReceiptTextIcon,
  credit_note: FileMinus2Icon,
  refund_receipt: ReceiptTextIcon,
}

function documentTone(status: FinancialDocumentSummary["status"]) {
  if (status === "paid" || status === "issued") return "green" as const
  if (status === "void" || status === "reversed") return "red" as const
  if (status === "due" || status === "partially_paid") return "amber" as const
  return "gray" as const
}

export function DocumentList({
  documents,
  scope,
}: {
  documents: FinancialDocumentSummary[]
  scope: "admin" | "customer"
}) {
  if (documents.length === 0) {
    return (
      <div className="rounded-lg bg-muted/45 px-4 py-5">
        <p className="text-sm font-medium text-foreground">
          No financial documents issued yet.
        </p>
        <p className="mt-1 max-w-xl text-sm text-muted-foreground">
          {scope === "customer"
            ? "Ready-stock invoices appear after confirmation. Preorder invoices appear when the preorder is submitted."
            : "Documents are issued automatically from order and payment lifecycle events."}
        </p>
      </div>
    )
  }

  return (
    <ol className="divide-y divide-border" aria-label="Financial documents">
      {documents.map((document) => {
        const Icon = icons[document.document_type]
        const query = scope === "admin" ? "?scope=admin" : ""
        return (
          <li
            key={document.id}
            className="flex flex-col gap-4 py-4 first:pt-0 last:pb-0 sm:flex-row sm:items-center"
          >
            <div className="flex min-w-0 flex-1 items-start gap-3">
              <div className="flex size-9 shrink-0 items-center justify-center rounded-lg bg-muted text-foreground">
                <Icon className="size-4" aria-hidden />
              </div>
              <div className="min-w-0">
                <div className="flex flex-wrap items-center gap-2">
                  <p className="font-semibold text-foreground">
                    {labels[document.document_type]}
                  </p>
                  <StatusBadge
                    label={document.status.replaceAll("_", " ")}
                    tone={documentTone(document.status)}
                  />
                </div>
                <p className="mt-1 truncate font-mono text-xs text-muted-foreground">
                  {document.document_number}
                </p>
                <p className="mt-1 text-xs text-muted-foreground">
                  {formatDateTime(document.issued_at)} · {formatBDT(document.amount)}
                </p>
              </div>
            </div>
            <div className="flex shrink-0 items-center gap-2 pl-12 sm:pl-0">
              <Link
                href={`/api/documents/${document.id}/html${query}`}
                target="_blank"
                className="inline-flex h-8 items-center gap-1.5 rounded-md px-2.5 text-xs font-semibold text-foreground hover:bg-muted focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
              >
                View
                <ArrowUpRightIcon className="size-3.5" aria-hidden />
              </Link>
              <Link
                href={`/api/documents/${document.id}/pdf${query}`}
                className="inline-flex h-8 items-center gap-1.5 rounded-md bg-primary px-2.5 text-xs font-semibold text-primary-foreground hover:bg-primary/90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
              >
                <DownloadIcon className="size-3.5" aria-hidden />
                PDF
              </Link>
            </div>
          </li>
        )
      })}
    </ol>
  )
}
