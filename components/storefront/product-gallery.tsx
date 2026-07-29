"use client"

import { Dialog } from "@base-ui/react/dialog"
import Image from "next/image"
import { ChevronLeft, ChevronRight, X, ZoomIn } from "lucide-react"
import { useEffect, useRef, useState } from "react"

type ProductGalleryProps = {
  images: Array<{ url: string; altText?: string }>
  name: string
  merchandiseType: string
  badgeText?: string
}

export function ProductGallery({ images, name, merchandiseType, badgeText }: ProductGalleryProps) {
  const [galleryIndex, setGalleryIndex] = useState(0)
  const [previousImage, setPreviousImage] = useState<(typeof images)[number] | null>(null)
  const touchStart = useRef<number | null>(null)
  const didSwipe = useRef(false)
  const transitionTimer = useRef<number | null>(null)
  const activeImage = images[Math.min(galleryIndex, images.length - 1)]
  const activeAlt = activeImage.altText?.trim() || `${name}, ${merchandiseType}`

  function showImage(index: number) {
    const nextIndex = (index + images.length) % images.length
    if (nextIndex === galleryIndex) return
    setPreviousImage(activeImage)
    if (transitionTimer.current !== null) window.clearTimeout(transitionTimer.current)
    setGalleryIndex(nextIndex)
    transitionTimer.current = window.setTimeout(() => {
      setPreviousImage(null)
      transitionTimer.current = null
    }, 300)
  }

  useEffect(() => () => {
    if (transitionTimer.current !== null) window.clearTimeout(transitionTimer.current)
  }, [])

  function finishSwipe(clientX: number, suppressTriggerClick = false) {
    if (touchStart.current === null) return
    const distance = clientX - touchStart.current
    touchStart.current = null
    if (Math.abs(distance) < 45 || images.length < 2) return
    if (suppressTriggerClick) didSwipe.current = true
    showImage(galleryIndex + (distance < 0 ? 1 : -1))
  }

  return (
    <Dialog.Root>
      <div>
        <Dialog.Trigger
          render={
            <button
              type="button"
              aria-label={`Zoom ${activeAlt}`}
              className="group/gallery relative block aspect-[4/5] w-full touch-pan-y overflow-hidden rounded-xl bg-muted text-left outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink focus-visible:ring-offset-2 lg:aspect-square"
              onClick={(event) => {
                if (!didSwipe.current) return
                event.preventDefault()
                didSwipe.current = false
              }}
              onTouchStart={(event) => {
                didSwipe.current = false
                touchStart.current = event.touches[0]?.clientX ?? null
              }}
              onTouchEnd={(event) => finishSwipe(event.changedTouches[0]?.clientX ?? 0, true)}
            />
          }
        >
          {previousImage && previousImage.url !== activeImage.url ? (
            <Image
              src={previousImage.url}
              alt=""
              fill
              sizes="(min-width: 1024px) 58vw, 100vw"
              className="animate-fade-out object-cover motion-reduce:animate-none"
            />
          ) : null}
          <Image
            key={activeImage.url}
            src={activeImage.url}
            alt={activeAlt}
            fill
            preload
            sizes="(min-width: 1024px) 58vw, 100vw"
            className="animate-fade-in object-cover transition-transform duration-300 ease-out group-hover/gallery:scale-[1.015] motion-reduce:animate-none motion-reduce:transition-none motion-reduce:group-hover/gallery:scale-100"
          />
          <span className="absolute bottom-4 right-4 flex size-11 items-center justify-center rounded-full bg-black/55 text-white backdrop-blur-sm transition-colors group-hover/gallery:bg-black/70" aria-hidden>
            <ZoomIn className="size-4" />
          </span>
          {badgeText ? (
            <span className="absolute left-4 top-4 rounded border border-border bg-card px-3 py-1.5 text-xs font-semibold">
              {badgeText}
            </span>
          ) : null}
        </Dialog.Trigger>

        {images.length > 1 ? (
          <div className="mt-3 flex flex-wrap gap-3" aria-label="Product images">
            {images.map((image, index) => {
              const alt = image.altText?.trim() || `${name}, product view ${index + 1}`
              return (
                <button
                  key={`${image.url}-${index}`}
                  type="button"
                  onClick={() => showImage(index)}
                  aria-label={`Show ${alt}`}
                  aria-pressed={galleryIndex === index}
                  className={`relative size-20 overflow-hidden rounded-lg border outline-none transition-[border-color,opacity] focus-visible:ring-2 focus-visible:ring-brand-accent-ink focus-visible:ring-offset-2 ${
                    galleryIndex === index ? "border-brand-accent-ink" : "border-border opacity-65 hover:opacity-100"
                  }`}
                >
                  <Image src={image.url} alt="" fill sizes="80px" className="object-cover" />
                </button>
              )
            })}
          </div>
        ) : null}
      </div>

      <Dialog.Portal>
        <Dialog.Backdrop className="fixed inset-0 z-[70] bg-black/85 transition-opacity duration-200 data-ending-style:opacity-0 data-starting-style:opacity-0 motion-reduce:transition-none" />
        <Dialog.Popup
          className="fixed inset-0 z-[70] flex touch-pan-y items-center justify-center p-4 outline-none transition-opacity duration-200 data-ending-style:opacity-0 data-starting-style:opacity-0 motion-reduce:transition-none sm:p-8"
          onTouchStart={(event) => { touchStart.current = event.touches[0]?.clientX ?? null }}
          onTouchEnd={(event) => finishSwipe(event.changedTouches[0]?.clientX ?? 0)}
        >
          <Dialog.Title className="sr-only">Expanded product image</Dialog.Title>
          <div className="relative h-full w-full max-w-6xl">
            {previousImage && previousImage.url !== activeImage.url ? (
              <Image src={previousImage.url} alt="" fill sizes="100vw" className="animate-fade-out object-contain motion-reduce:animate-none" />
            ) : null}
            <Image key={activeImage.url} src={activeImage.url} alt={activeAlt} fill sizes="100vw" className="animate-fade-in object-contain motion-reduce:animate-none" />
          </div>
          <Dialog.Close className="absolute right-3 top-3 flex size-11 items-center justify-center rounded-full bg-white/10 text-white transition-colors hover:bg-white/20 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-white sm:right-6 sm:top-6" aria-label="Close expanded image">
            <X className="size-5" aria-hidden />
          </Dialog.Close>
          {images.length > 1 ? (
            <>
              <button type="button" onClick={() => showImage(galleryIndex - 1)} className="absolute left-3 flex size-11 items-center justify-center rounded-full bg-white/10 text-white transition-colors hover:bg-white/20 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-white sm:left-6" aria-label="Previous product image">
                <ChevronLeft className="size-5" aria-hidden />
              </button>
              <button type="button" onClick={() => showImage(galleryIndex + 1)} className="absolute right-3 flex size-11 items-center justify-center rounded-full bg-white/10 text-white transition-colors hover:bg-white/20 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-white sm:right-6" aria-label="Next product image">
                <ChevronRight className="size-5" aria-hidden />
              </button>
            </>
          ) : null}
        </Dialog.Popup>
      </Dialog.Portal>
    </Dialog.Root>
  )
}
