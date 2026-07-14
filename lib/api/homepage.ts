import { apiFetch } from "@/lib/api/client"
import type { CreateImageUploadURLInput, ImageUploadURLResponse } from "@/lib/api/catalog"
import type { AdminHeroSlide, HeroSlideInput, HeroSlideUpdate } from "@/lib/domain/homepage"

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
