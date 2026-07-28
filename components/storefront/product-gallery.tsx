"use client"

import Image from "next/image"
import { useState } from "react"

type ProductGalleryProps = {
  images: Array<{ url: string; altText?: string }>
  name: string
  merchandiseType: string
  badgeText?: string
}

export function ProductGallery({ images, name, merchandiseType, badgeText }: ProductGalleryProps) {
  const [galleryIndex, setGalleryIndex] = useState(0)
  const activeImage = images[Math.min(galleryIndex, images.length - 1)]
  const activeAlt = activeImage.altText?.trim() || `${name}, ${merchandiseType}`

  return (
    <div>
      <div className="relative aspect-[4/5] overflow-hidden rounded-xl bg-muted lg:aspect-square">
        <Image
          src={activeImage.url}
          alt={activeAlt}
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
          {images.map((image, index) => {
            const alt = image.altText?.trim() || `${name}, product view ${index + 1}`
            return (
              <button
                key={`${image.url}-${index}`}
                type="button"
                onClick={() => setGalleryIndex(index)}
                aria-label={`Show ${alt}`}
                aria-pressed={galleryIndex === index}
                className={`relative size-20 overflow-hidden rounded-lg border ${
                  galleryIndex === index ? "border-brand-accent-ink" : "border-border opacity-65"
                }`}
              >
                <Image src={image.url} alt={alt} fill sizes="80px" className="object-cover" />
              </button>
            )
          })}
        </div>
      ) : null}
    </div>
  )
}
