"use server"

import { revalidatePath } from "next/cache"
import { revalidateStorefrontDiscovery } from "@/lib/storefront/cache"
import * as z from "zod"

import { ApiError } from "@/lib/api/client"
import { createHeroImageUploadURL, createHeroSlide, updateHeroSlide, archiveHeroSlide } from "@/lib/api/homepage"
import { requireAdminToken } from "@/lib/auth/session"
import { HERO_SLIDE_STATUSES, type AdminHeroSlide } from "@/lib/domain/homepage"

type Result<T> = { ok: true; data: T } | { ok: false; message: string; status?: number }
const internalPath = z.string().trim().refine((value) => value === "" || (value.startsWith("/") && !value.startsWith("//") && !value.includes("\\")), "Use an internal path beginning with /.")
const heroSchema = z.object({
  desktop_object_key: z.string().trim().optional(), desktop_image_url: z.string().trim().optional(),
  mobile_object_key: z.string().trim().optional(), mobile_image_url: z.string().trim().optional(),
  alt_text: z.string().trim(), destination_url: internalPath,
  sort_order: z.number().int().min(0), status: z.enum(HERO_SLIDE_STATUSES),
}).refine((value) => value.status !== "active" || Boolean(value.desktop_object_key && value.desktop_image_url && value.alt_text && value.destination_url), { message: "Active slides need desktop artwork, image description, and destination." })

function failure(error: unknown, fallback: string): Result<never> {
  return error instanceof ApiError ? { ok: false, message: error.message, status: error.status } : { ok: false, message: fallback }
}

export async function requestHeroImageUploadURLAction(input: unknown) {
  const parsed = z.object({ filename: z.string().min(1), content_type: z.enum(["image/jpeg", "image/png", "image/webp", "image/gif"]), content_length: z.number().int().positive().max(5 * 1024 * 1024) }).safeParse(input)
  if (!parsed.success) return { ok: false as const, message: "Check the selected image file." }
  try { return { ok: true as const, data: await createHeroImageUploadURL(await requireAdminToken(), parsed.data) } }
  catch (error) { return failure(error, "Could not prepare hero image upload.") }
}

export async function createHeroSlideAction(input: unknown): Promise<Result<AdminHeroSlide>> {
  const parsed = heroSchema.safeParse(input)
  if (!parsed.success) return { ok: false, message: parsed.error.issues[0]?.message ?? "Check the slide details." }
  try {
    const slide = await createHeroSlide(await requireAdminToken(), parsed.data)
    revalidatePath("/"); revalidatePath("/admin/homepage"); revalidateStorefrontDiscovery()
    return { ok: true, data: slide }
  } catch (error) { return failure(error, "Could not create hero slide.") }
}

export async function updateHeroSlideAction(id: string, input: unknown): Promise<Result<AdminHeroSlide>> {
  const parsed = heroSchema.safeParse(input)
  if (!parsed.success) return { ok: false, message: parsed.error.issues[0]?.message ?? "Check the slide details." }
  try {
    const slide = await updateHeroSlide(await requireAdminToken(), id, parsed.data)
    revalidatePath("/"); revalidatePath("/admin/homepage"); revalidateStorefrontDiscovery()
    return { ok: true, data: slide }
  } catch (error) { return failure(error, "Could not update hero slide.") }
}

export async function archiveHeroSlideAction(id: string): Promise<Result<null>> {
  try {
    await archiveHeroSlide(await requireAdminToken(), id)
    revalidatePath("/"); revalidatePath("/admin/homepage"); revalidateStorefrontDiscovery()
    return { ok: true, data: null }
  } catch (error) { return failure(error, "Could not archive hero slide.") }
}
