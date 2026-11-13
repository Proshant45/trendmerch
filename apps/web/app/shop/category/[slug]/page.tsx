import type { Metadata } from "next"
import { notFound } from "next/navigation"

import { ShopResults, type ShopQuery } from "@/app/shop/page"
import { listPublicCategories } from "@/lib/api/public-catalog"

export async function generateMetadata({ params, searchParams }: { params: Promise<{ slug: string }>; searchParams: Promise<ShopQuery> }): Promise<Metadata> {
  const [{ slug }, query] = await Promise.all([params, searchParams])
  const categories = await listPublicCategories()
  const category = categories.find((item) => item.slug === slug)
  if (!category) notFound()
  const search = Array.isArray(query.q) ? query.q[0] : query.q
  const sort = Array.isArray(query.sort) ? query.sort[0] : query.sort
  const parsedPage = Number.parseInt(Array.isArray(query.page) ? query.page[0] ?? "1" : query.page ?? "1", 10)
  const page = Number.isFinite(parsedPage) && parsedPage > 1 ? parsedPage : 1
  const canonical = `/shop/category/${encodeURIComponent(category.slug)}${page > 1 ? `?page=${page}` : ""}`
  const description = category.description || `Browse ${category.name.toLowerCase()} from TrendMerch, with clear pricing, options, and fulfilment details.`
  return {
    title: page > 1 ? `${category.name} — Page ${page}` : category.name,
    description,
    alternates: { canonical },
    robots: search?.trim() || (sort && sort !== "newest") ? { index: false, follow: true } : undefined,
    openGraph: { title: category.name, description, url: canonical, images: category.image_url ? [category.image_url] : undefined },
    twitter: { card: "summary_large_image", title: category.name, description, images: category.image_url ? [category.image_url] : undefined },
  }
}

export default async function CategoryPage({ params, searchParams }: { params: Promise<{ slug: string }>; searchParams: Promise<ShopQuery> }) {
  const [{ slug }, query] = await Promise.all([params, searchParams])
  return <ShopResults query={query} categoryOverride={slug} />
}
