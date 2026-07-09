import { cookies } from "next/headers"
import { redirect } from "next/navigation"

import { ApiError, apiFetch } from "@/lib/api/client"

export const CUSTOMER_SESSION_COOKIE = "trendmerch_customer_token"

const SESSION_MAX_AGE_SECONDS = 60 * 60 * 24 * 30 // 30 days for customer

export async function getCustomerToken() {
  const cookieStore = await cookies()
  return cookieStore.get(CUSTOMER_SESSION_COOKIE)?.value ?? null
}

export async function requireCustomerToken() {
  const token = await getCustomerToken()

  if (!token) {
    redirect("/login")
  }

  return token
}

export async function setCustomerSession(token: string) {
  const cookieStore = await cookies()

  cookieStore.set(CUSTOMER_SESSION_COOKIE, token, {
    httpOnly: true,
    maxAge: SESSION_MAX_AGE_SECONDS,
    path: "/",
    sameSite: "lax",
    secure: process.env.NODE_ENV === "production",
  })
}

export async function clearCustomerSession() {
  const cookieStore = await cookies()
  cookieStore.delete(CUSTOMER_SESSION_COOKIE)
}

export type CustomerUser = {
  id: string
  name: string
  phone_normalized: string
  email: string
  default_district: string
  default_area: string
  default_address: string
}

export async function getCurrentCustomerUser() {
  const token = await getCustomerToken()

  if (!token) {
    return null
  }

  try {
    return await apiFetch<CustomerUser>("/customer/me", { token })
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

export async function requireCustomerUser() {
  const user = await getCurrentCustomerUser()

  if (!user) {
    redirect("/login")
  }

  return user
}
