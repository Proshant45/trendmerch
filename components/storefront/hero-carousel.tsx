"use client";

import { getImageProps } from "next/image";
import Link from "next/link";
import { Pause, Play } from "lucide-react";
import { useCallback, useEffect, useRef, useState } from "react";

import type { HeroSlide } from "@/lib/hero-slides";

const AUTOPLAY_MS = 4500;

export default function HeroCarousel({ slides }: { slides: HeroSlide[] }) {
  const [activeIndex, setActiveIndex] = useState(0);
  const [visibleCount, setVisibleCount] = useState(1);
  const [paused, setPaused] = useState(false);
  const [userPaused, setUserPaused] = useState(false);
  const [reducedMotion, setReducedMotion] = useState(false);
  const [isTransitioning, setIsTransitioning] = useState(false);
  const [dragOffset, setDragOffset] = useState(0);

  const containerRef = useRef<HTMLDivElement>(null);
  const pointerStartX = useRef<number | null>(null);
  const pointerDeltaX = useRef<number>(0);
  const isDragAction = useRef<boolean>(false);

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

  const total = slides.length;
  const cloneCount = Math.min(visibleCount, total);

  // Triple buffer for seamless infinite sliding
  const bufferSlides =
    total > 1
      ? [
          ...slides.slice(-cloneCount).map((s) => ({ slide: s, clone: true, key: `before-${s.id}` })),
          ...slides.map((s) => ({ slide: s, clone: false, key: `main-${s.id}` })),
          ...slides.slice(0, cloneCount).map((s) => ({ slide: s, clone: true, key: `after-${s.id}` })),
        ]
      : slides.map((s) => ({ slide: s, clone: false, key: `main-${s.id}` }));

  const goTo = useCallback(
    (index: number) => {
      if (!total || isTransitioning) return;
      setIsTransitioning(true);
      setActiveIndex(index);
    },
    [total, isTransitioning]
  );

  const handleTransitionEnd = () => {
    setIsTransitioning(false);
    if (total <= 1) return;

    if (activeIndex >= total) {
      setActiveIndex(activeIndex % total);
    } else if (activeIndex < 0) {
      setActiveIndex(((activeIndex % total) + total) % total);
    }
  };

  useEffect(() => {
    if (paused || userPaused || reducedMotion || total <= 1) return;
    const timer = window.setInterval(() => {
      goTo(activeIndex + 1);
    }, AUTOPLAY_MS);
    return () => window.clearInterval(timer);
  }, [activeIndex, goTo, paused, reducedMotion, total, userPaused]);

  // Touch and pointer swipe handlers
  const onPointerDown = (e: React.PointerEvent) => {
    if (total <= 1) return;
    pointerStartX.current = e.clientX;
    pointerDeltaX.current = 0;
    isDragAction.current = false;
    setPaused(true);
    setIsTransitioning(false);
  };

  const onPointerMove = (e: React.PointerEvent) => {
    if (pointerStartX.current === null) return;
    const delta = e.clientX - pointerStartX.current;
    pointerDeltaX.current = delta;
    if (Math.abs(delta) > 5) {
      isDragAction.current = true;
    }
    setDragOffset(delta);
  };

  const onPointerUp = () => {
    if (pointerStartX.current === null) return;
    const delta = pointerDeltaX.current;
    pointerStartX.current = null;
    setDragOffset(0);
    setPaused(false);

    if (Math.abs(delta) > 40) {
      if (delta < 0) {
        goTo(activeIndex + 1);
      } else {
        goTo(activeIndex - 1);
      }
    } else {
      setIsTransitioning(true);
    }
  };

  const onPointerCancel = () => {
    pointerStartX.current = null;
    setDragOffset(0);
    setPaused(false);
    setIsTransitioning(true);
  };

  const onKeyDown = (event: React.KeyboardEvent) => {
    if (event.key === "ArrowLeft") {
      event.preventDefault();
      goTo(activeIndex - 1);
    }
    if (event.key === "ArrowRight") {
      event.preventDefault();
      goTo(activeIndex + 1);
    }
  };

  if (!total) return null;

  // Active display index normalized 0..total-1
  const displayIndex = ((activeIndex % total) + total) % total;
  const virtualIndex = total > 1 ? cloneCount + activeIndex : activeIndex;

  return (
    <section
      aria-label="Featured campaigns"
      aria-roledescription="carousel"
      className="group/hero relative bg-background py-2 select-none overflow-hidden"
      onMouseEnter={() => setPaused(true)}
      onMouseLeave={() => setPaused(false)}
      onFocusCapture={() => setPaused(true)}
      onBlurCapture={(event) => {
        if (!event.currentTarget.contains(event.relatedTarget as Node | null)) setPaused(false);
      }}
      onKeyDown={onKeyDown}
    >
      <p className="sr-only" aria-live={paused || userPaused || reducedMotion ? "polite" : "off"} aria-atomic="true">
        Showing campaign {displayIndex + 1} of {total}.
      </p>

      <div
        ref={containerRef}
        className="hero-carousel-rail cursor-grab active:cursor-grabbing"
        onPointerDown={onPointerDown}
        onPointerMove={onPointerMove}
        onPointerUp={onPointerUp}
        onPointerCancel={onPointerCancel}
      >
        <div
          className="hero-carousel-track"
          style={{
            transform: `translate3d(calc(-${virtualIndex} * (var(--slide-width) + var(--slide-gap)) + ${dragOffset}px), 0, 0)`,
            transition:
              isTransitioning && !reducedMotion
                ? "transform 800ms cubic-bezier(0.25, 1, 0.5, 1)"
                : "none",
          }}
          onTransitionEnd={handleTransitionEnd}
        >
          {bufferSlides.map(({ slide, clone, key }, index) => (
            <Link
              key={key}
              href={slide.href}
              onClick={(e) => {
                if (isDragAction.current) {
                  e.preventDefault();
                  e.stopPropagation();
                }
              }}
              className="hero-carousel-slide group/slide relative isolate shrink-0 overflow-hidden rounded-md bg-muted focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink focus-visible:ring-offset-2"
              aria-label={`${slide.alt}. Open campaign.`}
              aria-hidden={clone || undefined}
              tabIndex={clone ? -1 : undefined}
              draggable={false}
            >
              <CampaignImage slide={slide} eager={!clone && index < cloneCount + visibleCount} />
            </Link>
          ))}
        </div>
      </div>

      {total > 1 && (
        <div className="pointer-events-none absolute inset-x-0 bottom-3 flex justify-center" aria-label="Carousel controls">
          <div className="pointer-events-auto flex max-w-[calc(100vw-1rem)] items-center overflow-x-auto rounded-full bg-black/25 p-0.5 backdrop-blur-sm">
            {reducedMotion ? (
              <span className="flex size-11 shrink-0 items-center justify-center rounded-full text-white" title="Autoplay disabled by reduced-motion preference">
                <Pause className="size-3.5" aria-hidden />
                <span className="sr-only">Carousel autoplay is disabled by your reduced-motion preference.</span>
              </span>
            ) : (
              <button
                type="button"
                onClick={() => setUserPaused((value) => !value)}
                aria-label={userPaused ? "Resume carousel autoplay" : "Pause carousel autoplay"}
                aria-pressed={userPaused}
                className="flex size-11 shrink-0 items-center justify-center rounded-full text-white focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-white"
              >
                {userPaused ? <Play className="size-3.5" aria-hidden /> : <Pause className="size-3.5" aria-hidden />}
              </button>
            )}
            {slides.map((slide, index) => (
              <button
                key={slide.id}
                type="button"
                onClick={() => goTo(index)}
                aria-label={`Show campaign ${index + 1}`}
                aria-pressed={displayIndex === index}
                className="flex size-11 shrink-0 items-center justify-center rounded-full focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-white"
              >
                <span className={`block size-1.5 rounded-full transition-colors duration-200 ${displayIndex === index ? "bg-white" : "bg-white/45 hover:bg-white/75"}`} />
              </button>
            ))}
          </div>
        </div>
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
          alt={slide.alt}
          loading={eager ? "eager" : "lazy"}
          fetchPriority={eager ? "high" : "auto"}
          draggable={false}
          className="size-full object-cover transition-transform duration-500 ease-out group-hover/slide:scale-[1.01] motion-reduce:transition-none motion-reduce:group-hover/slide:scale-100"
        />
      </picture>
    </div>
  );
}
