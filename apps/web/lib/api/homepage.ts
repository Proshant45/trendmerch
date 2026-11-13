import { apiFetch } from "@/lib/api/client"
import type { CreateImageUploadURLInput, ImageUploadURLResponse } from "@/lib/api/catalog"
import type { AdminHeroSlide, HeroSlideInput, HeroSlideUpdate } from "@/lib/domain/homepage"
import type { HomepageSection, StorefrontCollection, StorefrontCollectionInput } from "@/lib/domain/homepage"
import type { PublicProduct } from "@/lib/api/public-catalog"
import type { PublicCategory } from "@/lib/api/public-catalog"
import type { PublicHeroSlide } from "@/lib/api/public-hero"

export function listAdminHeroSlides(token: string) {
  return apiFetch<AdminHeroSlide[]>("/admin/hero-slides", { token })
}

export function createHeroImageUploadURL(token: string, input: CreateImageUploadURLInput) {
  return apiFetch<ImageUploadURLResponse>("/admin/hero-slides/images/upload-url", {
    method: "POST", token, body: JSON.stringify(input),
  })
}

export function createHeroSlide(token: string, input: HeroSlideInput) {
  return apiFetch<AdminHeroSlide>("/admin/hero-slides", { method: "POST", token, body: JSON.stringify(input) })
}

export function updateHeroSlide(token: string, id: string, input: HeroSlideUpdate) {
  return apiFetch<AdminHeroSlide>(`/admin/hero-slides/${id}`, { method: "PUT", token, body: JSON.stringify(input) })
}

export function archiveHeroSlide(token: string, id: string) {
  return apiFetch<void>(`/admin/hero-slides/${id}`, { method: "DELETE", token })
}

export function listStorefrontCollections(token: string) { return apiFetch<StorefrontCollection[]>("/admin/storefront-collections", { token }) }
export function createStorefrontCollection(token: string, input: StorefrontCollectionInput) { return apiFetch<StorefrontCollection>("/admin/storefront-collections", { method: "POST", token, body: JSON.stringify(input) }) }
export function updateStorefrontCollection(token: string, id: string, input: StorefrontCollectionInput) { return apiFetch<StorefrontCollection>(`/admin/storefront-collections/${id}`, { method: "PUT", token, body: JSON.stringify(input) }) }
export function archiveStorefrontCollection(token: string, id: string) { return apiFetch<void>(`/admin/storefront-collections/${id}`, { method: "DELETE", token }) }
export function replaceStorefrontCollectionProducts(token: string, id: string, productIds: string[]) { return apiFetch<StorefrontCollection>(`/admin/storefront-collections/${id}/products`, { method: "PUT", token, body: JSON.stringify({ products: productIds.map((product_id, sort_order) => ({ product_id, sort_order })) }) }) }
export function listHomepageSections(token: string) { return apiFetch<HomepageSection[]>("/admin/homepage/sections", { token }) }
export function updateHomepageSection(token: string, id: string, input: Pick<HomepageSection, "title" | "description" | "action_label" | "enabled">) { return apiFetch<HomepageSection>(`/admin/homepage/sections/${id}`, { method: "PUT", token, body: JSON.stringify(input) }) }
export function reorderHomepageSections(token: string, sectionIds: string[]) { return apiFetch<HomepageSection[]>("/admin/homepage/sections/order", { method: "PUT", token, body: JSON.stringify({ section_ids: sectionIds }) }) }

export type PublicStorefrontCollection = { id: string; name: string; slug: string; description: string; products: PublicProduct[] }
export type PublicHomepageSection = Pick<HomepageSection, "id" | "kind" | "title" | "description" | "action_label" | "sort_order"> & { collection?: PublicStorefrontCollection; products?: PublicProduct[] }
export type PublicHomepage = { hero_slides: PublicHeroSlide[]; categories: PublicCategory[]; sections: PublicHomepageSection[] }
export function getPublicHomepage(init: RequestInit = {}) { return apiFetch<PublicHomepage>("/homepage", init) }
export function getPublicStorefrontCollection(slug: string) { return apiFetch<PublicStorefrontCollection>(`/collections/${encodeURIComponent(slug)}`) }
