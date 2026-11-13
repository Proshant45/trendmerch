"use client"

import Link from "next/link"
import { Minus, Plus, ShoppingCart } from "lucide-react"
import { useEffect, useMemo, useState } from "react"
import type { ReactNode } from "react"

import { useCart } from "@/components/storefront/cart-context"
import type {
  StorefrontOptionValue,
  StorefrontProduct,
  StorefrontVariant,
} from "@/lib/api/public-catalog"
import { campaignPurchasability } from "@/lib/domain/campaign-window"
import type { DropStatus, PaymentRule } from "@/lib/domain/drops"
import {
  initialStorefrontVariantId,
  storefrontOptionValueAvailable,
  storefrontVariantForOptionValue,
} from "@/lib/storefront/variant-selection"

export type DropContext = {
  name: string
  slug: string
  status: DropStatus
  starts_at?: string | null
  closes_at?: string | null
  dropId: string
  productId: string
  paymentRule: PaymentRule
}

type ProductPurchasePanelProps = {
  product: StorefrontProduct
  shortDescription?: string
  longDescription?: string
  dropContext: DropContext | null
  campaignSlug: string | null
  initialVariantId?: string
  breadcrumb?: ReactNode
}

type OptionGroup = {
  id: string
  name: string
  presentation: StorefrontOptionValue["presentation"]
  values: StorefrontOptionValue[]
}

export function ProductPurchasePanel({
  product,
  shortDescription,
  longDescription,
  dropContext,
  campaignSlug,
  initialVariantId,
  breadcrumb,
}: ProductPurchasePanelProps) {
  const { addToCart } = useCart()
  const variants = product.variants
  const [selectedVariantId, setSelectedVariantId] = useState(
    () => initialStorefrontVariantId(variants, product.type, initialVariantId),
  )
  const [quantity, setQuantity] = useState(1)
  const [campaignNow, setCampaignNow] = useState(() => new Date())

  // Re-evaluate campaign purchasability when the next drop boundary passes.
  useEffect(() => {
    if (!dropContext) return
    const now = Date.now()
    const nextBoundary = [dropContext.starts_at, dropContext.closes_at]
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
  }, [dropContext, campaignNow])

  const selectedVariant =
    variants.find((variant) => variant.id === selectedVariantId) ?? variants[0]
  const optionGroups = useMemo(() => buildOptionGroups(variants), [variants])

  const price = selectedVariant?.price ?? product.price
  const compareAtPrice = selectedVariant?.compareAtPrice
  const isPreorder = product.type === "preorder"
  const inStock = Boolean(selectedVariant && selectedVariant.availableStock > 0)
  const campaignEligibility = dropContext
    ? campaignPurchasability(
        { status: dropContext.status, startsAt: dropContext.starts_at, closesAt: dropContext.closes_at },
        campaignNow,
      )
    : null
  const hasExplicitOffer = isPreorder
    ? Boolean(dropContext && campaignEligibility?.purchasable)
    : product.offerKind === "ready_stock"
  const canPurchase = variants.length > 0 && hasExplicitOffer && (isPreorder || inStock)
  const maximumQuantity = isPreorder
    ? Number.POSITIVE_INFINITY
    : selectedVariant?.availableStock ?? 0
  const specifications = Object.entries(product.specifications ?? {})

  function selectOption(value: StorefrontOptionValue) {
    const compatible = storefrontVariantForOptionValue(
      variants,
      product.type,
      selectedVariant,
      value,
    )
    if (!compatible) return
    setSelectedVariantId(compatible.id)
    if (!isPreorder) {
      setQuantity((current) => Math.min(current, compatible.availableStock))
    }
  }

  function optionValueAvailable(value: StorefrontOptionValue) {
    return storefrontOptionValueAvailable(variants, product.type, value)
  }

  function addSelectedToCart() {
    if (!selectedVariant || !canPurchase) return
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
        dropId: dropContext?.dropId,
        dropSlug: dropContext?.slug,
        productId: dropContext?.productId,
        paymentRule: dropContext?.paymentRule,
        requiredAdvance: selectedVariant.requiredAdvance,
        availableStock: selectedVariant.availableStock,
      },
      quantity,
    )
  }

  return (
    <section className="lg:sticky lg:top-28 lg:col-span-5">
      {breadcrumb ? <div className="mb-6">{breadcrumb}</div> : null}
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
      <div className="mt-5 flex flex-wrap items-baseline gap-3 font-mono">
        <span className="text-2xl font-bold text-foreground">{price.toLocaleString("en-BD")} BDT</span>
        {compareAtPrice ? <span className="text-base text-muted-foreground line-through">{compareAtPrice.toLocaleString("en-BD")} BDT</span> : null}
        {selectedVariant?.discountPercentage ? <span className="rounded bg-success/10 px-2 py-1 text-xs font-bold text-success">Save {selectedVariant.discountPercentage}%</span> : null}
      </div>
      {selectedVariant?.onSale ? <p className="mt-2 text-sm font-semibold text-success">{selectedVariant.saleLabel || "Special sale"}{selectedVariant.saleEndsAt ? ` · Ends ${new Date(selectedVariant.saleEndsAt).toLocaleString("en-BD", { dateStyle: "medium", timeStyle: "short" })}` : ""}</p> : null}
      <p className="mt-5 max-w-prose text-pretty text-sm leading-6 text-muted-foreground">
        {shortDescription ?? product.description ?? "A TrendMerch concept made tangible with production details selected for this merchandise type."}
      </p>
      {longDescription ? <p className="mt-4 max-w-prose whitespace-pre-line text-sm leading-6 text-muted-foreground">{longDescription}</p> : null}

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
                      disabled={!hasExplicitOffer || !available}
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
              ? `Preorder open${dropContext?.closes_at ? ` until ${new Date(dropContext.closes_at).toLocaleDateString("en-BD", { dateStyle: "medium" })}` : ""}`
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
        <Link href={`/products/${encodeURIComponent(product.id)}?drop=${encodeURIComponent(campaignSlug)}`} className="mt-3 inline-flex min-h-11 items-center py-2 text-sm font-semibold text-brand-accent-ink">
          View this product in its drop
        </Link>
      ) : null}

      <div className="mt-6 flex gap-3">
        <div className="flex min-h-11 items-center rounded-lg border border-border">
          <button
            type="button"
            onClick={() => setQuantity((current) => Math.max(1, current - 1))}
            disabled={!canPurchase || quantity <= 1}
            className="grid size-11 place-items-center text-muted-foreground transition-colors hover:text-foreground disabled:cursor-not-allowed disabled:opacity-35 disabled:hover:text-muted-foreground"
            aria-label="Decrease quantity"
          >
            <Minus className="size-4" aria-hidden />
          </button>
          <span className="min-w-8 text-center font-mono text-sm font-bold">{quantity}</span>
          <button
            type="button"
            onClick={() => setQuantity((current) => Math.min(maximumQuantity, current + 1))}
            disabled={!canPurchase || quantity >= maximumQuantity}
            className="grid size-11 place-items-center text-muted-foreground transition-colors hover:text-foreground disabled:cursor-not-allowed disabled:opacity-35 disabled:hover:text-muted-foreground"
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
      {canPurchase && !isPreorder && selectedVariant ? (
        <p className="mt-2 text-xs text-muted-foreground">
          {selectedVariant.availableStock === 1
            ? "Only 1 available"
            : `${selectedVariant.availableStock.toLocaleString("en-BD")} available`}
        </p>
      ) : null}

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
