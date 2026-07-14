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
