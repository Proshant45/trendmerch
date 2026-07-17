"use client"

import Image from "next/image"
import { useState } from "react"

type ProductGalleryProps = {
  images: string[]
  name: string
  merchandiseType: string
  badgeText?: string
}

export function ProductGallery({ images, name, merchandiseType, badgeText }: ProductGalleryProps) {
  const [galleryIndex, setGalleryIndex] = useState(0)
  const activeImage = images[Math.min(galleryIndex, images.length - 1)]

  return (
    <div>
      <div className="relative aspect-[4/5] overflow-hidden rounded-xl bg-muted">
        <Image
          src={activeImage}
          alt={`${name}, ${merchandiseType}`}
          fill
          priority
          sizes="(min-width: 1024px) 58vw, 100vw"
          className="object-cover"
        />
        {badgeText ? (
          <span className="absolute left-4 top-4 rounded border border-border bg-card px-3 py-1.5 text-xs font-semibold">
            {badgeText}
          </span>
        ) : null}
      </div>
      {images.length > 1 ? (
        <div className="mt-3 flex flex-wrap gap-3">
          {images.map((image, index) => (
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
  )
}
