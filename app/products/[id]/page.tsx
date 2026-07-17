import type { Metadata } from "next"
import Link from "next/link"
import { ArrowLeft } from "lucide-react"

import CartDrawer from "@/components/storefront/cart-drawer"
import { CartProvider } from "@/components/storefront/cart-context"
import Footer from "@/components/storefront/footer"
import Navbar from "@/components/storefront/navbar"
import ProductCard from "@/components/storefront/product-card"
import { ProductGallery } from "@/components/storefront/product-gallery"
import { ProductPurchasePanel, type DropContext } from "@/components/storefront/product-purchase-panel"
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

async function loadProduct(slug: string): Promise<PublicProduct | null> {
  try {
    return await getPublicProductBySlug(slug)
  } catch {
    return null
  }
}

export async function generateMetadata({ params }: DetailsProps): Promise<Metadata> {
  const { id } = await params
  const product = await loadProduct(id)
  if (!product) {
    return { title: "Product not found - TrendMerch" }
  }
  const description =
    product.short_description ??
    product.description ??
    `${product.name} — trend-driven merchandise from TrendMerch.`
  const image = orderedImageUrls(product)[0]
  return {
    title: `${product.name} - TrendMerch`,
    description,
    openGraph: {
      title: product.name,
      description,
      images: image ? [image] : undefined,
    },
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

  const product = dropProduct ?? (publicProduct ? toStorefrontProduct(publicProduct) : null)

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

  return (
    <CartProvider>
      <div className="flex min-h-screen flex-col bg-background text-foreground">
        <Navbar />
        <main className="flex-1">
          {!product || !publicProduct || invalidDropContext ? (
            <div className="grid min-h-[55svh] place-items-center px-4 text-center">
              <div>
                <h1 className="text-balance text-3xl font-bold tracking-[-0.03em]">Product not found</h1>
                <p className="mt-3 text-sm text-muted-foreground">
                  This product may be paused, archived, or temporarily unavailable.
                </p>
                <Link href="/shop" className="mt-6 inline-flex min-h-11 items-center font-semibold text-brand-accent-ink">
                  <ArrowLeft className="mr-2 size-4" aria-hidden /> Back to the shop
                </Link>
              </div>
            </div>
          ) : (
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
          )}
        </main>
        <Footer />
        <CartDrawer />
      </div>
    </CartProvider>
  )
}
