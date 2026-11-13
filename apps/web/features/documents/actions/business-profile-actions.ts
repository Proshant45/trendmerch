"use server"

import { revalidatePath } from "next/cache"
import { z } from "zod"

import { updateBusinessProfile } from "@/lib/api/documents"
import { updateManualPaymentMethods } from "@/lib/api/payment-methods"
import { requireAdminToken } from "@/lib/auth/session"

export type BusinessProfileFormState = {
  ok?: boolean
  message?: string
  fieldErrors?: Record<string, string[]>
}

const walletDestination = z.string().trim().refine((value) => {
  if (!value) return true
  const normalized = value.replace(/[\s-]/g, "").replace(/^\+?88/, "")
  return /^01[3-9]\d{8}$/.test(normalized)
}, "Enter a valid Bangladesh wallet number.")

const schema = z.object({
  trading_name: z.string().trim().min(1, "Trading name is required."),
  legal_name: z.string().trim().optional(),
  address: z.string().trim().min(1, "Business address is required."),
  phone: z.string().trim().min(7, "Business phone is required."),
  email: z.union([z.literal(""), z.email()]).optional(),
  logo_url: z.union([z.literal(""), z.url()]).optional(),
  tax_identifier: z.string().trim().optional(),
  trade_license_number: z.string().trim().max(160).optional(),
  bkash_destination: walletDestination.optional(),
  bkash_instructions: z.string().trim().optional(),
  nagad_destination: walletDestination.optional(),
  nagad_instructions: z.string().trim().optional(),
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

  const fieldErrors: Record<string, string[]> = {}
  if (formData.get("bkash_enabled") === "on" && !parsed.data.bkash_destination) {
    fieldErrors.bkash_destination = ["A wallet number is required when bKash is enabled."]
  }
  if (formData.get("nagad_enabled") === "on" && !parsed.data.nagad_destination) {
    fieldErrors.nagad_destination = ["A wallet number is required when Nagad is enabled."]
  }
  if (Object.keys(fieldErrors).length > 0) {
    return { ok: false, message: "Check the highlighted payment fields.", fieldErrors }
  }

  try {
    const token = await requireAdminToken()
    const {
      bkash_destination,
      bkash_instructions,
      nagad_destination,
      nagad_instructions,
      ...profile
    } = parsed.data
    await updateBusinessProfile(token, profile)
    await updateManualPaymentMethods(token, [
      {
        method: "bkash_manual",
        enabled: formData.get("bkash_enabled") === "on",
        display_label: "bKash",
        destination: bkash_destination ?? "",
        instructions: bkash_instructions ?? "",
      },
      {
        method: "nagad_manual",
        enabled: formData.get("nagad_enabled") === "on",
        display_label: "Nagad",
        destination: nagad_destination ?? "",
        instructions: nagad_instructions ?? "",
      },
    ])
    revalidatePath("/admin/settings/business")
    return { ok: true, message: "Business profile saved." }
  } catch (error) {
    return {
      ok: false,
      message: error instanceof Error ? error.message : "Could not save business profile.",
    }
  }
}
