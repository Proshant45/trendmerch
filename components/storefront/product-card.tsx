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
}: ProductCardProps) {
  const { addToCart } = useCart();
  const [isHovered, setIsHovered] = useState(false);

  // Size options come from real variants when available.
  const sizes =
    variants && variants.length > 0
      ? Array.from(new Set(variants.map((v) => v.size).filter((s) => s !== "")))
      : DEFAULT_SIZES;


  const [selectedSize, setSelectedSize] = useState<string>(
    () => sizes[0] ?? "L"
  );

  const handleAddToCart = (e: React.MouseEvent) => {
    e.preventDefault();
    e.stopPropagation();

    // Resolve the selected size to a concrete, preferably in-stock, variant so
    // the cart carries a real variant_id for checkout.
    const resolved =
      variants && variants.length > 0
        ? variants.find((v) => v.size === selectedSize && v.availableStock > 0) ??
          variants.find((v) => v.availableStock > 0) ??
          variants.find((v) => v.size === selectedSize) ??
          variants[0]
        : undefined;

    addToCart({
      id,
      variantId: resolved?.id,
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
      className="group flex flex-col overflow-hidden rounded-xl border border-border bg-card hover:border-brand-accent-ink/30 hover:shadow-md transition-all duration-500 ease-out"
      onMouseEnter={() => setIsHovered(true)}
      onMouseLeave={() => setIsHovered(false)}
    >
      {/* Image Container */}
      <div className="relative aspect-[3/4] overflow-hidden bg-secondary">
        {/* Link wrapping the image area */}
        <Link href={`/products/${id}`} className="absolute inset-0 z-0">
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
            className={`absolute top-3 left-3 z-10 rounded px-2.5 py-1 text-[10px] font-black uppercase tracking-wider ${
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
              <span className="text-[10px] font-bold text-zinc-400 uppercase tracking-widest block mb-1.5">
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
                    className={`size-11 text-xs font-black rounded flex items-center justify-center transition-all ${
                      selectedSize === size
                        ? type === "preorder"
                          ? "bg-brand-accent text-white"
                          : "bg-white text-black"
                        : "bg-white/10 text-zinc-300 hover:bg-white/20 hover:text-white"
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
            className={`w-full py-2.5 px-4 rounded-lg font-black text-xs uppercase tracking-widest flex items-center justify-center space-x-2 transition-all ${
              type === "preorder"
                ? "bg-brand-accent text-white hover:bg-brand-accent-hover active:scale-[0.98]"
                : "bg-white text-black hover:bg-zinc-200 active:scale-[0.98]"
            }`}
          >
            <ShoppingCart className="h-4 w-4" />
            <span>{type === "preorder" ? "Preorder Now" : "Add to Cart"}</span>
          </button>
        </div>
      </div>

      {/* Info */}
      <Link href={`/products/${id}`} className="flex flex-col p-4 flex-grow">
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
          <span className="text-[10px] font-semibold uppercase tracking-[0.14em] text-muted-foreground">
            {type === "preorder" ? "Est. dispatch 14 days" : "Instant ship"}
          </span>
        </div>
      </Link>

      {/* Mobile Actions (Visible on Mobile Only) */}
      <div className="md:hidden px-4 pb-4 pt-0 flex flex-col space-y-3 mt-1">
        <div className="h-px bg-border w-full mb-2" />
        {sizes.length > 0 && (
          <div>
            <span className="text-[10px] font-bold text-muted-foreground uppercase tracking-widest block mb-1.5">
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
                  className={`size-11 text-xs font-black rounded flex items-center justify-center transition-all ${
                    selectedSize === size
                      ? type === "preorder"
                        ? "bg-brand-accent text-white"
                        : "bg-primary text-primary-foreground"
                      : "bg-muted text-muted-foreground hover:bg-zinc-200 active:scale-95"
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
          className={`w-full py-2.5 px-4 rounded-lg font-black text-xs uppercase tracking-widest flex items-center justify-center space-x-2 active:scale-[0.98] transition-all ${
            type === "preorder"
              ? "bg-brand-accent text-white hover:bg-brand-accent-hover"
              : "bg-primary text-primary-foreground hover:bg-primary/90"
          }`}
        >
          <ShoppingCart className="h-4 w-4" />
          <span>{type === "preorder" ? "Preorder Now" : "Add to Cart"}</span>
        </button>
      </div>
    </div>
  );
}
