"use server"

import { revalidatePath } from "next/cache"
import { z } from "zod"

import { ApiError } from "@/lib/api/client"
import { adjustInventory, INVENTORY_REASONS } from "@/lib/api/inventory"
import { requireAdminToken } from "@/lib/auth/session"

const adjustmentSchema = z.object({
  variant_id: z.string().uuid("Select a valid variant."),
  quantity_delta: z.coerce.number().int().refine((value) => value !== 0, "Quantity cannot be zero."),
  reason: z.enum(INVENTORY_REASONS),
  note: z.string().trim().max(500).optional(),
}).superRefine((input, context) => {
  const positiveReasons = ["initial_stock", "restock", "correction_increase"]
  const negativeReasons = ["correction_decrease", "damage", "loss"]
  if (positiveReasons.includes(input.reason) && input.quantity_delta < 0) context.addIssue({ code: "custom", path: ["quantity_delta"], message: "This reason requires a positive quantity." })
  if (negativeReasons.includes(input.reason) && input.quantity_delta > 0) context.addIssue({ code: "custom", path: ["quantity_delta"], message: "This reason requires a negative quantity." })
  if (["correction_increase", "correction_decrease", "damage", "loss"].includes(input.reason) && !input.note) context.addIssue({ code: "custom", path: ["note"], message: "An audit note is required for this reason." })
})

export async function adjustInventoryAction(input: unknown) {
  const parsed = adjustmentSchema.safeParse(input)
  if (!parsed.success) {
    return { ok: false as const, message: parsed.error.issues[0]?.message ?? "Invalid adjustment." }
  }
  try {
    const token = await requireAdminToken()
    const balance = await adjustInventory(token, parsed.data, crypto.randomUUID())
    revalidatePath("/admin/inventory")
    revalidatePath("/admin/products")
    revalidatePath("/admin/variants")
    return { ok: true as const, balance }
  } catch (error) {
    return { ok: false as const, message: error instanceof ApiError ? error.message : "Could not adjust inventory." }
  }
}
