"use server"

import { revalidatePath } from "next/cache"
import { ApiError } from "@/lib/api/client"
import { retryCustomerNotice } from "@/lib/api/notices"
import { requireAdminToken } from "@/lib/auth/session"

export async function retryCustomerNoticeAction(id: string) {
  try {
    await retryCustomerNotice(await requireAdminToken(), id)
    revalidatePath("/admin/customer-notices")
    return { ok: true, message: "Notice queued for retry." }
  } catch (error) {
    return { ok: false, message: error instanceof ApiError ? error.message : "Could not retry notice." }
  }
}
