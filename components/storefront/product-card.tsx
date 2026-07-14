"use client"

import Image from "next/image"
import Link from "next/link"
import { ArrowRight, ShoppingBag } from "lucide-react"
import { useMemo, useState } from "react"

import { useCart } from "@/components/storefront/cart-context"
import type { StorefrontVariant } from "@/lib/api/public-catalog"

interface ProductCardProps {
  id: string
  name: string
  price: number
  image: string
  hoverImage?: string
  type: "preorder" | "ready_stock"
  badgeText?: string
  description?: string
  merchandiseType?: string
  inspiration?: string
  variants?: StorefrontVariant[]
  dropId?: string
  productId?: string
  paymentRule?: "full_payment" | "advance_required" | "cod_remaining_allowed"
  purchasable?: boolean
  unavailableLabel?: string
}

export default function ProductCard({
  id,
  name,
  price,
  image,
  hoverImage,
  type,
  badgeText,
  description,
  merchandiseType = "Merchandise",
  inspiration,
  variants,
  dropId,
  productId,
  paymentRule,
  purchasable = true,
  unavailableLabel = "Unavailable",
}: ProductCardProps) {
  const { addToCart } = useCart()
  const [showAlternate, setShowAlternate] = useState(false)

  const availableVariants = useMemo(
    () => (variants ?? []).filter((variant) => type === "preorder" || variant.availableStock > 0),
    [type, variants],
  )
  const initialVariant = availableVariants[0] ?? variants?.[0]
  const [selectedVariantId, setSelectedVariantId] = useState(initialVariant?.id ?? "")
  const selectedVariant =
    variants?.find((variant) => variant.id === selectedVariantId) ?? initialVariant
  const hasRealVariants = Boolean(variants?.length)
  const soldOut = hasRealVariants && availableVariants.length === 0
  const purchaseDisabled = soldOut || !purchasable
  const productHref = type === "preorder" ? "/drop#drop-products" : `/products/${id}`

  function handleAddToCart() {
    if (purchaseDisabled) return

    addToCart({
      id,
      variantId: selectedVariant?.id,
      variantLabel: selectedVariant?.label,
      options: selectedVariant?.options.map((option) => ({
        name: option.name,
        value: option.label,
      })),
      dropId,
      productId,
      paymentRule,
      requiredAdvance: selectedVariant?.requiredAdvance,
      name,
      price: selectedVariant?.price ?? price,
      image,
      type,
    })
  }

  return (
    <article
      className="group flex h-full flex-col overflow-hidden rounded-xl border border-border bg-card transition-colors duration-300 hover:border-brand-accent-ink/45"
      onMouseEnter={() => setShowAlternate(true)}
      onMouseLeave={() => setShowAlternate(false)}
    >
      <Link href={productHref} className="relative block aspect-[3/4] overflow-hidden bg-secondary">
        <Image
          src={image}
          alt={`${name}, ${merchandiseType}`}
          fill
          sizes="(max-width: 768px) 100vw, (max-width: 1200px) 50vw, 33vw"
          className={`object-cover transition-[transform,opacity] duration-700 ease-out ${
            hoverImage && showAlternate ? "scale-[1.025] opacity-0" : "scale-100 opacity-100"
          }`}
        />
        {hoverImage ? (
          <Image
            src={hoverImage}
            alt={`${name}, alternative view`}
            fill
            sizes="(max-width: 768px) 100vw, (max-width: 1200px) 50vw, 33vw"
            className={`object-cover transition-[transform,opacity] duration-700 ease-out ${
              showAlternate ? "scale-100 opacity-100" : "scale-[0.975] opacity-0"
            }`}
          />
        ) : null}
        {badgeText ? (
          <span
            className={`absolute left-3 top-3 rounded px-2.5 py-1 text-xs font-bold ${
              type === "preorder"
                ? "bg-brand-accent text-white"
                : "border border-border bg-card text-foreground"
            }`}
          >
            {badgeText}
          </span>
        ) : null}
      </Link>

      <div className="flex flex-1 flex-col p-4">
        <div className="flex items-center justify-between gap-3 text-xs text-muted-foreground">
          <span>{merchandiseType}</span>
          {inspiration ? <span className="truncate text-right">{inspiration}</span> : null}
        </div>
        <Link href={productHref} className="mt-2 block">
          <h3 className="text-balance text-base font-semibold text-foreground transition-colors group-hover:text-brand-accent-ink">
            {name}
          </h3>
          {description ? (
            <p className="mt-1 line-clamp-2 text-pretty text-xs leading-5 text-muted-foreground">
              {description}
            </p>
          ) : null}
        </Link>

        <div className="mt-auto flex items-end justify-between gap-4 pt-4">
          <div>
            <p className="font-mono text-sm font-bold tabular-nums text-foreground">
              {(selectedVariant?.price ?? price).toLocaleString()} BDT
            </p>
            <p className="mt-1 text-xs text-muted-foreground">
              {type === "preorder" ? "Made after the drop closes" : "Dispatch after confirmation"}
            </p>
          </div>
          <Link
            href={productHref}
            className="inline-flex min-h-11 items-center text-xs font-semibold text-brand-accent-ink"
          >
            Details <ArrowRight className="ml-1.5 size-3.5" aria-hidden />
          </Link>
        </div>

        {variants && variants.length > 1 ? (
          <label className="mt-4 block text-xs font-semibold text-muted-foreground">
            Choose options
            <select
              value={selectedVariant?.id ?? ""}
              onChange={(event) => setSelectedVariantId(event.target.value)}
              className="mt-1.5 min-h-11 w-full rounded-lg border border-border bg-background px-3 text-sm text-foreground"
              disabled={!purchasable}
            >
              {variants.map((variant) => {
                const unavailable = type === "ready_stock" && variant.availableStock <= 0
                return (
                  <option key={variant.id} value={variant.id} disabled={unavailable}>
                    {variant.label}{unavailable ? " — sold out" : ""}
                  </option>
                )
              })}
            </select>
          </label>
        ) : null}

        <button
          type="button"
          onClick={handleAddToCart}
          disabled={purchaseDisabled}
          className={`mt-3 inline-flex min-h-11 w-full items-center justify-center rounded-lg px-4 text-sm font-semibold transition-[background-color,transform] active:translate-y-px disabled:cursor-not-allowed disabled:opacity-50 ${
            type === "preorder"
              ? "bg-brand-accent text-white hover:bg-brand-accent-hover"
              : "bg-primary text-primary-foreground hover:bg-primary/90"
          }`}
        >
          <ShoppingBag className="mr-2 size-4" aria-hidden />
          {!purchasable
            ? unavailableLabel
            : soldOut
              ? "Sold out"
              : type === "preorder"
                ? "Add preorder"
                : "Add to bag"}
        </button>
      </div>
    </article>
  )
}
