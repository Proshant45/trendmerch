/**
 * Storefront hero records.
 *
 * This is the presentation contract the future admin-managed hero endpoint
 * should return. Campaign messaging belongs in the artwork itself, so the
 * storefront only needs responsive images, accessible text, and a destination.
 */
export type HeroSlide = {
  id: string;
  desktopImage: string;
  mobileImage?: string;
  alt: string;
  href: string;
  sortOrder: number;
  status: "active" | "inactive";
};

/**
 * Typed preview data until the backend exposes the admin-managed hero endpoint.
 * These product photographs intentionally exercise the carousel layout; admins
 * will replace them with campaign artwork through the same contract.
 */
export const previewHeroSlides: HeroSlide[] = [
  {
    id: "hero-neon-rickshaw",
    desktopImage: "/images/neon_rickshaw_tee.jpg",
    alt: "Neon Rickshaw graphic T-shirt campaign",
    href: "/shop",
    sortOrder: 1,
    status: "active",
  },
  {
    id: "hero-bengali-script",
    desktopImage: "/images/bengali_script_tee.jpg",
    alt: "Bengali script graphic T-shirt campaign",
    href: "/shop",
    sortOrder: 2,
    status: "active",
  },
  {
    id: "hero-cha-stall",
    desktopImage: "/images/cha_stall_tee.jpg",
    alt: "Bangladeshi tea stall graphic T-shirt campaign",
    href: "/shop",
    sortOrder: 3,
    status: "active",
  },
  {
    id: "hero-chaos-dhaka",
    desktopImage: "/images/chaos_dhaka_tee.jpg",
    alt: "Chaos Dhaka graphic T-shirt campaign",
    href: "/shop",
    sortOrder: 4,
    status: "active",
  },
  {
    id: "hero-rickshaw-back",
    desktopImage: "/images/neon_rickshaw_back.jpg",
    alt: "Neon Rickshaw back-print T-shirt campaign",
    href: "/drop",
    sortOrder: 5,
    status: "active",
  },
];
