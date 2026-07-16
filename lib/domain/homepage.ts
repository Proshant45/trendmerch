export const HERO_SLIDE_STATUSES = ["active", "inactive"] as const
export type HeroSlideStatus = (typeof HERO_SLIDE_STATUSES)[number]

export type AdminHeroSlide = {
  id: string
  desktop_object_key?: string
  desktop_image_url?: string
  mobile_object_key?: string
  mobile_image_url?: string
  alt_text: string
  destination_url: string
  sort_order: number
  status: HeroSlideStatus
  created_at: string
  updated_at: string
}

export type HeroSlideInput = {
  desktop_object_key?: string
  desktop_image_url?: string
  mobile_object_key?: string
  mobile_image_url?: string
  alt_text: string
  destination_url: string
  sort_order: number
  status: HeroSlideStatus
}

export type HeroSlideUpdate = Partial<HeroSlideInput>

export const STOREFRONT_COLLECTION_STATUSES = ["draft", "active", "archived"] as const
export type StorefrontCollectionStatus = (typeof STOREFRONT_COLLECTION_STATUSES)[number]
export type HomepageSectionKind = "categories" | "new_arrivals" | "on_sale" | "trending_now" | "active_drop" | "fresh_formats" | "curated_collection"

export type HomepageSection = {
  id: string
  kind: HomepageSectionKind
  collection_id?: string
  title: string
  description: string
  action_label: string
  enabled: boolean
  sort_order: number
}

export type StorefrontCollectionProduct = {
  product_id: string
  sort_order: number
  product: import("@/lib/domain/catalog").Product
}

export type StorefrontCollection = {
  id: string
  name: string
  slug: string
  description: string
  status: StorefrontCollectionStatus
  starts_at?: string
  ends_at?: string
  created_at: string
  updated_at: string
  section_id?: string
  products: StorefrontCollectionProduct[]
}

export type StorefrontCollectionInput = Pick<StorefrontCollection, "name" | "slug" | "description" | "status" | "starts_at" | "ends_at">
