"use client"

import Image from "next/image"
import Link from "next/link"
import { ArrowLeft, Minus, Plus, ShoppingCart } from "lucide-react"
import { use, useEffect, useMemo, useState } from "react"

import CartDrawer from "@/components/storefront/cart-drawer"
import { CartProvider, useCart } from "@/components/storefront/cart-context"
import Footer from "@/components/storefront/footer"
import Navbar from "@/components/storefront/navbar"
import ProductCard from "@/components/storefront/product-card"
import {
  getPublicProductBySlug,
  listPublicProducts,
  orderedImageUrls,
  toStorefrontProduct,
  type PublicProduct,
  type StorefrontOptionValue,
  type StorefrontProduct,
  type StorefrontVariant,
} from "@/lib/api/public-catalog"
import {
  getCurrentStorefrontDrop,
  getStorefrontDropBySlug,
  type StorefrontDrop,
  type StorefrontDropProduct,
} from "@/lib/api/public-drops"
import { campaignPurchasability } from "@/lib/domain/campaign-window"

type DetailsProps = {
  params: Promise<{ id: string }>
  searchParams: Promise<{ drop?: string | string[] }>
}

type OptionGroup = {
  id: string
  name: string
  presentation: StorefrontOptionValue["presentation"]
  values: StorefrontOptionValue[]
}

function ProductDetails({ id, dropSlug }: { id: string; dropSlug?: string }) {
  const { addToCart } = useCart()
  const [publicProduct, setPublicProduct] = useState<PublicProduct | null>(null)
  const [drop, setDrop] = useState<StorefrontDrop | null>(null)
  const [dropProduct, setDropProduct] = useState<StorefrontDropProduct | null>(null)
  const [relatedProducts, setRelatedProducts] = useState<StorefrontProduct[]>([])
  const [selectedVariantId, setSelectedVariantId] = useState("")
  const [galleryIndex, setGalleryIndex] = useState(0)
  const [quantity, setQuantity] = useState(1)
  const [loading, setLoading] = useState(true)
  const [loadError, setLoadError] = useState(false)
  const [campaignNow, setCampaignNow] = useState(() => new Date())
  const [campaignSlug, setCampaignSlug] = useState<string | null>(null)

  useEffect(() => {
    let cancelled = false

    async function load() {
      try {
        const [productResult, relatedResult, dropResult] = await Promise.allSettled([
          getPublicProductBySlug(id),
          listPublicProducts({ sort: "newest", limit: 8 }),
          dropSlug ? getStorefrontDropBySlug(dropSlug) : Promise.resolve(null),
        ])
        if (cancelled) return
        if (productResult.status === "rejected") throw productResult.reason
        const productResponse = productResult.value
        setPublicProduct(productResponse)
        if (!dropSlug && productResponse.selling_mode === "preorder") {
          try {
            const currentDrop = await getCurrentStorefrontDrop()
            if (!cancelled && currentDrop.products.some((candidate) => candidate.id === id)) {
              setCampaignSlug(currentDrop.slug)
            }
          } catch {
            if (!cancelled) setCampaignSlug(null)
          }
        }
        const resolvedDrop = dropResult.status === "fulfilled" ? dropResult.value : null
        const resolvedDropProduct = resolvedDrop?.products.find((candidate) => candidate.id === id) ?? null
        if (dropSlug && (!resolvedDrop || !resolvedDropProduct)) {
          throw new Error("Product is not part of the requested drop")
        }
        setDrop(resolvedDrop)
        setDropProduct(resolvedDropProduct)
        const product = resolvedDropProduct ?? toStorefrontProduct(productResponse)
        const firstAvailable =
          product.variants.find((variant) => variant.availableStock > 0) ?? product.variants[0]
        setSelectedVariantId(firstAvailable?.id ?? "")
        if (relatedResult.status === "fulfilled") {
          setRelatedProducts(
            relatedResult.value.data
              .filter((candidate) => candidate.slug !== id)
              .slice(0, 3)
              .map(toStorefrontProduct),
          )
        }
      } catch {
        if (!cancelled) setLoadError(true)
      } finally {
        if (!cancelled) setLoading(false)
      }
    }

    load()
    return () => {
      cancelled = true
    }
  }, [dropSlug, id])

  useEffect(() => {
    if (!drop) return
    const now = Date.now()
    const nextBoundary = [drop.starts_at, drop.closes_at]
      .filter((value): value is string => Boolean(value))
      .map((value) => new Date(value).getTime())
      .filter((value) => value > now)
      .sort((a, b) => a - b)[0]
    if (!nextBoundary) return
    const timer = window.setTimeout(
      () => setCampaignNow(new Date()),
      Math.min(nextBoundary - now, 2_147_000_000),
    )
    return () => window.clearTimeout(timer)
  }, [drop, campaignNow])

  const product = useMemo(
    () => dropProduct ?? (publicProduct ? toStorefrontProduct(publicProduct) : null),
    [dropProduct, publicProduct],
  )
  const variants = useMemo(() => product?.variants ?? [], [product])
  const selectedVariant =
    variants.find((variant) => variant.id === selectedVariantId) ?? variants[0]
  const optionGroups = useMemo(() => buildOptionGroups(variants), [variants])

  if (loading) {
    return (
      <div className="grid min-h-[55svh] place-items-center px-4 text-center">
        <p className="text-sm font-medium text-muted-foreground">Loading merchandise…</p>
      </div>
    )
  }

  if (!product || !publicProduct || loadError) {
    return (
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
    )
  }

  const images = orderedImageUrls(publicProduct)
  const gallery = images.length ? images : [product.image]
  const price = selectedVariant?.price ?? product.price
  const compareAtPrice = selectedVariant?.compareAtPrice
  const isPreorder = product.type === "preorder"
  const inStock = Boolean(selectedVariant && selectedVariant.availableStock > 0)
  const campaignEligibility = drop
    ? campaignPurchasability({ status: drop.status, startsAt: drop.starts_at, closesAt: drop.closes_at }, campaignNow)
    : null
  const hasExplicitOffer = isPreorder
    ? Boolean(dropProduct && campaignEligibility?.purchasable)
    : product.offerKind === "ready_stock"
  const canPurchase = variants.length > 0 && hasExplicitOffer && (isPreorder || inStock)
  const specifications = Object.entries(product.specifications ?? {})

  const maxQuantity = !isPreorder ? selectedVariant?.availableStock : undefined

  function selectOption(value: StorefrontOptionValue) {
    const currentSelections = new Map(
      selectedVariant?.options.map((option) => [option.optionId, option.id]) ?? [],
    )
    currentSelections.set(value.optionId, value.id)
    const compatible = variants.find(
      (variant) => variant.availableStock > 0 && variantMatchesSelections(variant, currentSelections),
    )
    if (compatible) {
      setSelectedVariantId(compatible.id)
      if (product?.type === "ready_stock") {
        setQuantity((current) => Math.max(1, Math.min(current, compatible.availableStock)))
      }
    }
  }

  function optionValueAvailable(value: StorefrontOptionValue) {
    const currentSelections = new Map(
      selectedVariant?.options.map((option) => [option.optionId, option.id]) ?? [],
    )
    currentSelections.set(value.optionId, value.id)
    return variants.some(
      (variant) => variant.availableStock > 0 && variantMatchesSelections(variant, currentSelections),
    )
  }

  function addSelectedToCart() {
    if (!product || !selectedVariant || !canPurchase) return
    addToCart(
      {
        id: product.id,
        variantId: selectedVariant.id,
        variantLabel: selectedVariant.label,
        options: selectedVariant.options.map((option) => ({
          name: option.name,
          value: option.label,
        })),
        name: product.name,
        price,
        image: product.image,
        type: product.type,
        dropId: dropProduct?.dropId,
        dropSlug: drop?.slug,
        productId: dropProduct?.productId,
        paymentRule: dropProduct?.paymentRule,
        requiredAdvance: selectedVariant.requiredAdvance,
        availableStock: isPreorder ? undefined : selectedVariant.availableStock,
      },
      maxQuantity === undefined ? quantity : Math.min(quantity, maxQuantity),
    )
  }

  return (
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
            <div className="relative aspect-[4/5] overflow-hidden rounded-xl bg-muted">
              <Image
                src={gallery[galleryIndex]}
                alt={`${product.name}, ${product.merchandiseType}`}
                fill
                priority
                sizes="(min-width: 1024px) 58vw, 100vw"
                className="object-cover"
              />
              {product.badgeText ? (
                <span className="absolute left-4 top-4 rounded border border-border bg-card px-3 py-1.5 text-xs font-semibold">
                  {product.badgeText}
                </span>
              ) : null}
            </div>
            {gallery.length > 1 ? (
              <div className="mt-3 flex flex-wrap gap-3">
                {gallery.map((image, index) => (
                  <button
                    key={image}
                    type="button"
                    onClick={() => setGalleryIndex(index)}
                    aria-label={`Show product image ${index + 1}`}
                    aria-pressed={galleryIndex === index}
                    className={`relative size-20 overflow-hidden rounded-lg border ${
                      galleryIndex === index ? "border-brand-accent-ink" : "border-border opacity-65"
                    }`}
                  >
                    <Image src={image} alt="" fill sizes="80px" className="object-cover" />
                  </button>
                ))}
              </div>
            ) : null}
          </div>

          <section className="lg:sticky lg:top-28 lg:col-span-5">
            <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm text-muted-foreground">
              <span>{product.merchandiseType}</span>
              {product.inspiration ? (
                <>
                  <span aria-hidden>·</span>
                  <span>{product.inspiration}</span>
                </>
              ) : null}
            </div>
            <h1 className="mt-3 text-balance text-4xl font-bold leading-[1.05] tracking-[-0.035em] sm:text-5xl">
              {product.name}
            </h1>
            <div className="mt-5 flex flex-wrap items-baseline gap-3 font-mono"><span className="text-2xl font-bold text-brand-accent-ink">{price.toLocaleString("en-BD")} BDT</span>{compareAtPrice ? <span className="text-base text-muted-foreground line-through">{compareAtPrice.toLocaleString("en-BD")} BDT</span> : null}{selectedVariant?.discountPercentage ? <span className="rounded bg-brand-accent/10 px-2 py-1 text-xs font-bold text-brand-accent-ink">Save {selectedVariant.discountPercentage}%</span> : null}</div>
            {selectedVariant?.onSale ? <p className="mt-2 text-sm font-semibold text-brand-accent-ink">{selectedVariant.saleLabel || "Special sale"}{selectedVariant.saleEndsAt ? ` · Ends ${new Date(selectedVariant.saleEndsAt).toLocaleString("en-BD", { dateStyle: "medium", timeStyle: "short" })}` : ""}</p> : null}
            <p className="mt-5 max-w-prose text-pretty text-sm leading-6 text-muted-foreground">
              {publicProduct.short_description ?? product.description ?? "A TrendMerch concept made tangible with production details selected for this merchandise type."}
            </p>
            {publicProduct.long_description ? <p className="mt-4 max-w-prose whitespace-pre-line text-sm leading-6 text-muted-foreground">{publicProduct.long_description}</p> : null}

            {optionGroups.length ? (
              <div className="mt-8 space-y-7">
                {optionGroups.map((group) => (
                  <div key={group.id}>
                    <h2 className="text-xs font-bold uppercase tracking-[0.02em]">{group.name}</h2>
                    <div className="mt-3 flex flex-wrap gap-2">
                      {group.values.map((value) => {
                        const selected = selectedVariant?.options.some((option) => option.id === value.id)
                        const available = optionValueAvailable(value)
                        return (
                          <button
                            key={value.id}
                            type="button"
                            onClick={() => selectOption(value)}
                            disabled={!canPurchase || !available}
                            aria-pressed={selected}
                            className={`relative inline-flex min-h-10 min-w-12 items-center justify-center rounded-md border px-4 text-sm font-medium transition-[background-color,border-color,color,transform] active:translate-y-px disabled:cursor-not-allowed disabled:opacity-35 ${
                              selected
                                ? "border-primary bg-primary text-primary-foreground"
                                : "border-border bg-background text-foreground hover:border-foreground/40"
                            }`}
                          >
                            {value.presentation === "color" && value.swatchHex ? (
                              <span
                                className="mr-2 size-4 rounded-full border border-current/20"
                                style={{ backgroundColor: value.swatchHex }}
                                aria-hidden
                              />
                            ) : null}
                            {value.label}
                          </button>
                        )
                      })}
                    </div>
                  </div>
                ))}
              </div>
            ) : null}

            <div className="mt-7 rounded-lg bg-muted p-4 text-sm">
              <p className="font-semibold text-foreground">
                {canPurchase
                  ? isPreorder
                    ? `Preorder open${drop?.closes_at ? ` until ${new Date(drop.closes_at).toLocaleDateString("en-BD", { dateStyle: "medium" })}` : ""}`
                    : "Ready stock available"
                  : campaignEligibility?.reason ?? (product.offerKind === "preorder_context_required" ? "Choose this product from its live drop." : "This option is currently unavailable")}
              </p>
              <p className="mt-1 leading-5 text-muted-foreground">
                {canPurchase
                  ? isPreorder
                    ? `Production begins after this campaign closes.${selectedVariant?.requiredAdvance !== undefined ? ` Required advance: ${selectedVariant.requiredAdvance.toLocaleString("en-BD")} BDT.` : ""}`
                    : "Confirmed orders are prepared for courier dispatch on the next business day."
                  : product.offerKind === "preorder_context_required" ? "Open the current drop to see committed variants and preorder terms." : "Choose another available option or check the next drop."}
              </p>
            </div>
            {product.offerKind === "preorder_context_required" && campaignSlug ? (
              <Link href={`/products/${encodeURIComponent(id)}?drop=${encodeURIComponent(campaignSlug)}`} className="mt-3 inline-flex min-h-11 items-center py-2 text-sm font-semibold text-brand-accent-ink">
                View this product in its drop
              </Link>
            ) : null}

            <div className="mt-6 flex gap-3">
              <div className="flex min-h-11 items-center rounded-lg border border-border">
                <button
                  type="button"
                  onClick={() => setQuantity((current) => Math.max(1, current - 1))}
                  disabled={!canPurchase}
                  className="grid size-11 place-items-center text-muted-foreground hover:text-foreground"
                  aria-label="Decrease quantity"
                >
                  <Minus className="size-4" aria-hidden />
                </button>
                <span className="min-w-8 text-center font-mono text-sm font-bold">{quantity}</span>
                <button
                  type="button"
                  onClick={() => setQuantity((current) => maxQuantity === undefined ? current + 1 : Math.min(current + 1, maxQuantity))}
                  disabled={!canPurchase || (maxQuantity !== undefined && quantity >= maxQuantity)}
                  className="grid size-11 place-items-center text-muted-foreground hover:text-foreground"
                  aria-label="Increase quantity"
                >
                  <Plus className="size-4" aria-hidden />
                </button>
              </div>
              <button
                type="button"
                onClick={addSelectedToCart}
                disabled={!canPurchase}
                className="inline-flex min-h-11 flex-1 items-center justify-center rounded-lg bg-primary px-5 text-sm font-semibold text-primary-foreground transition-colors hover:bg-primary/90 disabled:cursor-not-allowed disabled:opacity-45"
              >
                <ShoppingCart className="mr-2 size-4" aria-hidden /> Add to cart
              </button>
            </div>

            <div className="mt-8 border-y border-border py-5">
              <h2 className="text-sm font-semibold">Product details</h2>
              {specifications.length ? (
                <dl className="mt-3 grid grid-cols-2 gap-x-6 gap-y-3 text-sm">
                  {specifications.map(([label, value]) => (
                    <div key={label}>
                      <dt className="text-muted-foreground">{label}</dt>
                      <dd className="mt-0.5 font-medium text-foreground">{value}</dd>
                    </div>
                  ))}
                </dl>
              ) : (
                <p className="mt-2 text-sm leading-6 text-muted-foreground">
                  Product-specific materials, dimensions, care, and production details will appear here when supplied by the catalog.
                </p>
              )}
            </div>
            {product.contentSections.map((section) => <section key={section.id} className="border-b border-border py-5"><h2 className="text-sm font-semibold">{section.title}</h2><p className="mt-2 whitespace-pre-line text-sm leading-6 text-muted-foreground">{section.body}</p></section>)}
          </section>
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
  )
}

function buildOptionGroups(variants: StorefrontVariant[]): OptionGroup[] {
  const groups = new Map<string, OptionGroup>()
  for (const variant of variants) {
    for (const value of variant.options) {
      const current = groups.get(value.optionId) ?? {
        id: value.optionId,
        name: value.name,
        presentation: value.presentation,
        values: [],
      }
      if (!current.values.some((candidate) => candidate.id === value.id)) {
        current.values.push(value)
      }
      groups.set(value.optionId, current)
    }
  }
  return Array.from(groups.values())
}

function variantMatchesSelections(
  variant: StorefrontVariant,
  selections: Map<string, string>,
) {
  return Array.from(selections).every(([optionId, valueId]) =>
    variant.options.some(
      (option) => option.optionId === optionId && option.id === valueId,
    ),
  )
}

export default function ProductDetailsPage({ params, searchParams }: DetailsProps) {
  const { id } = use(params)
  const resolvedSearchParams = use(searchParams)
  const dropSlug = Array.isArray(resolvedSearchParams.drop)
    ? resolvedSearchParams.drop[0]
    : resolvedSearchParams.drop
  return (
    <CartProvider>
      <div className="flex min-h-screen flex-col bg-background text-foreground">
        <Navbar />
        <ProductDetails id={id} dropSlug={dropSlug} />
        <Footer />
        <CartDrawer />
      </div>
    </CartProvider>
  )
}
