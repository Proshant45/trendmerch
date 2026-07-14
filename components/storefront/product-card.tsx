"use client";

import React, { useState } from "react";
import Image from "next/image";
import Link from "next/link";
import { ShoppingCart } from "lucide-react";
import { useCart } from "./cart-context";
import type { StorefrontVariant } from "@/lib/api/public-catalog";

interface ProductCardProps {
  id: string;
  name: string;
  price: number;
  image: string;
  hoverImage?: string;
  type: "preorder" | "ready_stock";
  badgeText?: string;
  description?: string;
  variants?: StorefrontVariant[];
  dropId?: string;
  productId?: string;
  paymentRule?: "full_payment" | "advance_required" | "cod_remaining_allowed";
  purchasable?: boolean;
  unavailableLabel?: string;
}

const DEFAULT_SIZES = ["M", "L", "XL", "XXL"];

export default function ProductCard({
  id,
  name,
  price,
  image,
  hoverImage,
  type,
  badgeText,
  description,
  variants,
  dropId,
  productId,
  paymentRule,
  purchasable = true,
  unavailableLabel = "Unavailable",
}: ProductCardProps) {
  const { addToCart } = useCart();
  const [isHovered, setIsHovered] = useState(false);

  // Size options come from real variants when available.
  const sizes =
    variants && variants.length > 0
      ? Array.from(new Set(variants.map((v) => v.size).filter((s) => s !== "")))
      : DEFAULT_SIZES;

  const availableSizes = new Set(
    (variants ?? [])
      .filter((variant) => type === "preorder" || variant.availableStock > 0)
      .map((variant) => variant.size)
  );
  const soldOut = variants !== undefined && variants.length > 0 && availableSizes.size === 0;
  const purchaseDisabled = soldOut || !purchasable;
  const productHref = type === "preorder" ? "/drop#drop-products" : `/products/${id}`;


  const [selectedSize, setSelectedSize] = useState<string>(
    () => sizes[0] ?? "L"
  );

  const handleAddToCart = (e: React.MouseEvent) => {
    e.preventDefault();
    e.stopPropagation();
    if (purchaseDisabled) return;

    // Resolve the selected size to a concrete, preferably in-stock, variant so
    // the cart carries a real variant_id for checkout.
    const resolved =
      variants && variants.length > 0
        ? variants.find((v) => v.size === selectedSize && (type === "preorder" || v.availableStock > 0)) ??
          variants.find((v) => type === "preorder" || v.availableStock > 0) ??
          variants.find((v) => v.size === selectedSize) ??
          variants[0]
        : undefined;

    addToCart({
      id,
      variantId: resolved?.id,
      dropId,
      productId,
      paymentRule,
      requiredAdvance: resolved?.requiredAdvance,
      name,
      price: resolved?.price ?? price,
      size: resolved?.size ?? selectedSize,
      color: resolved?.colorName,
      image,
      type,
    });
  };

  return (
    <div
      className="group flex flex-col overflow-hidden rounded-xl border border-border bg-card transition-colors duration-300 hover:border-brand-accent-ink/40"
      onMouseEnter={() => setIsHovered(true)}
      onMouseLeave={() => setIsHovered(false)}
    >
      {/* Image Container */}
      <div className="relative aspect-[3/4] overflow-hidden bg-secondary">
        {/* Link wrapping the image area */}
        <Link href={productHref} className="absolute inset-0 z-0">
          {/* Primary Image */}
          <Image
            src={image}
            alt={name}
            fill
            sizes="(max-width: 768px) 100vw, (max-width: 1200px) 50vw, 33vw"
            className={`object-cover object-center transition-all duration-700 ease-in-out ${
              hoverImage && isHovered ? "opacity-0 scale-105" : "opacity-100 scale-100"
            }`}
          />

          {/* Alternate Image on Hover */}
          {hoverImage && (
            <Image
              src={hoverImage}
              alt={`${name} alternative view`}
              fill
              sizes="(max-width: 768px) 100vw, (max-width: 1200px) 50vw, 33vw"
              className={`object-cover object-center transition-all duration-700 ease-in-out absolute top-0 left-0 ${
                isHovered ? "opacity-100 scale-100" : "opacity-0 scale-95"
              }`}
            />
          )}
        </Link>

        {/* Badge */}
        {badgeText && (
          <span
            className={`absolute top-3 left-3 z-10 rounded px-2.5 py-1 text-xs font-bold ${
              type === "preorder"
                ? "bg-brand-accent text-white"
                : "border border-border bg-card text-foreground"
            }`}
          >
            {badgeText}
          </span>
        )}

        {/* Quick Add Overlay (Desktop Only - retains dark styling over image for readability) */}
        <div className="hidden md:flex absolute inset-x-0 bottom-0 z-10 bg-gradient-to-t from-black/95 via-black/60 to-transparent p-4 translate-y-full group-hover:translate-y-0 focus-within:translate-y-0 transition-transform duration-300 ease-out flex-col justify-end">
          {/* Size Selector */}
          {sizes.length > 0 && (
            <div className="mb-3">
              <span className="mb-1.5 block text-xs font-semibold text-zinc-300">
                Select Size
              </span>
              <div className="flex space-x-1.5">
                {sizes.map((size) => (
                  <button
                    key={size}
                    onClick={(e) => {
                      e.preventDefault();
                      e.stopPropagation();
                      setSelectedSize(size);
                    }}
                    aria-pressed={selectedSize === size}
                    aria-label={`Select size ${size}`}
                    disabled={!purchasable || (variants !== undefined && variants.length > 0 && !availableSizes.has(size))}
                    className={`size-11 text-xs font-black rounded flex items-center justify-center transition-all ${
                      selectedSize === size
                        ? type === "preorder"
                          ? "bg-brand-accent text-white"
                          : "bg-white text-black"
                        : "bg-white/10 text-zinc-300 hover:bg-white/20 hover:text-white disabled:cursor-not-allowed disabled:opacity-35"
                    }`}
                  >
                    {size}
                  </button>
                ))}
              </div>
            </div>
          )}


          {/* Action Button */}
          <button
            onClick={handleAddToCart}
            disabled={purchaseDisabled}
            className={`flex min-h-11 w-full items-center justify-center space-x-2 rounded-lg px-4 text-xs font-bold transition-all disabled:cursor-not-allowed disabled:opacity-50 ${
              type === "preorder"
                ? "bg-brand-accent text-white hover:bg-brand-accent-hover active:scale-[0.98]"
                : "bg-white text-black hover:bg-zinc-200 active:scale-[0.98]"
            }`}
          >
            <ShoppingCart className="h-4 w-4" />
            <span>{!purchasable ? unavailableLabel : soldOut ? "Sold out" : type === "preorder" ? "Preorder now" : "Add to cart"}</span>
          </button>
        </div>
      </div>

      {/* Info */}
      <Link href={productHref} className="flex flex-col p-4 flex-grow">
        <h3 className="text-sm font-semibold text-foreground line-clamp-1 group-hover:text-brand-accent-ink transition-colors">
          {name}
        </h3>
        {description && (
          <p className="mt-1 text-xs text-muted-foreground line-clamp-2 leading-relaxed text-pretty">{description}</p>
        )}
        <div className="mt-auto pt-3 flex items-center justify-between">
          <span className="font-mono text-sm font-bold tabular-nums text-foreground">
            {price.toLocaleString()} BDT
          </span>
          <span className="text-xs font-medium text-muted-foreground">
            {!purchasable ? unavailableLabel : type === "preorder" ? "Est. dispatch 14 days" : "Dispatch in 24h"}
          </span>
        </div>
      </Link>

      {/* Mobile Actions (Visible on Mobile Only) */}
      <div className="md:hidden px-4 pb-4 pt-0 flex flex-col space-y-3 mt-1">
        <div className="h-px bg-border w-full mb-2" />
        {sizes.length > 0 && (
          <div>
            <span className="mb-1.5 block text-xs font-semibold text-muted-foreground">
              Select Size
            </span>
            <div className="flex space-x-1.5">
              {sizes.map((size) => (
                <button
                  key={size}
                  onClick={(e) => {
                    e.preventDefault();
                    e.stopPropagation();
                    setSelectedSize(size);
                  }}
                  aria-pressed={selectedSize === size}
                  aria-label={`Select size ${size}`}
                  disabled={!purchasable || (variants !== undefined && variants.length > 0 && !availableSizes.has(size))}
                  className={`size-11 text-xs font-black rounded flex items-center justify-center transition-all ${
                    selectedSize === size
                      ? type === "preorder"
                        ? "bg-brand-accent text-white"
                        : "bg-primary text-primary-foreground"
                      : "bg-muted text-muted-foreground hover:bg-zinc-200 active:scale-95 disabled:cursor-not-allowed disabled:opacity-35"
                  }`}
                >
                  {size}
                </button>
              ))}
            </div>
          </div>
        )}


        <button
          onClick={handleAddToCart}
          disabled={purchaseDisabled}
          className={`flex min-h-11 w-full items-center justify-center space-x-2 rounded-lg px-4 text-xs font-bold transition-all active:scale-[0.98] disabled:cursor-not-allowed disabled:opacity-50 ${
            type === "preorder"
              ? "bg-brand-accent text-white hover:bg-brand-accent-hover"
              : "bg-primary text-primary-foreground hover:bg-primary/90"
          }`}
        >
          <ShoppingCart className="h-4 w-4" />
          <span>{!purchasable ? unavailableLabel : soldOut ? "Sold out" : type === "preorder" ? "Preorder now" : "Add to cart"}</span>
        </button>
      </div>
    </div>
  );
}
