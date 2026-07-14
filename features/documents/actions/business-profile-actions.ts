"use server"

import { revalidatePath } from "next/cache"
import { z } from "zod"

import { updateBusinessProfile } from "@/lib/api/documents"
import { requireAdminToken } from "@/lib/auth/session"

export type BusinessProfileFormState = {
  ok?: boolean
  message?: string
  fieldErrors?: Record<string, string[]>
}

const schema = z.object({
  trading_name: z.string().trim().min(1, "Trading name is required."),
  legal_name: z.string().trim().optional(),
  address: z.string().trim().min(1, "Business address is required."),
  phone: z.string().trim().min(7, "Business phone is required."),
  email: z.union([z.literal(""), z.email()]).optional(),
  logo_url: z.union([z.literal(""), z.url()]).optional(),
  tax_identifier: z.string().trim().optional(),
})

export async function updateBusinessProfileAction(
  _state: BusinessProfileFormState,
  formData: FormData,
): Promise<BusinessProfileFormState> {
  const parsed = schema.safeParse(Object.fromEntries(formData))
  if (!parsed.success) {
    return {
      ok: false,
      message: "Check the highlighted fields.",
      fieldErrors: parsed.error.flatten().fieldErrors,
    }
  }

  try {
    const token = await requireAdminToken()
    await updateBusinessProfile(token, parsed.data)
    revalidatePath("/admin/settings/business")
    return { ok: true, message: "Business profile saved." }
  } catch (error) {
    return {
      ok: false,
      message: error instanceof Error ? error.message : "Could not save business profile.",
    }
  }
}
