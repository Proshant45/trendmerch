"use server"

import { revalidatePath } from "next/cache"
import * as z from "zod"

import { ApiError } from "@/lib/api/client"
import { archiveStorefrontCollection, createStorefrontCollection, reorderHomepageSections, replaceStorefrontCollectionProducts, updateHomepageSection, updateStorefrontCollection } from "@/lib/api/homepage"
import { requireAdminToken } from "@/lib/auth/session"
import { revalidateStorefrontDiscovery } from "@/lib/storefront/cache"

type Result<T> = { ok: true; data: T } | { ok: false; message: string }
const optionalDate = z.string().trim().optional().transform((value) => value || undefined).refine((value) => !value || !Number.isNaN(Date.parse(value)), "Use a valid date and time.")
const collectionSchema = z.object({ name: z.string().trim().min(1), slug: z.string().trim().regex(/^[a-z0-9]+(?:-[a-z0-9]+)*$/, "Use a lowercase URL slug."), description: z.string().trim(), status: z.enum(["draft", "active", "archived"]), starts_at: optionalDate, ends_at: optionalDate }).refine((value) => !value.starts_at || !value.ends_at || Date.parse(value.ends_at) > Date.parse(value.starts_at), { message: "End time must be after start time." })
const sectionSchema = z.object({ title: z.string().trim().min(1), description: z.string().trim(), action_label: z.string().trim(), enabled: z.boolean() })

function fail(error: unknown, fallback: string): Result<never> { return { ok: false, message: error instanceof ApiError ? error.message : fallback } }
function refresh() { revalidatePath("/"); revalidatePath("/admin/homepage"); revalidateStorefrontDiscovery({ seo: true }) }

export async function createStorefrontCollectionAction(input: unknown) {
  const parsed = collectionSchema.safeParse(input); if (!parsed.success) return { ok: false as const, message: parsed.error.issues[0]?.message ?? "Check the collection." }
  try { const data = await createStorefrontCollection(await requireAdminToken(), parsed.data); refresh(); return { ok: true as const, data } } catch (error) { return fail(error, "Could not create collection.") }
}
export async function updateStorefrontCollectionAction(id: string, input: unknown) {
  const parsed = collectionSchema.safeParse(input); if (!parsed.success) return { ok: false as const, message: parsed.error.issues[0]?.message ?? "Check the collection." }
  try { const data = await updateStorefrontCollection(await requireAdminToken(), id, parsed.data); refresh(); revalidatePath(`/collections/${data.slug}`); return { ok: true as const, data } } catch (error) { return fail(error, "Could not update collection.") }
}
export async function replaceStorefrontCollectionProductsAction(id: string, productIds: string[]) {
  const parsed = z.array(z.string().uuid()).max(100).refine((values) => new Set(values).size === values.length, "Choose each product once.").safeParse(productIds)
  if (!parsed.success) return { ok: false as const, message: parsed.error.issues[0]?.message ?? "Check the products." }
  try { const data = await replaceStorefrontCollectionProducts(await requireAdminToken(), id, parsed.data); refresh(); return { ok: true as const, data } } catch (error) { return fail(error, "Could not update collection products.") }
}
export async function archiveStorefrontCollectionAction(id: string) { try { await archiveStorefrontCollection(await requireAdminToken(), id); refresh(); return { ok: true as const, data: null } } catch (error) { return fail(error, "Could not archive collection.") } }
export async function updateHomepageSectionAction(id: string, input: unknown) { const parsed = sectionSchema.safeParse(input); if (!parsed.success) return { ok: false as const, message: parsed.error.issues[0]?.message ?? "Check the section." }; try { const data = await updateHomepageSection(await requireAdminToken(), id, parsed.data); refresh(); return { ok: true as const, data } } catch (error) { return fail(error, "Could not update section.") } }
export async function reorderHomepageSectionsAction(ids: string[]) { const parsed = z.array(z.string().uuid()).min(1).refine((values) => new Set(values).size === values.length).safeParse(ids); if (!parsed.success) return { ok: false as const, message: "Section order is invalid." }; try { const data = await reorderHomepageSections(await requireAdminToken(), parsed.data); refresh(); return { ok: true as const, data } } catch (error) { return fail(error, "Could not reorder sections.") } }
