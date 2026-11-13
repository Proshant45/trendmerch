"use server"

import { revalidatePath } from "next/cache"
import { requireAdminToken } from "@/lib/auth/session"
import { updateProductReviewStatus, updateServiceReviewStatus } from "@/lib/api/admin"

export async function approveServiceReviewAction(id: string) {
  const token = await requireAdminToken()
  await updateServiceReviewStatus(token, id, "approved")
  revalidatePath("/admin/reviews")
}

export async function rejectServiceReviewAction(id: string) {
  const token = await requireAdminToken()
  await updateServiceReviewStatus(token, id, "rejected")
  revalidatePath("/admin/reviews")
}

export async function approveProductReviewAction(id: string) {
  const token = await requireAdminToken()
  await updateProductReviewStatus(token, id, "approved")
  revalidatePath("/admin/reviews")
}

export async function rejectProductReviewAction(id: string) {
  const token = await requireAdminToken()
  await updateProductReviewStatus(token, id, "rejected")
  revalidatePath("/admin/reviews")
}
