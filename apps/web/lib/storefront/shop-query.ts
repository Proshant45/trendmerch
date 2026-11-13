import type { PublicProductSort } from "@/lib/api/public-catalog"

export const SHOP_SORTS: Array<{ value: PublicProductSort; label: string }> = [
  { value: "relevance", label: "Most relevant" },
  { value: "newest", label: "Newest" },
  { value: "price_asc", label: "Price: low to high" },
  { value: "price_desc", label: "Price: high to low" },
  { value: "name_asc", label: "Name: A–Z" },
]

export function shopHref(values: {
  search?: string
  category?: string
  sort?: string
  page?: number
}) {
  const params = new URLSearchParams()
  if (values.search) params.set("q", values.search)
  if (values.sort && values.sort !== "newest" && values.sort !== "relevance") params.set("sort", values.sort)
  if (values.page && values.page > 1) params.set("page", String(values.page))
  const query = params.toString()
  const pathname = values.category
    ? `/shop/category/${encodeURIComponent(values.category)}`
    : "/shop"
  return query ? `${pathname}?${query}` : pathname
}
