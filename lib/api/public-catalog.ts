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
}

export type PublicAvailabilitySummary = {
  available: boolean
  available_stock_total: number
  variant_count: number
  available_variant_count: number
}

export type PublicVariant = {
  id: string
  size: string
  color_name: string
  color_hex?: string
  tshirt_type: string
  resolved_price: number
  available_stock: number
}

export type PublicProductImage = {
  url: string
  alt_text?: string
  image_type: string
  sort_order: number
  is_primary: boolean
}

export type PublicProduct = {
  name: string
  slug: string
  description?: string
  base_price: number
  is_featured: boolean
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

export async function listPublicCategories() {
  return apiFetch<PublicCategory[]>("/categories")
}

export async function listPublicProducts(filters: PublicProductFilters = {}) {
  return apiFetch<PublicProductListResponse>("/products", {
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
  size: string
  colorName: string
  colorHex?: string
  tshirtType: string
  price: number
  availableStock: number
  requiredAdvance?: number
}

// The storefront `Product` shape plus the variants needed to resolve a concrete
// variant_id (and its price/stock) at add-to-cart time.
export type StorefrontProduct = Product & {
  variants: StorefrontVariant[]
}

function toStorefrontVariant(variant: PublicVariant): StorefrontVariant {
  return {
    id: variant.id,
    size: variant.size,
    colorName: variant.color_name,
    colorHex: variant.color_hex,
    tshirtType: variant.tshirt_type,
    price: poishaToTaka(variant.resolved_price),
    availableStock: variant.available_stock,
  }
}

/**
 * Returns product images sorted so the primary image comes first, then by
 * sort_order. Used for both the card and the detail gallery.
 */
export function orderedImageUrls(product: PublicProduct): string[] {
  const images = [...(product.images ?? [])].sort((a, b) => {
    if (a.is_primary !== b.is_primary) {
      return a.is_primary ? -1 : 1
    }
    return a.sort_order - b.sort_order
  })

  return images.map((image) => image.url)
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
  const images = orderedImageUrls(product)
  const variants = (product.variants ?? []).map(toStorefrontVariant)

  // Prefer the cheapest variant price so the card/list price reflects what is
  // actually buyable; fall back to base_price when variants are absent.
  const minVariantPrice = variants.reduce<number | null>((min, variant) => {
    if (min === null) return variant.price
    return Math.min(min, variant.price)
  }, null)

  return {
    id: product.slug,
    name: product.name,
    price: minVariantPrice ?? poishaToTaka(product.base_price),
    image: images[0] ?? PLACEHOLDER_IMAGE,
    hoverImage: images[1],
    type: "ready_stock",
    badgeText: publicBadge(product),
    description: product.description,
    category: "",
    variants,
  }
}
