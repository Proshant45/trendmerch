import { apiFetch } from "@/lib/api/client"
import {
  getPublicProductBySlug,
  toStorefrontProduct,
  toStorefrontVariant,
  type StorefrontProduct,
  type StorefrontVariant,
} from "@/lib/api/public-catalog"
import type { DropStatus, PaymentRule } from "@/lib/domain/drops"
import { campaignPurchasability } from "@/lib/domain/campaign-window"
import { poishaToTaka } from "@/lib/format/money"

type PublicDropVariant = {
  variant_id: string
  preorder_price: number
  required_advance: number
}

type PublicDropProduct = {
  product_id: string
  product_name: string
  product_slug: string
  sort_order: number
  featured: boolean
  variants: PublicDropVariant[]
}

type CurrentDropResponse = {
  id: string
  code: string
  name: string
  slug: string
  theme?: string
  description?: string
  status: DropStatus
  starts_at?: string | null
  closes_at?: string | null
  estimated_production_start?: string | null
  estimated_delivery_start?: string | null
  estimated_delivery_end?: string | null
  payment_rule: PaymentRule
  products: PublicDropProduct[]
}

export type StorefrontDropProduct = StorefrontProduct & {
  dropId: string
  productId: string
  paymentRule: PaymentRule
  variants: StorefrontVariant[]
}

export type StorefrontDrop = Omit<CurrentDropResponse, "products"> & {
  products: StorefrontDropProduct[]
}

const PLACEHOLDER_IMAGE = "/images/chaos_dhaka_tee.jpg"

async function loadStorefrontDrop(path: string): Promise<StorefrontDrop> {
  const drop = await apiFetch<CurrentDropResponse>(path)
  const products = await Promise.all(
    [...(drop.products ?? [])]
      .sort((a, b) => a.sort_order - b.sort_order)
      .map(async (dropProduct): Promise<StorefrontDropProduct> => {
        const catalogProduct = await getPublicProductBySlug(dropProduct.product_slug)
        const selectedTerms = new Map(
          (dropProduct.variants ?? []).map((variant) => [variant.variant_id, variant]),
        )
        const variants: StorefrontVariant[] = (catalogProduct.variants ?? [])
          .filter((variant) => selectedTerms.has(variant.id))
          .map((variant) => {
            const terms = selectedTerms.get(variant.id)!
            return {
              ...toStorefrontVariant(variant, catalogProduct.options),
              price: poishaToTaka(terms.preorder_price),
              availableStock: 1,
              requiredAdvance: poishaToTaka(terms.required_advance),
            }
          })
        const catalogStorefrontProduct = toStorefrontProduct(catalogProduct)
        const startingPrice = variants.reduce<number | null>(
          (minimum, variant) =>
            minimum === null ? variant.price : Math.min(minimum, variant.price),
          null,
        )

        return {
          id: catalogProduct.slug,
          dropId: drop.id,
          productId: dropProduct.product_id,
          paymentRule: drop.payment_rule,
          name: catalogProduct.name,
          price: startingPrice ?? poishaToTaka(catalogProduct.base_price),
          image: catalogStorefrontProduct.image ?? PLACEHOLDER_IMAGE,
          imageAlt: catalogStorefrontProduct.imageAlt,
          hoverImage: catalogStorefrontProduct.hoverImage,
          hoverImageAlt: catalogStorefrontProduct.hoverImageAlt,
          type: "preorder",
          offerKind: "drop_preorder",
          badgeText: `Preorder · ${drop.code}`,
          description: catalogProduct.description,
          category: drop.theme ?? "Drop",
          merchandiseType: catalogProduct.merchandise_type ?? "Merchandise",
          inspiration: catalogProduct.inspiration ?? drop.theme,
          specifications: catalogStorefrontProduct.specifications,
          variants,
          contentSections: catalogStorefrontProduct.contentSections,
        }
      }),
  )

  return { ...drop, products }
}

export function getCurrentStorefrontDrop() {
  return loadStorefrontDrop("/drops/current")
}

export async function hasActiveStorefrontDrop() {
  try {
    const drop = await apiFetch<Pick<CurrentDropResponse, "status" | "starts_at" | "closes_at">>("/drops/current")
    return campaignPurchasability(
      {
        status: drop.status,
        startsAt: drop.starts_at,
        closesAt: drop.closes_at,
      },
      new Date(),
    ).purchasable
  } catch {
    return false
  }
}

export function getStorefrontDropBySlug(slug: string) {
  return loadStorefrontDrop(`/drops/${encodeURIComponent(slug)}`)
}
