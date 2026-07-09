"use server"

import { revalidatePath } from "next/cache"
import { redirect } from "next/navigation"
import { z } from "zod"

import { ApiError } from "@/lib/api/client"
import { updateCustomer, deleteCustomer } from "@/lib/api/admin"
import { requireAdminToken } from "@/lib/auth/session"

export type CustomerFormState = {
  success?: boolean
  message?: string
  fieldErrors?: Record<string, string[] | undefined>
}

const updateCustomerSchema = z.object({
  name: z.string().trim().optional(),
  email: z.string().trim().email("Invalid email format.").optional().or(z.literal("")),
  default_district: z.string().trim().optional(),
  default_area: z.string().trim().optional(),
  default_address: z.string().trim().optional(),
  notes: z.string().trim().optional(),
})

function apiMessage(error: unknown, fallback: string) {
  if (error instanceof ApiError) {
    return error.message
  }
  return fallback
}

export async function updateCustomerAction(
  id: string,
  _state: CustomerFormState,
  formData: FormData
): Promise<CustomerFormState> {
  const token = await requireAdminToken()

  const parsed = updateCustomerSchema.safeParse({
    name: formData.get("name"),
    email: formData.get("email"),
    default_district: formData.get("default_district"),
    default_area: formData.get("default_area"),
    default_address: formData.get("default_address"),
    notes: formData.get("notes"),
  })

  if (!parsed.success) {
    return {
      success: false,
      message: "Please correct the errors below.",
      fieldErrors: parsed.error.flatten().fieldErrors,
    }
  }

  try {
    await updateCustomer(token, id, parsed.data)
  } catch (error) {
    return {
      success: false,
      message: apiMessage(error, "Could not update customer."),
    }
  }

  revalidatePath("/admin/customers")
  revalidatePath(`/admin/customers/${id}`)
  redirect("/admin/customers")
}

export async function deleteCustomerAction(id: string) {
  const token = await requireAdminToken()
  try {
    await deleteCustomer(token, id)
  } catch (error) {
    console.error("Delete customer error:", error)
  }

  revalidatePath("/admin/customers")
  redirect("/admin/customers")
}
