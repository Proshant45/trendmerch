import { notFound } from "next/navigation"
import type { Metadata } from "next"
import { cache } from "react"

import { CartProvider } from "@/components/storefront/cart-context"
import CartDrawer from "@/components/storefront/cart-drawer"
import Footer from "@/components/storefront/footer"
import Navbar from "@/components/storefront/navbar"
import ProductCard from "@/components/storefront/product-card"
import { JsonLd } from "@/components/storefront/json-ld"
import { ApiError } from "@/lib/api/client"
import { getPublicStorefrontCollection } from "@/lib/api/homepage"
import { toStorefrontProduct } from "@/lib/api/public-catalog"
import { absoluteUrl } from "@/lib/seo/site"

const loadCollection = cache(async (slug: string) => {
  try {
    return await getPublicStorefrontCollection(slug)
  } catch (error) {
    if (error instanceof ApiError && error.status === 404) notFound()
    throw error
  }
})

export async function generateMetadata({ params }: { params: Promise<{ slug: string }> }): Promise<Metadata> {
  const { slug } = await params
  const collection = await loadCollection(slug)
  const description = collection.description || `Shop the ${collection.name} collection from TrendMerch.`
  const image = collection.products.flatMap((product) => product.images ?? []).sort((a, b) => Number(b.is_primary) - Number(a.is_primary) || a.sort_order - b.sort_order)[0]?.url
  return {
    title: collection.name,
    description,
    alternates: { canonical: `/collections/${encodeURIComponent(collection.slug)}` },
    openGraph: { title: collection.name, description, url: `/collections/${encodeURIComponent(collection.slug)}`, images: image ? [image] : undefined },
    twitter: { card: "summary_large_image", title: collection.name, description, images: image ? [image] : undefined },
  }
}

export default async function CollectionPage({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = await params
  const collection = await loadCollection(slug)
  const products = collection.products.map(toStorefrontProduct)
  const canonical = absoluteUrl(`/collections/${encodeURIComponent(collection.slug)}`)
  const structuredData = [
    { "@context": "https://schema.org", "@type": "BreadcrumbList", itemListElement: [
      { "@type": "ListItem", position: 1, name: "Home", item: absoluteUrl("/") },
      { "@type": "ListItem", position: 2, name: collection.name, item: canonical },
    ] },
    { "@context": "https://schema.org", "@type": "ItemList", name: collection.name, itemListElement: products.map((product, index) => ({ "@type": "ListItem", position: index + 1, name: product.name, url: absoluteUrl(`/products/${encodeURIComponent(product.id)}`) })) },
  ]

  return <CartProvider><JsonLd data={structuredData} /><div className="min-h-screen bg-background text-foreground"><Navbar /><main><header className="border-b px-4 py-12 text-center sm:px-6 sm:py-16"><h1 className="text-balance text-4xl font-bold tracking-[-0.035em] sm:text-5xl">{collection.name}</h1>{collection.description ? <p className="mx-auto mt-4 max-w-2xl text-pretty leading-7 text-muted-foreground">{collection.description}</p> : null}</header><section className="mx-auto max-w-[1600px] px-4 py-12 sm:px-6 sm:py-16 lg:px-8"><div className="grid grid-cols-2 gap-x-3 gap-y-8 sm:gap-x-5 lg:grid-cols-4 xl:gap-x-6 2xl:grid-cols-5">{products.map((product) => <ProductCard key={product.id} {...product} />)}</div></section></main><Footer /><CartDrawer /></div></CartProvider>
}
