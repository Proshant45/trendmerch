/**
 * Hero carousel slide data.
 *
 * Discriminated by `type` so the storefront renders each slide with a layout
 * that fits its purpose: brand campaigns, promotions, and drop announcements.
 *
 * Today: mock seed. Tomorrow: read from the admin-managed slides endpoint
 * through `lib/api/*`. The discriminated union is the contract — the admin
 * panel writes records that match this shape, and the storefront renders
 * without knowing the source.
 */

export type HeroSlideTheme = "ink" | "cobalt" | "surface";

export type HeroSlide =
  | {
      id: string;
      type: "campaign";
      /** Single named kicker — not repeated across slides as grammar. */
      eyebrow?: string;
      title: string;
      body: string;
      ctaLabel?: string;
      ctaHref?: string;
      /** When absent, the slide renders as a CSS-led composition. */
      image?: string;
      /** Visual surface for the slide. Defaults to "surface". */
      theme?: HeroSlideTheme;
      /** Forwarded to the carousel's aria-live announcement. */
      ariaLabel?: string;
    }
  | {
      id: string;
      type: "promotion";
      eyebrow?: string;
      title: string;
      body: string;
      ctaLabel?: string;
      ctaHref?: string;
      image?: string;
      /** Small tag copy, e.g. "Eid collection" or "Limited time". */
      badge?: string;
      /** ISO date string; slides past this date should be filtered out by the API layer. */
      expiresAt?: string;
      theme?: HeroSlideTheme;
      ariaLabel?: string;
    }
  | {
      id: string;
      type: "drop_announcement";
      /** Pre-formatted kicker such as "Preorder · Drop 01". */
      eyebrow: string;
      title: string;
      body: string;
      /** Price in BDT. */
      price: number;
      fabric: string;
      fit: string;
      /** Human-readable close date, e.g. "Jul 17, 11:59 PM". */
      closeDate: string;
      /** Drop image — required on drop announcements. */
      image: string;
      /** Image alt text. */
      imageAlt: string;
      ctaLabel: string;
      ctaHref: string;
      ariaLabel?: string;
    };

export const heroSlides: HeroSlide[] = [
  {
    id: "slide_brand",
    type: "campaign",
    eyebrow: "TrendMerch",
    title: "Premium T-shirts. Ready stock in 24 hours, drops made to order.",
    body:
      "A dependable counter for heavyweight cotton tees. Order today and your ready stock ships the next business day — or join a preorder drop and we go to production the moment it closes.",
    ctaLabel: "Shop now",
    ctaHref: "#drop",
    theme: "ink",
    ariaLabel: "TrendMerch brand intro — premium T-shirts, ready stock in 24 hours, drops made to order.",
  },
  {
    id: "slide_drop01",
    type: "drop_announcement",
    eyebrow: "Preorder · Drop 01",
    title: "Reserve your size before the drop closes.",
    body:
      "240 GSM combed cotton in a streetwear-oversized fit. When the preorder closes, production starts immediately and your tee is delivered in 10–14 days.",
    price: 1200,
    fabric: "240 GSM combed cotton",
    fit: "Streetwear oversized",
    closeDate: "Closes in 4 days",
    image: "/images/neon_rickshaw_tee.jpg",
    imageAlt: "Neon Rickshaw tee — Drop 01 preorder",
    ctaLabel: "Shop the drop",
    ctaHref: "#drop",
    ariaLabel: "Drop 01 preorder is live — closes in 4 days, 240 GSM combed cotton, 1,200 BDT.",
  },
  {
    id: "slide_payment",
    type: "promotion",
    eyebrow: "Payment transparency",
    title: "Cash on delivery, bKash, and Nagad — no surprises at checkout.",
    body:
      "Manual payment verification during business hours. You receive a confirmation email the moment your payment clears, so you always know where your order stands.",
    ctaLabel: "See how payment works",
    ctaHref: "#payment",
    badge: "COD available",
    theme: "cobalt",
    ariaLabel: "Payment transparency — bKash, Nagad, and cash on delivery with manual verification.",
  },
];