import { apiFetch } from "@/lib/api/client"

export type PublicSEOIndexItem = {
  slug: string
  last_modified: string
  image_url?: string
}

export type PublicSEOIndex = {
  generated_at: string
  products: PublicSEOIndexItem[]
  categories: PublicSEOIndexItem[]
  collections: PublicSEOIndexItem[]
  drops: PublicSEOIndexItem[]
}

export function getPublicSEOIndex() {
  return apiFetch<PublicSEOIndex>("/seo/index", {
    cache: "force-cache",
    next: { revalidate: 900, tags: ["seo-index"] },
  })
}
