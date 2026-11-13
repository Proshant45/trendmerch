import { CheckIcon, XIcon, StarIcon } from "lucide-react"
import Link from "next/link"

import { PageHeader } from "@/components/admin/page-header"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { requireAdminToken } from "@/lib/auth/session"
import { formatDateTime } from "@/lib/format/date"
import {
  type AdminReview,
  listAdminProductReviews,
  listAdminServiceReviews,
} from "@/lib/api/admin"
import {
  approveProductReviewAction,
  approveServiceReviewAction,
  rejectProductReviewAction,
  rejectServiceReviewAction,
} from "@/features/reviews/actions/reviews-actions"

type ReviewsPageProps = {
  searchParams: Promise<Record<string, string | string[] | undefined>>
}

function firstParam(value: string | string[] | undefined) {
  return Array.isArray(value) ? value[0] : value
}

export default async function AdminReviewsPage({ searchParams }: ReviewsPageProps) {
  const params = await searchParams
  const tab = firstParam(params.tab) === "product" ? "product" : "service"
  const statusParam = firstParam(params.status) || "pending"
  const pageParam = parseInt(firstParam(params.page) || "1") || 1

  const token = await requireAdminToken()

  const limit = 10
  let total = 0
  let reviews: AdminReview[] = []

  const statusFilter = statusParam === "all" ? undefined : statusParam

  try {
    if (tab === "service") {
      const res = await listAdminServiceReviews(token, statusFilter, pageParam, limit)
      reviews = res.data || []
      total = res.total || 0
    } else {
      const res = await listAdminProductReviews(token, statusFilter, pageParam, limit)
      reviews = res.data || []
      total = res.total || 0
    }
  } catch (err) {
    console.error("Failed to load reviews:", err)
  }

  const totalPages = Math.ceil(total / limit) || 1

  const getStatusBadge = (status: string) => {
    switch (status) {
      case "approved":
        return <Badge variant="outline" className="bg-emerald-500/10 text-emerald-600 border border-emerald-500/20 font-semibold px-2 py-0.5">Approved</Badge>
      case "rejected":
        return <Badge variant="outline" className="bg-red-500/10 text-red-600 border border-red-500/20 font-semibold px-2 py-0.5">Rejected</Badge>
      default:
        return <Badge variant="outline" className="bg-amber-500/10 text-amber-600 border border-amber-500/20 font-semibold px-2 py-0.5">Pending</Badge>
    }
  }

  return (
    <>
      <PageHeader
        title="Reviews Moderation"
      />

      <div className="grid gap-4 p-4 sm:p-6">
        {/* Tabs and Filters Toolbar */}
        <div className="flex flex-col gap-4 bg-card p-4 rounded-xl border">
        <div className="flex flex-wrap items-center justify-between gap-4">
          {/* Review Type Tabs (as links) */}
          <div className="flex items-center gap-2">
            <Button
              variant="outline"
              size="sm"
              className={tab === "service" ? "bg-primary text-primary-foreground border-primary hover:bg-primary/90 hover:text-primary-foreground" : ""}
              render={
                <Link
                  href={{
                    pathname: "/admin/reviews",
                    query: {
                      ...Object.fromEntries(
                        Object.entries(params).map(([k, v]) => [k, firstParam(v) || ""])
                      ),
                      tab: "service",
                      page: "1",
                    },
                  }}
                />
              }
            >
              Store Service
            </Button>
            <Button
              variant="outline"
              size="sm"
              className={tab === "product" ? "bg-primary text-primary-foreground border-primary hover:bg-primary/90 hover:text-primary-foreground" : ""}
              render={
                <Link
                  href={{
                    pathname: "/admin/reviews",
                    query: {
                      ...Object.fromEntries(
                        Object.entries(params).map(([k, v]) => [k, firstParam(v) || ""])
                      ),
                      tab: "product",
                      page: "1",
                    },
                  }}
                />
              }
            >
              Product Reviews
            </Button>
          </div>

          {/* Status filter buttons (as links) */}
          <div className="flex flex-wrap items-center gap-2">
            <span className="text-xs font-semibold text-muted-foreground mr-1">Status:</span>
            {["pending", "approved", "rejected", "all"].map((status) => (
              <Button
                key={status}
                variant="outline"
                size="sm"
                className={statusParam === status ? "bg-primary text-primary-foreground border-primary hover:bg-primary/90 hover:text-primary-foreground" : ""}
                render={
                  <Link
                    href={{
                      pathname: "/admin/reviews",
                      query: {
                        ...Object.fromEntries(
                          Object.entries(params).map(([k, v]) => [k, firstParam(v) || ""])
                        ),
                        status: status,
                        page: "1",
                      },
                    }}
                  />
                }
              >
                {status.charAt(0).toUpperCase() + status.slice(1)}
              </Button>
            ))}
          </div>
        </div>
      </div>

      {/* Table view */}
      <div className="rounded-xl border border-border/60 shadow-sm bg-card overflow-hidden">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead className="w-[180px]">Customer</TableHead>
              <TableHead className="w-[100px]">Rating</TableHead>
              <TableHead>Comment</TableHead>
              {tab === "product" && <TableHead className="w-[140px]">Product ID</TableHead>}
              <TableHead className="w-[120px]">Status</TableHead>
              <TableHead className="w-[150px]">Submitted Date</TableHead>
              <TableHead className="w-[120px] text-right pr-4">Actions</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {reviews.length === 0 ? (
              <TableRow>
                <TableCell colSpan={tab === "product" ? 7 : 6} className="h-32 text-center text-muted-foreground italic">
                  No reviews found.
                </TableCell>
              </TableRow>
            ) : (
              reviews.map((review) => (
                <TableRow key={review.id}>
                  {/* Customer details */}
                  <TableCell>
                    <div className="font-medium text-sm">{review.customer_name}</div>
                    {review.location && <div className="text-xs text-muted-foreground">{review.location}</div>}
                  </TableCell>

                  {/* Rating Stars */}
                  <TableCell>
                    <div className="flex items-center space-x-0.5">
                      {[...Array(5)].map((_, i) => (
                        <StarIcon
                          key={i}
                          className={`size-3 ${
                            i < review.rating ? "fill-amber-400 text-amber-400" : "text-muted-foreground/30"
                          }`}
                        />
                      ))}
                    </div>
                  </TableCell>

                  {/* Comment text */}
                  <TableCell className="text-sm text-foreground/80 leading-relaxed italic">
                    &ldquo;{review.comment}&rdquo;
                  </TableCell>

                  {/* Product ID (Product reviews only) */}
                  {tab === "product" && (
                    <TableCell className="font-mono text-xs text-muted-foreground truncate max-w-[120px]">
                      {review.product_id}
                    </TableCell>
                  )}

                  {/* Status Badge */}
                  <TableCell>
                    {getStatusBadge(review.status)}
                  </TableCell>

                  {/* Date format */}
                  <TableCell className="text-xs text-muted-foreground">
                    {formatDateTime(review.created_at)}
                  </TableCell>

                  {/* Actions (Approve/Reject forms) */}
                  <TableCell className="text-right pr-4">
                    <div className="flex items-center justify-end gap-1.5">
                      {review.status !== "approved" && (
                        <form action={tab === "service" ? approveServiceReviewAction.bind(null, review.id) : approveProductReviewAction.bind(null, review.id)}>
                          <Button
                            type="submit"
                            size="sm"
                            variant="outline"
                            className="h-7 w-7 p-0 text-emerald-600 hover:text-emerald-500 hover:bg-emerald-50 cursor-pointer"
                            title="Approve Review"
                          >
                            <CheckIcon className="size-3.5" />
                          </Button>
                        </form>
                      )}
                      {review.status !== "rejected" && (
                        <form action={tab === "service" ? rejectServiceReviewAction.bind(null, review.id) : rejectProductReviewAction.bind(null, review.id)}>
                          <Button
                            type="submit"
                            size="sm"
                            variant="outline"
                            className="h-7 w-7 p-0 text-red-600 hover:text-red-500 hover:bg-red-50 cursor-pointer"
                            title="Reject Review"
                          >
                            <XIcon className="size-3.5" />
                          </Button>
                        </form>
                      )}
                    </div>
                  </TableCell>
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>

        {/* Server Side Pagination */}
        {totalPages > 1 && (
          <div className="flex items-center justify-between border-t px-4 py-3 bg-muted/20">
            <span className="text-xs text-muted-foreground">
              Showing page {pageParam} of {totalPages} ({total} total items)
            </span>
            <div className="flex gap-2">
              <Button
                variant="outline"
                size="sm"
                className="h-8"
                disabled={pageParam <= 1}
                render={
                  <Link
                    href={{
                      pathname: "/admin/reviews",
                      query: {
                        ...Object.fromEntries(
                          Object.entries(params).map(([k, v]) => [k, firstParam(v) || ""])
                        ),
                        page: (pageParam - 1).toString(),
                      },
                    }}
                    className={pageParam <= 1 ? "pointer-events-none opacity-50" : ""}
                  />
                }
              >
                Previous
              </Button>
              <Button
                variant="outline"
                size="sm"
                className="h-8"
                disabled={pageParam >= totalPages}
                render={
                  <Link
                    href={{
                      pathname: "/admin/reviews",
                      query: {
                        ...Object.fromEntries(
                          Object.entries(params).map(([k, v]) => [k, firstParam(v) || ""])
                        ),
                        page: (pageParam + 1).toString(),
                      },
                    }}
                    className={pageParam >= totalPages ? "pointer-events-none opacity-50" : ""}
                  />
                }
              >
                Next
              </Button>
            </div>
          </div>
        )}
      </div>
    </div>
  </>
  )
}
