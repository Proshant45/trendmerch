import { DropExperience } from "@/components/storefront/drop-experience"
import { getStorefrontDropBySlug } from "@/lib/api/public-drops"
import { JsonLd } from "@/components/storefront/json-ld"
import { ApiError } from "@/lib/api/client"
import { absoluteUrl } from "@/lib/seo/site"
import type { Metadata } from "next"
import { notFound } from "next/navigation"
import { cache } from "react"

const loadDrop = cache(async (slug: string) => {
  try {
    return await getStorefrontDropBySlug(slug)
  } catch (error) {
    if (error instanceof ApiError && error.status === 404) notFound()
    throw error
  }
})

export async function generateMetadata({ params }: { params: Promise<{ slug: string }> }): Promise<Metadata> {
  const { slug } = await params
  const drop = await loadDrop(slug)
  const description = drop.description || `Explore ${drop.name}, a limited preorder drop from TrendMerch.`
  return {
    title: drop.name,
    description,
    alternates: { canonical: `/drops/${encodeURIComponent(drop.slug)}` },
    openGraph: { title: drop.name, description, url: `/drops/${encodeURIComponent(drop.slug)}`, images: drop.products[0]?.image ? [drop.products[0].image] : undefined },
    twitter: { card: "summary_large_image", title: drop.name, description, images: drop.products[0]?.image ? [drop.products[0].image] : undefined },
  }
}

export default async function DropHistoryPage({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = await params
  const drop = await loadDrop(slug)
  return <><JsonLd data={{ "@context": "https://schema.org", "@type": "BreadcrumbList", itemListElement: [
    { "@type": "ListItem", position: 1, name: "Home", item: absoluteUrl("/") },
    { "@type": "ListItem", position: 2, name: drop.name, item: absoluteUrl(`/drops/${encodeURIComponent(drop.slug)}`) },
  ] }} /><DropExperience drop={drop} /></>
}
