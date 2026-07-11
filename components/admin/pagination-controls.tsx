import Link from "next/link"

import { Button } from "@/components/ui/button"

export function PaginationControls({
  page,
  limit,
  total,
  pathname,
  query,
}: {
  page: number
  limit: number
  total: number
  pathname: string
  query: Record<string, string | undefined>
}) {
  const totalPages = Math.max(1, Math.ceil(total / limit))
  if (totalPages <= 1) return null
  const href = (target: number) => ({
    pathname,
    query: { ...query, page: String(target) },
  })

  return (
    <nav className="flex items-center justify-between gap-3" aria-label="Pagination">
      <p className="text-sm text-muted-foreground">
        Page {page} of {totalPages}
      </p>
      <div className="flex gap-2">
        <Button
          variant="outline"
          size="sm"
          disabled={page <= 1}
          render={page > 1 ? <Link href={href(page - 1)} /> : undefined}
        >
          Previous
        </Button>
        <Button
          variant="outline"
          size="sm"
          disabled={page >= totalPages}
          render={page < totalPages ? <Link href={href(page + 1)} /> : undefined}
        >
          Next
        </Button>
      </div>
    </nav>
  )
}
