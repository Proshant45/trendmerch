"use server"

import { redirect } from "next/navigation"
import * as z from "zod"

import { ApiError } from "@/lib/api/client"
import { loginAdmin } from "@/lib/api/admin"
import { clearAdminSession, setAdminSession } from "@/lib/auth/session"
import type { LoginActionState } from "@/features/auth/admin-session-state"

const loginSchema = z.object({
  email: z.email("Enter a valid staff email."),
  password: z.string().min(8, "Password must be at least 8 characters."),
})

function apiMessage(error: unknown, fallback: string) {
  if (error instanceof ApiError) {
    return error.message
  }

  return fallback
}

export async function loginAdminAction(
  _state: LoginActionState,
  formData: FormData
): Promise<LoginActionState> {
  const parsed = loginSchema.safeParse({
    email: formData.get("email"),
    password: formData.get("password"),
  })

  if (!parsed.success) {
    return {
      message: "Check the highlighted fields.",
      fieldErrors: parsed.error.flatten().fieldErrors,
    }
  }

  try {
    const response = await loginAdmin(parsed.data)
    await setAdminSession(response.token)
  } catch (error) {
    return {
      message: apiMessage(error, "Could not sign in."),
    }
  }

  redirect("/admin")
}

export async function logoutAdminAction() {
  await clearAdminSession()
  redirect("/admin/login")
}
