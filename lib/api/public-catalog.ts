import { apiFetch } from "@/lib/api/client"
import type { Product } from "@/lib/mock-data"
import { poishaToTaka } from "@/lib/format/money"

// --- Public catalog contracts (mirror backend PublicProduct* responses) ---

export type PublicCategory = {
  id: string
  parent_category_id?: string | null
  name: string
  slug: string
  description?: string
  sort_order: number
  status: string
  image_url?: string
  image_alt_text?: string
}

export type PublicAvailabilitySummary = {
  available: boolean
  available_stock_total: number
  variant_count: number
  available_variant_count: number
}

export type PublicVariant = {
  id: string
  sku?: string
  combination_key?: string
  resolved_price: number
  offer: PublicProductOffer
  available_stock: number
  option_values?: PublicOptionValue[]
}

export type PublicProductOffer = {
  price: number
  compare_at_price?: number
  on_sale: boolean
  discount_amount: number
  discount_percentage: number
  sale_label?: string
  sale_ends_at?: string
}

export type PublicProductContentSection = { id: string; section_type: string; title: string; body: string; sort_order: number }
export type PublicProductSpecification = { id: string; label: string; value: string; sort_order: number }

export type PublicOptionValue = {
  id: string
  product_option_id: string
  label: string
  option_name?: string
  presentation_type?: "text" | "color" | "image"
  swatch_hex?: string
  image_url?: string
  sort_order?: number
}

export type PublicProductOption = {
  id: string
  name: string
  presentation_type: "text" | "color" | "image"
  sort_order: number
  values?: PublicOptionValue[]
}

export type PublicProductImage = {
  url: string
  alt_text?: string
  image_type: string
  sort_order: number
  is_primary: boolean
}

export type PublicProductCategoryLink = {
  id?: string
  name: string
  slug: string
}

export type PublicProduct = {
  name: string
  slug: string
  product_code?: string
  description?: string
  short_description?: string
  long_description?: string
  content_sections?: PublicProductContentSection[]
  specifications?: PublicProductSpecification[]
  base_price: number
  is_featured: boolean
  selling_mode: "ready_stock" | "preorder" | "unavailable"
  /** Optional future merchandising dimensions, independent from category and fulfilment mode. */
  merchandise_type?: string
  inspiration?: string
  category?: PublicProductCategoryLink & {
    ancestors?: PublicProductCategoryLink[]
  }
  /** Kept optional so storefront deployments remain compatible during API rollouts. */
  options?: PublicProductOption[]
  availability: PublicAvailabilitySummary
  variants?: PublicVariant[]
  images?: PublicProductImage[]
}

export type PublicProductListResponse = {
  total: number
  page: number
  limit: number
  data: PublicProduct[]
}

export const PUBLIC_PRODUCT_SORTS = [
  "newest",
  "name_asc",
  "name_desc",
  "price_asc",
  "price_desc",
  "relevance",
] as const
export type PublicProductSort = (typeof PUBLIC_PRODUCT_SORTS)[number]

export type PublicProductFilters = {
  category_slug?: string
  featured?: boolean
  search?: string
  sort?: PublicProductSort
  page?: number
  limit?: number
  selling_mode?: "ready_stock"
}

export async function listPublicCategories(init: RequestInit = {}) {
  return apiFetch<PublicCategory[]>("/categories", init)
}

export async function listPublicProducts(filters: PublicProductFilters = {}, init: RequestInit = {}) {
  return apiFetch<PublicProductListResponse>("/products", {
    ...init,
    query: {
      category_slug: filters.category_slug,
      featured: filters.featured ? "true" : undefined,
      search: filters.search,
      sort: filters.sort,
      page: filters.page ? String(filters.page) : undefined,
      limit: filters.limit ? String(filters.limit) : undefined,
      selling_mode: filters.selling_mode,
    },
  })
}

export async function getPublicProductBySlug(slug: string) {
  return apiFetch<PublicProduct>(`/products/${slug}`)
}

// --- Mapping to the storefront presentation shape ---

const PLACEHOLDER_IMAGE = "/images/chaos_dhaka_tee.jpg"

// Flattened variant the storefront components consume (size/color/price/stock).
export type StorefrontVariant = {
  id: string
  sku?: string
  label: string
  options: StorefrontOptionValue[]
  price: number
  compareAtPrice?: number
  onSale: boolean
  saleLabel?: string
  discountPercentage?: number
  saleEndsAt?: string
  availableStock: number
  requiredAdvance?: number
}

export type StorefrontOptionValue = {
  id: string
  optionId: string
  name: string
  label: string
  presentation: "text" | "color" | "image"
  swatchHex?: string
  imageUrl?: string
}

// The storefront `Product` shape plus the variants needed to resolve a concrete
// variant_id (and its price/stock) at add-to-cart time.
export type StorefrontProduct = Product & {
  offerKind: "ready_stock" | "drop_preorder" | "preorder_context_required" | "unavailable"
  variants: StorefrontVariant[]
  contentSections: PublicProductContentSection[]
  imageAlt?: string
  hoverImageAlt?: string
}

export function toStorefrontVariant(
  variant: PublicVariant,
  productOptions: PublicProductOption[] = [],
): StorefrontVariant {
  const options = normalizeVariantOptions(variant, productOptions)
  return {
    id: variant.id,
    sku: variant.sku,
    label: options.map((option) => option.label).join(" / ") || variant.sku || "Default",
    options,
    price: poishaToTaka(variant.offer?.price ?? variant.resolved_price),
    compareAtPrice: variant.offer?.compare_at_price === undefined ? undefined : poishaToTaka(variant.offer.compare_at_price),
    onSale: variant.offer?.on_sale ?? false,
    saleLabel: variant.offer?.sale_label,
    discountPercentage: variant.offer?.discount_percentage,
    saleEndsAt: variant.offer?.sale_ends_at,
    availableStock: variant.available_stock,
  }
}

function normalizeVariantOptions(
  variant: PublicVariant,
  productOptions: PublicProductOption[],
): StorefrontOptionValue[] {
  const optionDefinitions = new Map(productOptions.map((option) => [option.id, option]))
  if (variant.option_values?.length) {
    return [...variant.option_values]
      .sort((a, b) => (a.sort_order ?? 0) - (b.sort_order ?? 0))
      .map((value) => {
        const definition = optionDefinitions.get(value.product_option_id)
        return {
        id: value.id,
        optionId: value.product_option_id,
        name: definition?.name ?? value.option_name ?? "Option",
        label: value.label,
        presentation: definition?.presentation_type ?? value.presentation_type ?? (value.swatch_hex ? "color" : value.image_url ? "image" : "text"),
        swatchHex: value.swatch_hex,
        imageUrl: value.image_url,
        }
      })
  }

  return []
}

/**
 * Returns product images sorted so the primary image comes first, then by
 * sort_order. Used for both the card and the detail gallery.
 */
export function orderedImageUrls(product: PublicProduct): string[] {
  return orderedProductImages(product).map((image) => image.url)
}

export function orderedProductImages(product: PublicProduct): PublicProductImage[] {
  return [...(product.images ?? [])].sort((a, b) => {
    if (a.is_primary !== b.is_primary) {
      return a.is_primary ? -1 : 1
    }
    return a.sort_order - b.sort_order
  })
}

function publicBadge(product: PublicProduct): string {
  if (!product.availability.available) {
    return "Sold Out"
  }
  if (product.is_featured) {
    return "Best Seller"
  }
  return "Ready Stock"
}

/**
 * Adapts a public API product into the `Product` shape the storefront
 * components (ProductCard, detail page) already consume. Public products are
 * ready-stock; drops are handled separately.
 */
export function toStorefrontProduct(product: PublicProduct): StorefrontProduct {
  const images = orderedProductImages(product)
  const variants = (product.variants ?? []).map((variant) =>
    toStorefrontVariant(variant, product.options),
  )

  // Prefer the cheapest variant price so the card/list price reflects what is
  // actually buyable; fall back to base_price when variants are absent.
  const minVariantPrice = variants.reduce<number | null>((min, variant) => {
    if (min === null) return variant.price
    return Math.min(min, variant.price)
  }, null)
  const promotedOffer = variants.filter((variant) => variant.onSale).sort((a, b) => a.price - b.price)[0]

  const specifications = Object.fromEntries(
    [...(product.specifications ?? [])]
      .sort((a, b) => a.sort_order - b.sort_order)
      .map((specification) => [specification.label, specification.value]),
  )

  return {
    id: product.slug,
    name: product.name,
    price: minVariantPrice ?? poishaToTaka(product.base_price),
    image: images[0]?.url ?? PLACEHOLDER_IMAGE,
    imageAlt: images[0]?.alt_text,
    hoverImage: images[1]?.url,
    hoverImageAlt: images[1]?.alt_text,
    type: "ready_stock",
    offerKind:
      product.selling_mode === "ready_stock"
        ? "ready_stock"
        : product.selling_mode === "preorder"
          ? "preorder_context_required"
          : "unavailable",
    badgeText: promotedOffer?.saleLabel || (promotedOffer ? `${promotedOffer.discountPercentage}% off` : publicBadge(product)),
    description: product.short_description ?? product.description,
    category: product.category?.name ?? "",
    merchandiseType: product.merchandise_type ?? "Merchandise",
    inspiration: product.inspiration,
    specifications,
    variants,
    contentSections: [...(product.content_sections ?? [])].sort((a, b) => a.sort_order - b.sort_order),
  }
}
