"use client";

import React, { useState, useEffect, useRef, useCallback } from "react";
import Image from "next/image";
import Link from "next/link";
import { ArrowRight } from "lucide-react";

import CountdownTimer from "./countdown-timer";

import type { HeroSlide } from "@/lib/hero-slides";
import { heroSlides } from "@/lib/hero-slides";

const AUTOPLAY_MS = 7000;
const TRANSITION_MS = 500;
const SWIPE_THRESHOLD_PX = 50;

const EASE_OUT_EXPO = "cubic-bezier(0.16, 1, 0.3, 1)";

export default function HeroCarousel() {
  const [activeIndex, setActiveIndex] = useState(0);
  const [paused, setPaused] = useState(false);
  const [reducedMotion, setReducedMotion] = useState(false);
  const [isDragging, setIsDragging] = useState(false);
  const [dragOffset, setDragOffset] = useState(0);

  const dragStartX = useRef<number | null>(null);
  const trackRef = useRef<HTMLDivElement>(null);

  const slideCount = heroSlides.length;
  const active = heroSlides[activeIndex];

  // Reduced-motion preference drives autoplay off and instant slide changes.
  useEffect(() => {
    const mq = window.matchMedia("(prefers-reduced-motion: reduce)");
    const update = () => setReducedMotion(mq.matches);
    update();
    mq.addEventListener?.("change", update);
    return () => mq.removeEventListener?.("change", update);
  }, []);

  // Autoplay advances every 7s, paused on hover or focus-within, off entirely
  // when reduced motion is requested.
  useEffect(() => {
    if (paused || reducedMotion || slideCount <= 1) return;
    const id = window.setInterval(() => {
      setActiveIndex((i) => (i + 1) % slideCount);
    }, AUTOPLAY_MS);
    return () => window.clearInterval(id);
  }, [paused, reducedMotion, slideCount]);

  const goTo = useCallback(
    (index: number) => {
      const normalized = ((index % slideCount) + slideCount) % slideCount;
      setActiveIndex(normalized);
    },
    [slideCount]
  );

  const onKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === "ArrowRight") {
      e.preventDefault();
      goTo(activeIndex + 1);
    } else if (e.key === "ArrowLeft") {
      e.preventDefault();
      goTo(activeIndex - 1);
    } else if (e.key === "Home") {
      e.preventDefault();
      goTo(0);
    } else if (e.key === "End") {
      e.preventDefault();
      goTo(slideCount - 1);
    }
  };

  // Pointer drag (mouse or touch). Tracks the live offset so the slide follows
  // the finger, commits on release past a threshold.
  const onPointerDown = (e: React.PointerEvent) => {
    if (reducedMotion) return;
    dragStartX.current = e.clientX;
    setIsDragging(true);
    (e.currentTarget as HTMLElement).setPointerCapture?.(e.pointerId);
  };

  const onPointerMove = (e: React.PointerEvent) => {
    if (dragStartX.current === null) return;
    setDragOffset(e.clientX - dragStartX.current);
  };

  const onPointerUp = () => {
    if (dragStartX.current === null) return;
    const dx = dragOffset;
    dragStartX.current = null;
    setIsDragging(false);
    setDragOffset(0);
    if (dx < -SWIPE_THRESHOLD_PX) {
      goTo(activeIndex + 1);
    } else if (dx > SWIPE_THRESHOLD_PX) {
      goTo(activeIndex - 1);
    }
  };

  const trackTransform = `translateX(calc(-${activeIndex * 100}% + ${dragOffset}px))`;

  return (
    <section
      aria-roledescription="carousel"
      aria-label="TrendMerch featured updates"
      className="relative border-b border-border bg-background overflow-hidden"
      onMouseEnter={() => setPaused(true)}
      onMouseLeave={() => setPaused(false)}
      onFocusCapture={() => setPaused(true)}
      onBlurCapture={(e) => {
        if (!e.currentTarget.contains(e.relatedTarget as Node | null)) {
          setPaused(false);
        }
      }}
      onKeyDown={onKeyDown}
      tabIndex={-1}
    >
      {/* Screen-reader live region — announces the active slide title. */}
      <p className="sr-only" aria-live="polite" aria-atomic="true">
        Slide {activeIndex + 1} of {slideCount}: {active?.ariaLabel ?? active?.title}
      </p>

      {/* Slide track. Each slide is w-full shrink-0; the track is the only thing
          that moves. Drag is captured here so pointer capture holds through the
          horizontal drag without dropping to text selection. */}
      <div
        ref={trackRef}
        className="flex w-full will-change-transform select-none"
        style={{
          transform: trackTransform,
          transitionDuration: isDragging
            ? "0ms"
            : reducedMotion
              ? "0ms"
              : `${TRANSITION_MS}ms`,
          transitionTimingFunction: EASE_OUT_EXPO,
          cursor: isDragging ? "grabbing" : "grab",
          touchAction: "pan-y",
        }}
        onPointerDown={onPointerDown}
        onPointerMove={onPointerMove}
        onPointerUp={onPointerUp}
        onPointerCancel={onPointerUp}
      >
        {heroSlides.map((slide, i) => (
          <Slide key={slide.id} slide={slide} active={i === activeIndex} />
        ))}
      </div>

      {/* Pagination dots — real buttons with descriptive labels */}
      <div
        className="absolute inset-x-0 bottom-4 sm:bottom-5 flex items-center justify-center gap-2 z-10"
        role="tablist"
        aria-label="Choose featured slide"
      >
        {heroSlides.map((slide, i) => {
          const dotActive = i === activeIndex;
          return (
            <button
              key={slide.id}
              role="tab"
              type="button"
              aria-selected={dotActive}
              aria-label={`Show slide ${i + 1}: ${slide.ariaLabel ?? slide.title}`}
              onClick={() => goTo(i)}
              className={`h-1.5 rounded-full transition-all duration-300 ease-out focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink focus-visible:ring-offset-2 focus-visible:ring-offset-background ${
                dotActive
                  ? "w-7 sm:w-8 bg-foreground"
                  : "w-2 bg-foreground/30 hover:bg-foreground/60"
              }`}
            />
          );
        })}
      </div>
    </section>
  );
}

/**
 * Single slide — explicit w-full shrink-0 so the slide always owns 100% of the
 * track width. Inactive slides get `inert` to keep them out of the tab order;
 * they stay in the DOM (no class-gated visibility) for SSR, crawlers, and
 * screen readers.
 */
function Slide({ slide, active }: { slide: HeroSlide; active: boolean }) {
  return (
    <div
      className="relative w-full shrink-0"
      aria-hidden={!active}
      inert={!active}
      role="group"
      aria-roledescription="slide"
      aria-label={slide.ariaLabel ?? slide.title}
    >
      {slide.type === "campaign" && <CampaignSlide slide={slide} />}
      {slide.type === "promotion" && <PromotionSlide slide={slide} />}
      {slide.type === "drop_announcement" && <DropSlide slide={slide} />}
    </div>
  );
}

/**
 * Shared slide container — fixes the slide height with a fluid clamp so all
 * slides occupy equal vertical space regardless of content density. Content is
 * vertically centred so shorter slides don't look top- or bottom-heavy.
 */
const SLIDE_INNER =
  "mx-auto max-w-7xl px-4 sm:px-6 lg:px-8 py-12 sm:py-16 lg:py-20 min-h-[clamp(360px,42vh,540px)] flex items-center";

/** Campaign slide — brand intro on a Working Ink (dark) surface. */
function CampaignSlide({
  slide,
}: {
  slide: Extract<HeroSlide, { type: "campaign" }>;
}) {
  const isDark = (slide.theme ?? "surface") === "ink";
  return (
    <div
      className={
        isDark
          ? "bg-primary text-primary-foreground"
          : "bg-background text-foreground"
      }
    >
      <div className={SLIDE_INNER}>
        <div className="max-w-2xl">
          {slide.eyebrow && (
            <span
              className={`inline-flex items-center gap-1.5 text-[11px] font-semibold tracking-[0.18em] uppercase ${
                isDark ? "text-primary-foreground/70" : "text-brand-accent-ink"
              }`}
            >
              <span
                className={`h-1.5 w-1.5 rounded-full bg-brand-accent`}
                aria-hidden
              />
              {slide.eyebrow}
            </span>
          )}
          <h1 className="mt-4 sm:mt-5 text-2xl sm:text-4xl lg:text-5xl font-bold tracking-[-0.025em] leading-[1.15] text-balance">
            {slide.title}
          </h1>
          <p
            className={`mt-4 sm:mt-5 text-sm sm:text-base max-w-xl leading-relaxed text-pretty ${
              isDark ? "text-primary-foreground/80" : "text-muted-foreground"
            }`}
          >
            {slide.body}
          </p>
          {slide.ctaLabel && slide.ctaHref && (
            <Link
              href={slide.ctaHref}
              className="mt-6 sm:mt-8 inline-flex items-center justify-center rounded-lg bg-brand-accent px-6 py-3.5 text-xs font-bold uppercase tracking-[0.14em] text-white hover:bg-brand-accent-hover active:scale-[0.98] transition-all focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink focus-visible:ring-offset-2 focus-visible:ring-offset-primary"
            >
              <span>{slide.ctaLabel}</span>
              <ArrowRight className="ml-2 h-4 w-4" aria-hidden />
            </Link>
          )}
        </div>
      </div>
    </div>
  );
}

/** Promotion slide — cobalt-tinted surface, centred composition. */
function PromotionSlide({
  slide,
}: {
  slide: Extract<HeroSlide, { type: "promotion" }>;
}) {
  return (
    <div className="bg-brand-accent-ink/[0.04] text-foreground">
      <div className={SLIDE_INNER}>
        <div className="max-w-2xl">
          <div className="flex flex-wrap items-center gap-2">
            {slide.eyebrow && (
              <span className="inline-flex items-center text-[11px] font-semibold tracking-[0.18em] uppercase text-brand-accent-ink">
                {slide.eyebrow}
              </span>
            )}
            {slide.badge && (
              <span className="inline-flex items-center rounded border border-brand-accent-ink/25 bg-brand-accent-ink/5 px-2 py-0.5 text-[10px] font-semibold uppercase tracking-[0.14em] text-brand-accent-ink">
                {slide.badge}
              </span>
            )}
          </div>
          <h2 className="mt-4 sm:mt-5 text-2xl sm:text-4xl lg:text-5xl font-bold tracking-[-0.025em] leading-[1.15] text-foreground text-balance">
            {slide.title}
          </h2>
          <p className="mt-4 sm:mt-5 text-sm sm:text-base max-w-xl leading-relaxed text-foreground/75 text-pretty">
            {slide.body}
          </p>
          {slide.ctaLabel && slide.ctaHref && (
            <Link
              href={slide.ctaHref}
              className="mt-6 sm:mt-8 inline-flex items-center justify-center rounded-lg border border-foreground/20 bg-background px-6 py-3.5 text-xs font-bold uppercase tracking-[0.14em] text-foreground hover:border-foreground/40 hover:bg-muted transition-all active:scale-[0.98] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink focus-visible:ring-offset-2 focus-visible:ring-offset-background"
            >
              <span>{slide.ctaLabel}</span>
              <ArrowRight className="ml-2 h-4 w-4" aria-hidden />
            </Link>
          )}
        </div>
      </div>
    </div>
  );
}

/**
 * Drop announcement slide.
 *
 * Responsive layout: on mobile, the image is hidden so the slide stays compact
 * and aligns in height with the other two slides. From the `sm:` breakpoint
 * up, the slide splits into a 12-col grid with the image rail on the left and
 * details on the right — preserving the original drop-led visual on devices
 * wide enough to carry it.
 */
function DropSlide({
  slide,
}: {
  slide: Extract<HeroSlide, { type: "drop_announcement" }>;
}) {
  return (
    <div className="bg-background text-foreground">
      <div className={SLIDE_INNER}>
        <div className="grid grid-cols-1 sm:grid-cols-12 gap-6 sm:gap-10 lg:gap-12 items-center w-full">
          {/* Image rail — hidden on mobile to keep the slide compact. */}
          <div className="hidden sm:flex sm:col-span-5 lg:col-span-5 justify-center sm:justify-start">
            <div className="relative aspect-[3/4] w-full max-w-[280px] sm:max-w-[320px] lg:max-w-[400px] overflow-hidden rounded-2xl border border-border bg-card">
              <Image
                src={slide.image}
                alt={slide.imageAlt}
                fill
                priority
                className="object-cover"
                sizes="(min-width: 1024px) 40vw, (min-width: 640px) 45vw, 0px"
              />
            </div>
          </div>

          {/* Drop details */}
          <div className="sm:col-span-7 lg:col-span-7 flex flex-col space-y-4 sm:space-y-5">
            <span className="inline-flex items-center gap-1.5 self-start rounded-full border border-brand-accent-ink/25 bg-brand-accent-ink/5 px-3 py-1 text-[11px] font-semibold text-brand-accent-ink">
              <span className="h-1.5 w-1.5 rounded-full bg-brand-accent" aria-hidden />
              {slide.eyebrow}
            </span>

            <h2 className="text-2xl sm:text-3xl lg:text-5xl font-bold tracking-[-0.025em] leading-[1.15] text-foreground text-balance">
              {slide.title}
            </h2>

            <p className="text-sm sm:text-base max-w-xl leading-relaxed text-muted-foreground text-pretty">
              {slide.body}
            </p>

            <div className="flex flex-col space-y-2">
              <span className="text-[10px] font-semibold uppercase tracking-[0.14em] text-muted-foreground">
                {slide.closeDate}
              </span>
              <CountdownTimer />
            </div>

            {/* Product-relevant details supplied by the drop record. */}
            <div className="flex flex-wrap items-center gap-x-6 sm:gap-x-8 gap-y-3 sm:gap-y-4 border-y border-border py-4 max-w-xl">
              <div>
                <span className="block text-[10px] font-semibold text-muted-foreground uppercase tracking-[0.14em]">
                  Price
                </span>
                <span className="font-mono text-lg sm:text-xl font-bold tabular-nums text-foreground">
                  {slide.price.toLocaleString()} BDT
                </span>
              </div>
              <div className="h-8 w-px bg-border" />
              <div>
                <span className="block text-[10px] font-semibold text-muted-foreground uppercase tracking-[0.14em]">
                  {slide.primaryDetail.label}
                </span>
                <span className="text-xs font-bold text-foreground block">
                  {slide.primaryDetail.value}
                </span>
              </div>
              <div className="h-8 w-px bg-border" />
              <div>
                <span className="block text-[10px] font-semibold text-muted-foreground uppercase tracking-[0.14em]">
                  {slide.secondaryDetail.label}
                </span>
                <span className="text-xs font-bold text-foreground block">
                  {slide.secondaryDetail.value}
                </span>
              </div>
            </div>

            <Link
              href={slide.ctaHref}
              className="inline-flex items-center justify-center rounded-lg bg-brand-accent px-6 py-3.5 text-xs font-bold uppercase tracking-[0.14em] text-white hover:bg-brand-accent-hover active:scale-[0.98] transition-all self-start focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink focus-visible:ring-offset-2 focus-visible:ring-offset-background"
            >
              <span>{slide.ctaLabel}</span>
              <ArrowRight className="ml-2 h-4 w-4" aria-hidden />
            </Link>
          </div>
        </div>
      </div>
    </div>
  );
}
