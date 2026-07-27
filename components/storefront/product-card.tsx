"use client"

import Image from "next/image"
import Link from "next/link"
import { useState } from "react"

import type { StorefrontVariant } from "@/lib/api/public-catalog"
import { recordSearchEvent } from "@/lib/api/search"

interface ProductCardProps {
  id: string
  name: string
  price: number
  image: string
  imageAlt?: string
  hoverImage?: string
  hoverImageAlt?: string
  type: "preorder" | "ready_stock"
  badgeText?: string
  merchandiseType?: string
  variants?: StorefrontVariant[]
  purchasable?: boolean
  unavailableLabel?: string
  href?: string
  showMerchandiseType?: boolean
  searchQuery?: string
  searchResultCount?: number
}

export default function ProductCard({
  id,
  name,
  price,
  image,
  imageAlt,
  hoverImage,
  hoverImageAlt,
  type,
  badgeText,
  merchandiseType = "Merchandise",
  variants,
  purchasable = true,
  unavailableLabel = "Unavailable",
  href,
  showMerchandiseType = false,
  searchQuery,
  searchResultCount = 0,
}: ProductCardProps) {
  const [showAlternate, setShowAlternate] = useState(false)
  const availableVariants = (variants ?? []).filter(
    (variant) => type === "preorder" || variant.availableStock > 0,
  )
  const hasVariants = Boolean(variants?.length)
  const soldOut = hasVariants && availableVariants.length === 0
  const displayPrice = availableVariants.length
    ? Math.min(...availableVariants.map((variant) => variant.price))
    : price
  const displayOffer = availableVariants.filter((variant) => variant.price === displayPrice)[0]
  const displayBadge = displayOffer?.onSale
    ? displayOffer.saleLabel || `${displayOffer.discountPercentage}% off`
    : badgeText
  const productHref = href ?? `/products/${id}`
  const availabilityLabel = !purchasable
    ? unavailableLabel
    : soldOut
      ? "Sold out"
      : type === "preorder"
        ? "Preorder"
        : "Ready stock"
  const trackSearchSelection = () => {
    if (!searchQuery) return
    void recordSearchEvent({ event_type: "result_selected", query: searchQuery, source: "shop", result_count: searchResultCount, selected_type: "product", selected_slug: id })
  }

  return (
    <article
      className="group min-w-0"
      onMouseEnter={() => setShowAlternate(true)}
      onMouseLeave={() => setShowAlternate(false)}
    >
      <Link
        href={productHref}
        onClick={trackSearchSelection}
        aria-label={`View ${name}`}
        className="relative block aspect-[4/5] overflow-hidden bg-secondary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink focus-visible:ring-offset-2"
      >
        <Image
          src={image}
          alt={imageAlt?.trim() || `${name}, ${merchandiseType}`}
          fill
          sizes="(max-width: 639px) 50vw, (max-width: 1023px) 33vw, 25vw"
          className={`object-cover transition-[transform,opacity] duration-500 ease-out ${
            hoverImage && showAlternate ? "scale-[1.015] opacity-0" : "scale-100 opacity-100"
          }`}
        />
        {hoverImage ? (
          <Image
            src={hoverImage}
            alt={hoverImageAlt?.trim() || `${name}, alternate view`}
            fill
            sizes="(max-width: 639px) 50vw, (max-width: 1023px) 33vw, 25vw"
            className={`object-cover transition-[transform,opacity] duration-500 ease-out ${
              showAlternate ? "scale-100 opacity-100" : "scale-[0.985] opacity-0"
            }`}
          />
        ) : null}

        {displayBadge && displayBadge !== "Ready Stock" ? (
          <span className="absolute left-2.5 top-2.5 bg-primary px-2 py-1 text-xs font-bold uppercase leading-none text-primary-foreground">
            {displayBadge}
          </span>
        ) : null}

        <span
          className={`absolute bottom-0 left-0 px-2 py-1 text-xs font-bold uppercase leading-none ${
            soldOut || !purchasable
              ? "bg-background text-foreground"
              : type === "preorder"
                ? "bg-brand-accent text-white"
                : "bg-primary text-primary-foreground"
          }`}
        >
          {availabilityLabel}
        </span>
      </Link>

      <div className="pt-3">
        {showMerchandiseType ? (
          <p className="mb-1 text-xs font-medium text-muted-foreground">
            {merchandiseType}
          </p>
        ) : null}
        <Link href={productHref} onClick={trackSearchSelection} className="block focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink">
          <h3 className="line-clamp-2 text-sm font-medium leading-5 text-foreground transition-colors group-hover:text-brand-accent-ink">
            {name}
          </h3>
        </Link>
        <div className="mt-1 flex flex-wrap items-baseline gap-2 text-sm tabular-nums">
          <span className="font-semibold text-foreground">{displayPrice.toLocaleString("en-BD")} BDT</span>
          {displayOffer?.compareAtPrice ? <span className="text-xs text-muted-foreground line-through">{displayOffer.compareAtPrice.toLocaleString("en-BD")} BDT</span> : null}
        </div>
      </div>
    </article>
  )
}
