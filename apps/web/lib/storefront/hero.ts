import { listPublicHeroSlides } from "@/lib/api/public-hero";
import { previewHeroSlides, type HeroSlide } from "@/lib/hero-slides";

/**
 * Keeps the storefront independent of whether hero records currently come
 * from typed preview data or the future admin-managed backend endpoint.
 */
export async function getStorefrontHeroSlides(init: RequestInit = {}): Promise<HeroSlide[]> {
  try {
    const slides = await listPublicHeroSlides(init);
    return toStorefrontHeroSlides(slides);
  } catch {
    return process.env.NODE_ENV === "production" ? [] : previewHeroSlides;
  }
}

export function toStorefrontHeroSlides(slides: Awaited<ReturnType<typeof listPublicHeroSlides>>): HeroSlide[] {
  return slides
    .filter((slide) => slide.status === "active")
    .sort((a, b) => a.sort_order - b.sort_order)
    .map((slide) => ({
      id: slide.id,
      desktopImage: slide.desktop_image_url,
      mobileImage: slide.mobile_image_url ?? undefined,
      alt: slide.alt_text,
      href: slide.destination_url,
      sortOrder: slide.sort_order,
      status: slide.status,
    }));
}
