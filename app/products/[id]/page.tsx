import type { Metadata } from "next"
import Link from "next/link"
import { ArrowLeft } from "lucide-react"
import { cache } from "react"
import { notFound } from "next/navigation"

import CartDrawer from "@/components/storefront/cart-drawer"
import { CartProvider } from "@/components/storefront/cart-context"
import Footer from "@/components/storefront/footer"
import Navbar from "@/components/storefront/navbar"
import ProductCard from "@/components/storefront/product-card"
import { ProductGallery } from "@/components/storefront/product-gallery"
import { ProductPurchasePanel, type DropContext } from "@/components/storefront/product-purchase-panel"
import { JsonLd } from "@/components/storefront/json-ld"
import { ApiError } from "@/lib/api/client"
import { absoluteUrl } from "@/lib/seo/site"
import {
  getPublicProductBySlug,
  listPublicProducts,
  orderedImageUrls,
  toStorefrontProduct,
  type PublicProduct,
} from "@/lib/api/public-catalog"
import {
  getCurrentStorefrontDrop,
  getStorefrontDropBySlug,
  type StorefrontDrop,
} from "@/lib/api/public-drops"

type DetailsProps = {
  params: Promise<{ id: string }>
  searchParams: Promise<{ drop?: string | string[] }>
}

const loadProduct = cache(async (slug: string): Promise<PublicProduct> => {
  try {
    return await getPublicProductBySlug(slug)
  } catch (error) {
    if (error instanceof ApiError && error.status === 404) notFound()
    throw error
  }
})

export async function generateMetadata({ params, searchParams }: DetailsProps): Promise<Metadata> {
  const { id } = await params
  const query = await searchParams
  const product = await loadProduct(id)
  const description =
    product.short_description ??
    product.description ??
    `${product.name} — trend-driven merchandise from TrendMerch.`
  const image = orderedImageUrls(product)[0]
  return {
    title: product.name,
    description,
    alternates: { canonical: `/products/${encodeURIComponent(product.slug)}` },
    robots: query.drop ? { index: false, follow: true } : undefined,
    openGraph: {
      title: product.name,
      description,
      url: `/products/${encodeURIComponent(product.slug)}`,
      type: "website",
      images: image ? [image] : undefined,
    },
    twitter: { card: "summary_large_image", title: product.name, description, images: image ? [image] : undefined },
  }
}

export default async function ProductDetailsPage({ params, searchParams }: DetailsProps) {
  const { id } = await params
  const resolvedSearchParams = await searchParams
  const dropSlug = Array.isArray(resolvedSearchParams.drop)
    ? resolvedSearchParams.drop[0]
    : resolvedSearchParams.drop

  const [publicProduct, relatedResult, dropResult] = await Promise.all([
    loadProduct(id),
    listPublicProducts({ sort: "newest", limit: 8 }).catch(() => null),
    dropSlug ? getStorefrontDropBySlug(dropSlug).catch(() => null) : Promise.resolve(null),
  ])

  const drop: StorefrontDrop | null = dropResult
  const dropProduct = drop?.products.find((candidate) => candidate.id === id) ?? null
  const invalidDropContext = Boolean(dropSlug && (!drop || !dropProduct))

  // For preorder products opened outside a drop URL, detect the live campaign so
  // the page can route shoppers into the proper drop context.
  let campaignSlug: string | null = null
  if (publicProduct && !dropSlug && publicProduct.selling_mode === "preorder") {
    const currentDrop = await getCurrentStorefrontDrop().catch(() => null)
    if (currentDrop?.products.some((candidate) => candidate.id === id)) {
      campaignSlug = currentDrop.slug
    }
  }

  const product = dropProduct ?? toStorefrontProduct(publicProduct)

  const relatedProducts = relatedResult
    ? relatedResult.data
        .filter((candidate) => candidate.slug !== id)
        .slice(0, 3)
        .map(toStorefrontProduct)
    : []

  const dropContext: DropContext | null =
    drop && dropProduct
      ? {
          name: drop.name,
          slug: drop.slug,
          status: drop.status,
          starts_at: drop.starts_at,
          closes_at: drop.closes_at,
          dropId: dropProduct.dropId,
          productId: dropProduct.productId,
          paymentRule: dropProduct.paymentRule,
        }
      : null

  if (invalidDropContext) notFound()

  const canonical = absoluteUrl(`/products/${encodeURIComponent(publicProduct.slug)}`)
  const productJsonLd = !dropSlug && publicProduct.selling_mode === "ready_stock" ? {
    "@context": "https://schema.org",
    "@type": "Product",
    "@id": `${canonical}#product`,
    name: publicProduct.name,
    description: publicProduct.short_description ?? publicProduct.description,
    image: orderedImageUrls(publicProduct),
    brand: { "@type": "Brand", name: "TrendMerch" },
    offers: product.variants.map((variant) => ({
      "@type": "Offer",
      sku: variant.id,
      url: canonical,
      priceCurrency: "BDT",
      price: variant.price.toFixed(2),
      availability: variant.availableStock > 0 ? "https://schema.org/InStock" : "https://schema.org/OutOfStock",
      itemCondition: "https://schema.org/NewCondition",
    })),
  } : null

  const breadcrumbJsonLd = {
    "@context": "https://schema.org",
    "@type": "BreadcrumbList",
    itemListElement: [
      { "@type": "ListItem", position: 1, name: "Home", item: absoluteUrl("/") },
      { "@type": "ListItem", position: 2, name: "Shop", item: absoluteUrl("/shop") },
      { "@type": "ListItem", position: 3, name: publicProduct.name, item: canonical },
    ],
  }

  return (
    <CartProvider>
      {productJsonLd ? <JsonLd data={productJsonLd} /> : null}
      <JsonLd data={breadcrumbJsonLd} />
      <div className="flex min-h-screen flex-col bg-background text-foreground">
        <Navbar />
        <main className="flex-1">
          <div className="mx-auto max-w-7xl px-4 py-8 sm:px-6 sm:py-12 lg:px-8">
              <Link
                href={dropSlug ? `/drops/${encodeURIComponent(dropSlug)}` : "/shop"}
                className="mb-8 inline-flex min-h-11 items-center text-sm font-semibold text-muted-foreground transition-colors hover:text-brand-accent-ink"
              >
                <ArrowLeft className="mr-2 size-4" aria-hidden />
                {dropSlug ? `Back to ${drop?.name ?? "the drop"}` : "Back to all merchandise"}
              </Link>

              <div className="grid items-start gap-10 lg:grid-cols-12 lg:gap-16">
                <div className="lg:col-span-7">
                  <ProductGallery
                    images={orderedImageUrls(publicProduct).length ? orderedImageUrls(publicProduct) : [product.image]}
                    name={product.name}
                    merchandiseType={product.merchandiseType}
                    badgeText={product.badgeText}
                  />
                </div>
                <ProductPurchasePanel
                  product={product}
                  shortDescription={publicProduct.short_description}
                  longDescription={publicProduct.long_description}
                  dropContext={dropContext}
                  campaignSlug={campaignSlug}
                />
              </div>

              {relatedProducts.length ? (
                <section className="mt-20 border-t border-border pt-14">
                  <div className="mb-8 flex items-end justify-between gap-4">
                    <div>
                      <h2 className="text-balance text-3xl font-bold tracking-[-0.025em]">More culture, made tangible</h2>
                      <p className="mt-2 text-sm text-muted-foreground">Explore other concepts and merchandise formats.</p>
                    </div>
                    <Link href="/shop" className="min-h-11 shrink-0 py-3 text-sm font-semibold text-brand-accent-ink">
                      View all
                    </Link>
                  </div>
                  <div className="grid gap-6 sm:grid-cols-2 lg:grid-cols-3">
                    {relatedProducts.map((related) => (
                      <ProductCard key={related.id} {...related} />
                    ))}
                  </div>
                </section>
              ) : null}
          </div>
        </main>
        <Footer />
        <CartDrawer />
      </div>
    </CartProvider>
  )
}
