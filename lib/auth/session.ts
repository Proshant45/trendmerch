import { cookies } from "next/headers"
import { redirect } from "next/navigation"

import { ApiError } from "@/lib/api/client"
import { getCurrentAdmin } from "@/lib/api/admin"

export const ADMIN_SESSION_COOKIE = "trendmerch_admin_token"

const SESSION_MAX_AGE_SECONDS = 60 * 60 * 8

export async function getAdminToken() {
  const cookieStore = await cookies()
  return cookieStore.get(ADMIN_SESSION_COOKIE)?.value ?? null
}

export async function requireAdminToken() {
  const token = await getAdminToken()

  if (!token) {
    redirect("/admin/login")
  }

  return token
}

export async function setAdminSession(token: string) {
  const cookieStore = await cookies()

  cookieStore.set(ADMIN_SESSION_COOKIE, token, {
    httpOnly: true,
    maxAge: SESSION_MAX_AGE_SECONDS,
    path: "/",
    sameSite: "lax",
    secure: process.env.NODE_ENV === "production",
  })
}

export async function clearAdminSession() {
  const cookieStore = await cookies()
  cookieStore.delete(ADMIN_SESSION_COOKIE)
}

export async function getCurrentAdminUser() {
  const token = await getAdminToken()

  if (!token) {
    return null
  }

  try {
    return await getCurrentAdmin(token)
  } catch (error) {
    if (
      error instanceof ApiError &&
      (error.status === 401 || error.status === 403)
    ) {
      return null
    }

    throw error
  }
}

export async function requireAdminUser() {
  const user = await getCurrentAdminUser()

  if (!user) {
    redirect("/admin/login")
  }

  return user
}
