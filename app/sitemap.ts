import type { MetadataRoute } from "next"

import { getPublicSEOIndex } from "@/lib/api/public-seo"
import { absoluteUrl } from "@/lib/seo/site"

export const dynamic = "force-dynamic"

const fixedRoutes: Array<{ path: string; priority: number; changeFrequency: "daily" | "weekly" | "monthly" | "yearly" }> = [
  { path: "/", priority: 1, changeFrequency: "daily" },
  { path: "/shop", priority: 0.9, changeFrequency: "daily" },
  { path: "/about", priority: 0.6, changeFrequency: "monthly" },
  { path: "/contact", priority: 0.5, changeFrequency: "monthly" },
  { path: "/terms", priority: 0.3, changeFrequency: "yearly" },
]

export default async function sitemap(): Promise<MetadataRoute.Sitemap> {
  const index = await getPublicSEOIndex()
  const fixed = fixedRoutes.map((route) => ({ url: absoluteUrl(route.path), priority: route.priority, changeFrequency: route.changeFrequency }))
  const products = index.products.map((item) => ({
    url: absoluteUrl(`/products/${encodeURIComponent(item.slug)}`),
    lastModified: item.last_modified,
    changeFrequency: "daily" as const,
    priority: 0.8,
    images: item.image_url ? [item.image_url] : undefined,
  }))
  const categories = index.categories.map((item) => ({ url: absoluteUrl(`/shop/category/${encodeURIComponent(item.slug)}`), lastModified: item.last_modified, changeFrequency: "weekly" as const, priority: 0.7 }))
  const collections = index.collections.map((item) => ({ url: absoluteUrl(`/collections/${encodeURIComponent(item.slug)}`), lastModified: item.last_modified, changeFrequency: "weekly" as const, priority: 0.7 }))
  const drops = index.drops.map((item) => ({ url: absoluteUrl(`/drops/${encodeURIComponent(item.slug)}`), lastModified: item.last_modified, changeFrequency: "weekly" as const, priority: 0.7 }))
  return [...fixed, ...categories, ...products, ...collections, ...drops]
}
