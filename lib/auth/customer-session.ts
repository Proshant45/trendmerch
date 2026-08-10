import { cookies } from "next/headers"
import { redirect } from "next/navigation"

import { ApiError, apiFetch } from "@/lib/api/client"
import { validateCustomerReturnTo, withCustomerReturnTo } from "@/lib/auth/return-to"

export const CUSTOMER_SESSION_COOKIE = "trendmerch_customer_token"
export const CUSTOMER_RETURN_TO_COOKIE = "trendmerch_customer_return_to"
export const CUSTOMER_PHONE_FLOW_COOKIE = "trendmerch_phone_login_phone"
export const CUSTOMER_REGISTRATION_CHALLENGE_COOKIE = "trendmerch_registration_challenge"
export const CUSTOMER_RESET_CHALLENGE_COOKIE = "trendmerch_reset_challenge"
export const CUSTOMER_RESET_TOKEN_COOKIE = "trendmerch_reset_token"
export const CUSTOMER_RESEND_AT_COOKIE = "trendmerch_auth_resend_at"
export const CUSTOMER_REGISTRATION_DRAFT_COOKIE = "trendmerch_registration_draft"
export const CUSTOMER_RESET_EMAIL_COOKIE = "trendmerch_reset_email"

const secure = process.env.NODE_ENV === "production"
const flowOptions = {
  httpOnly: true,
  maxAge: 15 * 60,
  path: "/",
  sameSite: "lax" as const,
  secure,
}

export async function getCustomerToken() {
  return (await cookies()).get(CUSTOMER_SESSION_COOKIE)?.value ?? null
}

export async function requireCustomerToken(returnTo = "/account") {
  const token = await getCustomerToken()
  if (!token) redirect(withCustomerReturnTo("/login", returnTo))
  return token
}

export async function setCustomerSession(
  token: string,
  options: { expiresAt: string; persistent: boolean }
) {
  const cookieStore = await cookies()
  cookieStore.set(CUSTOMER_SESSION_COOKIE, token, {
    httpOnly: true,
    ...(options.persistent
      ? { expires: new Date(options.expiresAt) }
      : {}),
    path: "/",
    sameSite: "lax",
    secure,
  })
}

export async function clearCustomerSession() {
  ;(await cookies()).delete(CUSTOMER_SESSION_COOKIE)
}

export async function setAuthFlowCookie(name: string, value: string, maxAge = 15 * 60) {
  ;(await cookies()).set(name, value, { ...flowOptions, maxAge })
}

export async function getAuthFlowCookie(name: string) {
  return (await cookies()).get(name)?.value ?? null
}

export async function clearAuthFlowCookies(...names: string[]) {
  const cookieStore = await cookies()
  for (const name of names) cookieStore.delete(name)
}

export async function storeCustomerReturnTo(value: unknown) {
  const returnTo = validateCustomerReturnTo(value)
  await setAuthFlowCookie(CUSTOMER_RETURN_TO_COOKIE, returnTo, 30 * 60)
  return returnTo
}

export async function getStoredCustomerReturnTo(fallback?: unknown) {
  const stored = await getAuthFlowCookie(CUSTOMER_RETURN_TO_COOKIE)
  return validateCustomerReturnTo(stored ?? fallback)
}

export async function setAuthResendAt(value: string) {
  await setAuthFlowCookie(CUSTOMER_RESEND_AT_COOKIE, value)
}

export async function getAuthResendAt() {
  return (await getAuthFlowCookie(CUSTOMER_RESEND_AT_COOKIE)) ?? new Date().toISOString()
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
  if (!token) return null
  try {
    return await apiFetch<CustomerUser>("/customer/me", { token })
  } catch (error) {
    if (error instanceof ApiError && (error.status === 401 || error.status === 403)) {
      return null
    }
    throw error
  }
}

export async function requireCustomerUser(returnTo = "/account") {
  const user = await getCurrentCustomerUser()
  if (!user) redirect(withCustomerReturnTo("/login", returnTo))
  return user
}
