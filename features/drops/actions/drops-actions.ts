"use server"

import { revalidatePath } from "next/cache"
import { redirect } from "next/navigation"
import * as z from "zod"

import { ApiError } from "@/lib/api/client"
import {
  createDrop,
  updateDrop,
  updateDropStatus,
  addDropProduct,
  updateDropProduct,
  removeDropProduct,
} from "@/lib/api/drops"
import { requireAdminToken } from "@/lib/auth/session"
import { DROP_STATUSES, PAYMENT_RULES } from "@/lib/domain/drops"
import type { DropsFormState } from "@/features/drops/drops-form-state"

// --- Schemas ---

const createDropSchema = z.object({
  name: z.string().trim().min(1, "Name is required."),
  code: z.string().trim().optional(),
  slug: z.string().trim().optional(),
  theme: z.string().trim().optional(),
  description: z.string().trim().optional(),
  starts_at: z.string().trim().optional(),
  closes_at: z.string().trim().optional(),
  payment_rule: z.enum(PAYMENT_RULES).optional(),
  advance_amount_bdt: z.preprocess(
    (val) => (val === "" || val === null || val === undefined ? undefined : Number(val)),
    z.number().int().min(0, "Advance amount must be non-negative.").optional(),
  ),
  minimum_order_threshold: z.preprocess(
    (val) => (val === "" || val === null || val === undefined ? undefined : Number(val)),
    z.number().int().min(1, "Minimum order threshold must be at least 1.").optional(),
  ),
  social_post_url: z.string().trim().optional(),
})

const updateDropSchema = z.object({
  name: z.string().trim().min(1, "Name is required.").optional(),
  slug: z.string().trim().optional(),
  theme: z.string().trim().optional(),
  description: z.string().trim().optional(),
  starts_at: z.string().trim().optional(),
  closes_at: z.string().trim().optional(),
  payment_rule: z.enum(PAYMENT_RULES).optional(),
  advance_amount_bdt: z.preprocess(
    (val) => (val === "" || val === null || val === undefined ? undefined : Number(val)),
    z.number().int().min(0, "Advance amount must be non-negative.").optional(),
  ),
  minimum_order_threshold: z.preprocess(
    (val) => (val === "" || val === null || val === undefined ? undefined : Number(val)),
    z.number().int().min(1, "Minimum order threshold must be at least 1.").optional(),
  ),
  social_post_url: z.string().trim().optional(),
})

// --- Helpers ---

function apiMessage(error: unknown, fallback: string) {
  if (error instanceof ApiError) {
    return error.message
  }
  return fallback
}

function toISOOrUndefined(value: string | undefined) {
  if (!value) return undefined
  try {
    return new Date(value).toISOString()
  } catch {
    return undefined
  }
}

// --- Drop Actions ---

export async function createDropAction(
  _state: DropsFormState,
  formData: FormData,
): Promise<DropsFormState> {
  const parsed = createDropSchema.safeParse({
    name: formData.get("name"),
    code: formData.get("code"),
    slug: formData.get("slug"),
    theme: formData.get("theme"),
    description: formData.get("description"),
    starts_at: formData.get("starts_at"),
    closes_at: formData.get("closes_at"),
    payment_rule: formData.get("payment_rule") || undefined,
    advance_amount_bdt: formData.get("advance_amount_bdt"),
    minimum_order_threshold: formData.get("minimum_order_threshold"),
    social_post_url: formData.get("social_post_url"),
  })

  if (!parsed.success) {
    return {
      message: "Check the highlighted fields.",
      fieldErrors: parsed.error.flatten().fieldErrors as Record<string, string[]>,
    }
  }

  const token = await requireAdminToken()
  let dropId: string

  try {
    const drop = await createDrop(token, {
      ...parsed.data,
      starts_at: toISOOrUndefined(parsed.data.starts_at),
      closes_at: toISOOrUndefined(parsed.data.closes_at),
    })
    dropId = drop.id
  } catch (error) {
    return {
      message: apiMessage(error, "Could not create drop."),
    }
  }

  revalidatePath("/admin/drops")
  redirect(`/admin/drops/${dropId}`)
}

export async function updateDropAction(
  dropId: string,
  _state: DropsFormState,
  formData: FormData,
): Promise<DropsFormState> {
  const parsed = updateDropSchema.safeParse({
    name: formData.get("name"),
    slug: formData.get("slug"),
    theme: formData.get("theme"),
    description: formData.get("description"),
    starts_at: formData.get("starts_at"),
    closes_at: formData.get("closes_at"),
    payment_rule: formData.get("payment_rule") || undefined,
    advance_amount_bdt: formData.get("advance_amount_bdt"),
    minimum_order_threshold: formData.get("minimum_order_threshold"),
    social_post_url: formData.get("social_post_url"),
  })

  if (!parsed.success) {
    return {
      message: "Check the highlighted fields.",
      fieldErrors: parsed.error.flatten().fieldErrors as Record<string, string[]>,
    }
  }

  const token = await requireAdminToken()

  try {
    await updateDrop(token, dropId, {
      ...parsed.data,
      starts_at: toISOOrUndefined(parsed.data.starts_at),
      closes_at: toISOOrUndefined(parsed.data.closes_at),
    })
  } catch (error) {
    return {
      message: apiMessage(error, "Could not update drop."),
    }
  }

  revalidatePath("/admin/drops")
  revalidatePath(`/admin/drops/${dropId}`)
  return {
    message: "Drop updated successfully.",
    ok: true,
  }
}

export async function updateDropStatusAction(
  dropId: string,
  status: string,
): Promise<{ ok: boolean; message: string }> {
  if (!DROP_STATUSES.includes(status as (typeof DROP_STATUSES)[number])) {
    return { ok: false, message: "Invalid status." }
  }

  const token = await requireAdminToken()

  try {
    await updateDropStatus(token, dropId, status)
  } catch (error) {
    return { ok: false, message: apiMessage(error, "Could not update status.") }
  }

  revalidatePath("/admin/drops")
  revalidatePath(`/admin/drops/${dropId}`)
  return { ok: true, message: `Status updated to ${status}.` }
}

export async function addDropProductAction(
  dropId: string,
  productId: string,
  dropPriceBdt?: number,
): Promise<{ ok: boolean; message: string }> {
  const token = await requireAdminToken()

  try {
    await addDropProduct(token, dropId, {
      product_id: productId,
      drop_price_bdt: dropPriceBdt,
    })
  } catch (error) {
    return {
      ok: false,
      message: apiMessage(error, "Could not add product to drop."),
    }
  }

  revalidatePath(`/admin/drops/${dropId}`)
  return { ok: true, message: "Product added to drop." }
}

export async function updateDropProductAction(
  dropProductId: string,
  dropId: string,
  input: { sort_order?: number; featured?: boolean; drop_price_bdt?: number | null },
): Promise<{ ok: boolean; message: string }> {
  const token = await requireAdminToken()

  try {
    await updateDropProduct(token, dropProductId, input)
  } catch (error) {
    return {
      ok: false,
      message: apiMessage(error, "Could not update drop product."),
    }
  }

  revalidatePath(`/admin/drops/${dropId}`)
  return { ok: true, message: "Drop product updated." }
}

export async function removeDropProductAction(
  dropProductId: string,
  dropId: string,
): Promise<{ ok: boolean; message: string }> {
  const token = await requireAdminToken()

  try {
    await removeDropProduct(token, dropProductId)
  } catch (error) {
    return {
      ok: false,
      message: apiMessage(error, "Could not remove product from drop."),
    }
  }

  revalidatePath(`/admin/drops/${dropId}`)
  return { ok: true, message: "Product removed from drop." }
}
