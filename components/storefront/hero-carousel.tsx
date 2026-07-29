"use client";

import { getImageProps } from "next/image";
import Link from "next/link";
import { Pause, Play } from "lucide-react";
import { useCallback, useEffect, useRef, useState } from "react";

import type { HeroSlide } from "@/lib/hero-slides";

const AUTOPLAY_MS = 6000;

export default function HeroCarousel({ slides }: { slides: HeroSlide[] }) {
  const [activeIndex, setActiveIndex] = useState(0);
  const [visibleCount, setVisibleCount] = useState(1);
  const [paused, setPaused] = useState(false);
  const [userPaused, setUserPaused] = useState(false);
  const [reducedMotion, setReducedMotion] = useState(false);
  const railRef = useRef<HTMLDivElement>(null);
  const frameRefs = useRef<Array<HTMLElement | null>>([]);
  const scrollFrame = useRef<number | null>(null);
  const scrollEndTimer = useRef<number | null>(null);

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

  const cloneCount = Math.min(visibleCount, slides.length);
  const renderedSlides = [
    ...slides.slice(-cloneCount).map((slide) => ({ slide, clone: true, key: `before-${slide.id}` })),
    ...slides.map((slide) => ({ slide, clone: false, key: slide.id })),
    ...slides.slice(0, cloneCount).map((slide) => ({ slide, clone: true, key: `after-${slide.id}` })),
  ];

  const scrollToFrame = useCallback((renderedIndex: number, behavior: ScrollBehavior) => {
    const rail = railRef.current;
    const frame = frameRefs.current[renderedIndex];
    if (!rail || !frame) return;
    const left = frame.getBoundingClientRect().left - rail.getBoundingClientRect().left + rail.scrollLeft;
    rail.scrollTo({ left, behavior });
  }, []);

  useEffect(() => {
    const frame = window.requestAnimationFrame(() => {
      scrollToFrame(cloneCount, "auto");
    });
    return () => window.cancelAnimationFrame(frame);
  }, [cloneCount, scrollToFrame, slides.length]);

  const goTo = useCallback(
    (index: number) => {
      if (!slides.length) return;
      const nextIndex = ((index % slides.length) + slides.length) % slides.length;
      setActiveIndex(nextIndex);
      const renderedIndex = index < 0
        ? cloneCount - 1
        : index >= slides.length
          ? cloneCount + slides.length
          : cloneCount + nextIndex;
      scrollToFrame(renderedIndex, reducedMotion ? "auto" : "smooth");
    },
    [cloneCount, reducedMotion, scrollToFrame, slides.length],
  );

  useEffect(() => {
    if (paused || userPaused || reducedMotion || slides.length <= 1) return;
    const timer = window.setInterval(() => goTo(activeIndex + 1), AUTOPLAY_MS);
    return () => window.clearInterval(timer);
  }, [activeIndex, goTo, paused, reducedMotion, slides.length, userPaused]);

  const recenterClonedSlide = useCallback((renderedIndex: number) => {
    if (renderedIndex < cloneCount || renderedIndex >= cloneCount + slides.length) {
      const logicalIndex = ((renderedIndex - cloneCount) % slides.length + slides.length) % slides.length;
      scrollToFrame(cloneCount + logicalIndex, "auto");
    }
  }, [cloneCount, scrollToFrame, slides.length]);

  const updateActiveSlide = () => {
    if (scrollFrame.current !== null) return;
    scrollFrame.current = window.requestAnimationFrame(() => {
      scrollFrame.current = null;
      const rail = railRef.current;
      if (!rail) return;
      const railLeft = rail.getBoundingClientRect().left;
      let closestIndex = cloneCount;
      let closestDistance = Number.POSITIVE_INFINITY;

      frameRefs.current.forEach((frame, index) => {
        if (!frame) return;
        const distance = Math.abs(frame.getBoundingClientRect().left - railLeft);
        if (distance < closestDistance) {
          closestDistance = distance;
          closestIndex = index;
        }
      });
      const logicalIndex = ((closestIndex - cloneCount) % slides.length + slides.length) % slides.length;
      setActiveIndex(logicalIndex);
      if (scrollEndTimer.current !== null) window.clearTimeout(scrollEndTimer.current);
      scrollEndTimer.current = window.setTimeout(() => recenterClonedSlide(closestIndex), 180);
    });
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

  if (!slides.length) return null;

  return (
    <section
      aria-label="Featured campaigns"
      aria-roledescription="carousel"
      className="group/hero relative bg-background py-2"
      onMouseEnter={() => setPaused(true)}
      onMouseLeave={() => setPaused(false)}
      onFocusCapture={() => setPaused(true)}
      onBlurCapture={(event) => {
        if (!event.currentTarget.contains(event.relatedTarget as Node | null)) setPaused(false);
      }}
      onKeyDown={onKeyDown}
    >
      <p className="sr-only" aria-live={paused || userPaused || reducedMotion ? "polite" : "off"} aria-atomic="true">
        Showing campaign {activeIndex + 1} of {slides.length}.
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
            goTo(slides.length - 1);
          }
        }}
      >
        {renderedSlides.map(({ slide, clone, key }, index) => (
          <Link
            key={key}
            href={slide.href}
            ref={(node) => {
              frameRefs.current[index] = node;
            }}
            className="hero-carousel-slide group/slide relative isolate shrink-0 snap-start overflow-hidden rounded-md bg-muted focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink focus-visible:ring-offset-2"
            aria-label={`${slide.alt}. Open campaign.`}
            aria-hidden={clone || undefined}
            tabIndex={clone ? -1 : undefined}
          >
            <CampaignImage slide={slide} eager={!clone && index < cloneCount + visibleCount} />
          </Link>
        ))}
      </div>

      {slides.length > 1 && (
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
                  aria-pressed={activeIndex === index}
                  className="flex size-11 shrink-0 items-center justify-center rounded-full focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-white"
                >
                  <span className={`block size-1.5 rounded-full transition-colors duration-200 ${activeIndex === index ? "bg-white" : "bg-white/45 hover:bg-white/75"}`} />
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
          className="size-full object-cover transition-transform duration-500 ease-out group-hover/slide:scale-[1.01] motion-reduce:transition-none motion-reduce:group-hover/slide:scale-100"
        />
      </picture>
    </div>
  );
}
