import { apiFetch } from "@/lib/api/client";

/** Public response written by the admin hero manager. */
export type PublicHeroSlide = {
  id: string;
  desktop_image_url: string;
  mobile_image_url?: string | null;
  alt_text: string;
  destination_url: string;
  sort_order: number;
  status: "active" | "inactive";
};

export function listPublicHeroSlides(init: RequestInit = {}) {
  return apiFetch<PublicHeroSlide[]>("/hero-slides", init);
}
