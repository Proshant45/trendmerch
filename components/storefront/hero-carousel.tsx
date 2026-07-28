"use client";

import { getImageProps } from "next/image";
import Link from "next/link";
import { ChevronLeft, ChevronRight } from "lucide-react";
import { useCallback, useEffect, useRef, useState } from "react";

import type { HeroSlide } from "@/lib/hero-slides";

const AUTOPLAY_MS = 6000;

export default function HeroCarousel({ slides }: { slides: HeroSlide[] }) {
  const [activeIndex, setActiveIndex] = useState(0);
  const [visibleCount, setVisibleCount] = useState(1);
  const [paused, setPaused] = useState(false);
  const [reducedMotion, setReducedMotion] = useState(false);
  const railRef = useRef<HTMLDivElement>(null);
  const frameRefs = useRef<Array<HTMLElement | null>>([]);
  const scrollFrame = useRef<number | null>(null);

  useEffect(() => {
    const query = window.matchMedia("(prefers-reduced-motion: reduce)");
    const updatePreference = () => setReducedMotion(query.matches);
    updatePreference();
    query.addEventListener("change", updatePreference);
    return () => query.removeEventListener("change", updatePreference);
  }, []);

  useEffect(() => {
    const updateVisibleCount = () => {
      const nextCount = window.matchMedia("(min-width: 1024px)").matches
        ? 3
        : window.matchMedia("(min-width: 640px)").matches
          ? 2
          : 1;
      setVisibleCount(Math.min(nextCount, slides.length));
    };

    updateVisibleCount();
    window.addEventListener("resize", updateVisibleCount);
    return () => window.removeEventListener("resize", updateVisibleCount);
  }, [slides.length]);

  const lastPosition = Math.max(slides.length - visibleCount, 0);
  const positionCount = lastPosition + 1;
  const activePosition = Math.min(activeIndex, lastPosition);

  const goTo = useCallback(
    (index: number) => {
      if (!slides.length) return;
      const nextIndex = ((index % positionCount) + positionCount) % positionCount;
      setActiveIndex(nextIndex);
      const rail = railRef.current;
      const frame = frameRefs.current[nextIndex];
      if (!rail || !frame) return;

      // scrollIntoView can move the document vertically when autoplay runs
      // while the user is reading another section. Scroll only this rail.
      const left = frame.getBoundingClientRect().left - rail.getBoundingClientRect().left + rail.scrollLeft;
      rail.scrollTo({ left, behavior: reducedMotion ? "auto" : "smooth" });
    },
    [positionCount, reducedMotion, slides.length],
  );

  useEffect(() => {
    if (paused || reducedMotion || positionCount <= 1) return;
    const timer = window.setInterval(() => goTo(activePosition + 1), AUTOPLAY_MS);
    return () => window.clearInterval(timer);
  }, [activePosition, goTo, paused, positionCount, reducedMotion]);

  const updateActiveSlide = () => {
    if (scrollFrame.current !== null) return;
    scrollFrame.current = window.requestAnimationFrame(() => {
      scrollFrame.current = null;
      const rail = railRef.current;
      if (!rail) return;
      const railLeft = rail.getBoundingClientRect().left;
      let closestIndex = 0;
      let closestDistance = Number.POSITIVE_INFINITY;

      frameRefs.current.forEach((frame, index) => {
        if (!frame) return;
        const distance = Math.abs(frame.getBoundingClientRect().left - railLeft);
        if (distance < closestDistance) {
          closestDistance = distance;
          closestIndex = index;
        }
      });
      setActiveIndex(Math.min(closestIndex, lastPosition));
    });
  };

  const onKeyDown = (event: React.KeyboardEvent) => {
    if (event.key === "ArrowLeft") {
      event.preventDefault();
      goTo(activePosition - 1);
    }
    if (event.key === "ArrowRight") {
      event.preventDefault();
      goTo(activePosition + 1);
    }
  };

  if (!slides.length) return null;

  return (
    <section
      aria-label="Featured campaigns"
      aria-roledescription="carousel"
      className="group/hero relative border-b border-border bg-background py-2 sm:py-3"
      onMouseEnter={() => setPaused(true)}
      onMouseLeave={() => setPaused(false)}
      onFocusCapture={() => setPaused(true)}
      onBlurCapture={(event) => {
        if (!event.currentTarget.contains(event.relatedTarget as Node | null)) setPaused(false);
      }}
      onKeyDown={onKeyDown}
    >
      <p className="sr-only" aria-live={paused ? "polite" : "off"} aria-atomic="true">
        Showing campaigns {activePosition + 1} to {Math.min(activePosition + visibleCount, slides.length)} of {slides.length}.
      </p>

      <div
        ref={railRef}
        className="hero-carousel-rail"
        onScroll={updateActiveSlide}
        onPointerDown={() => setPaused(true)}
        onPointerUp={() => setPaused(false)}
        onPointerCancel={() => setPaused(false)}
        onKeyDown={(event) => {
          if (event.key === "Home") {
            event.preventDefault();
            goTo(0);
          }
          if (event.key === "End") {
            event.preventDefault();
            goTo(lastPosition);
          }
        }}
      >
        {slides.map((slide, index) => (
          <Link
            key={slide.id}
            href={slide.href}
            ref={(node) => {
              frameRefs.current[index] = node;
            }}
            className="hero-carousel-slide group/slide relative isolate shrink-0 snap-start overflow-hidden rounded-md bg-muted focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink focus-visible:ring-offset-2"
            aria-label={`${slide.alt}. Open campaign.`}
          >
            <CampaignImage slide={slide} eager={index < visibleCount} />
          </Link>
        ))}
      </div>

      {positionCount > 1 && (
        <>
          <button
            type="button"
            onClick={() => goTo(activePosition - 1)}
            className="absolute left-5 top-1/2 hidden size-11 -translate-y-1/2 items-center justify-center rounded-full bg-background/90 text-foreground shadow-sm opacity-0 transition-[opacity,transform,background-color] duration-200 hover:bg-background active:-translate-y-[48%] focus-visible:opacity-100 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink lg:flex lg:group-hover/hero:opacity-100"
            aria-label="Previous campaign"
          >
            <ChevronLeft className="size-5" aria-hidden />
          </button>
          <button
            type="button"
            onClick={() => goTo(activePosition + 1)}
            className="absolute right-5 top-1/2 hidden size-11 -translate-y-1/2 items-center justify-center rounded-full bg-background/90 text-foreground shadow-sm opacity-0 transition-[opacity,transform,background-color] duration-200 hover:bg-background active:-translate-y-[48%] focus-visible:opacity-100 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink lg:flex lg:group-hover/hero:opacity-100"
            aria-label="Next campaign"
          >
            <ChevronRight className="size-5" aria-hidden />
          </button>

          <div className="mt-3 flex min-h-8 justify-center" aria-label="Choose campaign position">
            <div className="flex items-center rounded-full bg-foreground/10 px-2 py-1 backdrop-blur-sm dark:bg-black/40">
              {Array.from({ length: positionCount }, (_, index) => (
                <button
                  key={index}
                  type="button"
                  onClick={() => goTo(index)}
                  aria-label={`Show campaigns ${index + 1} to ${Math.min(index + visibleCount, slides.length)}`}
                  aria-pressed={activePosition === index}
                  className="flex size-8 items-center justify-center rounded-full focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink"
                >
                  <span className={`block h-1.5 rounded-full transition-[width,background-color] duration-200 ${activePosition === index ? "w-5 bg-foreground dark:bg-white" : "w-1.5 bg-foreground/40 dark:bg-white/60 hover:bg-foreground/70 dark:hover:bg-white/80"}`} />
                </button>
              ))}
            </div>
          </div>
        </>
      )}
    </section>
  );
}

function CampaignImage({ slide, eager }: { slide: HeroSlide; eager: boolean }) {
  const common = {
    alt: slide.alt,
    sizes: "(max-width: 639px) calc(100vw - 44px), (max-width: 1023px) 50vw, 34vw",
  };
  const {
    props: { srcSet: desktopSrcSet },
  } = getImageProps({
    ...common,
    src: slide.desktopImage,
    width: 1600,
    height: 2000,
    quality: 82,
  });
  const {
    props: { srcSet: mobileSrcSet, ...imageProps },
  } = getImageProps({
    ...common,
    src: slide.mobileImage ?? slide.desktopImage,
    width: 1200,
    height: 1200,
    quality: 80,
  });

  return (
    <div className="relative size-full overflow-hidden bg-muted/40">
      <picture>
        <source media="(min-width: 640px)" srcSet={desktopSrcSet} />
        <source media="(max-width: 639px)" srcSet={mobileSrcSet} />
        <img
          {...imageProps}
          alt=""
          aria-hidden="true"
          className="absolute inset-0 size-full object-cover blur-2xl scale-110 opacity-35 select-none pointer-events-none"
        />
      </picture>
      <picture>
        <source media="(min-width: 640px)" srcSet={desktopSrcSet} />
        <source media="(max-width: 639px)" srcSet={mobileSrcSet} />
        <img
          {...imageProps}
          alt={slide.alt}
          loading={eager ? "eager" : "lazy"}
          fetchPriority={eager ? "high" : "auto"}
          className="relative z-10 size-full object-contain transition-transform duration-500 ease-out group-hover/slide:scale-[1.01]"
        />
      </picture>
    </div>
  );
}
