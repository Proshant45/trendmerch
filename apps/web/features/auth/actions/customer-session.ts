"use server"

import { redirect } from "next/navigation"

import type { CustomerAuthActionState } from "@/features/auth/customer-auth-state"
import {
  emailLoginSchema,
  forgotPasswordSchema,
  newPasswordSchema,
  otpSchema,
  phoneLoginSchema,
  registrationSchema,
  toBangladeshPhone,
} from "@/features/auth/customer-auth-schemas"
import { ApiError } from "@/lib/api/client"
import {
  completeCustomerPasswordReset,
  loginCustomer,
  registerCustomer,
  requestCustomerPasswordReset,
  requestOTP,
  resendCustomerRegistration,
  verifyCustomerPasswordReset,
  verifyCustomerRegistration,
  verifyOTP,
} from "@/lib/api/customer"
import {
  clearAuthFlowCookies,
  clearCustomerSession,
  CUSTOMER_PHONE_FLOW_COOKIE,
  CUSTOMER_REGISTRATION_CHALLENGE_COOKIE,
  CUSTOMER_REGISTRATION_DRAFT_COOKIE,
  CUSTOMER_RESET_CHALLENGE_COOKIE,
  CUSTOMER_RESET_EMAIL_COOKIE,
  CUSTOMER_RESET_TOKEN_COOKIE,
  CUSTOMER_RESEND_AT_COOKIE,
  CUSTOMER_RETURN_TO_COOKIE,
  getAuthFlowCookie,
  getCurrentCustomerUser,
  getCustomerToken,
  getStoredCustomerReturnTo,
  setAuthFlowCookie,
  setAuthResendAt,
  setCustomerSession,
  storeCustomerReturnTo,
} from "@/lib/auth/customer-session"
import { withCustomerReturnTo } from "@/lib/auth/return-to"

function values(formData: FormData) {
  return {
    name: formData.get("name")?.toString() ?? "",
    email: formData.get("email")?.toString() ?? "",
    phone: formData.get("phone")?.toString() ?? "",
  }
}

function apiFailure(error: unknown, fallback: string, currentValues?: ReturnType<typeof values>): CustomerAuthActionState {
  if (error instanceof ApiError) {
    return { message: error.message || fallback, fieldErrors: error.fieldErrors, values: currentValues }
  }
  return { message: fallback, values: currentValues }
}

function returnToValue(formData: FormData) {
  return formData.get("returnTo")?.toString()
}

export async function requestPhoneLoginAction(
  _state: CustomerAuthActionState,
  formData: FormData
): Promise<CustomerAuthActionState> {
  const currentValues = values(formData)
  const parsed = phoneLoginSchema.safeParse({ phone: currentValues.phone })
  if (!parsed.success) return { message: "Check the phone number.", fieldErrors: parsed.error.flatten().fieldErrors, values: currentValues }

  const returnTo = await storeCustomerReturnTo(returnToValue(formData))
  const phone = toBangladeshPhone(parsed.data.phone)
  try {
    await requestOTP(phone)
    await setAuthFlowCookie(CUSTOMER_PHONE_FLOW_COOKIE, phone)
    await setAuthResendAt(new Date(Date.now() + 60_000).toISOString())
  } catch (error) {
    return apiFailure(error, "We could not send a verification code. Try again.", currentValues)
  }
  redirect(withCustomerReturnTo("/login/phone?step=verify", returnTo))
}

export async function resendPhoneLoginAction(
  _state: CustomerAuthActionState,
  _formData: FormData
): Promise<CustomerAuthActionState> {
  void _state
  void _formData
  const phone = await getAuthFlowCookie(CUSTOMER_PHONE_FLOW_COOKIE)
  const returnTo = await getStoredCustomerReturnTo()
  if (!phone) redirect(withCustomerReturnTo("/login/phone", returnTo))
  try {
    await requestOTP(phone)
    await setAuthResendAt(new Date(Date.now() + 60_000).toISOString())
  } catch (error) {
    return apiFailure(error, "We could not send another code. Try again.")
  }
  redirect(withCustomerReturnTo("/login/phone?step=verify", returnTo))
}

export async function verifyPhoneLoginAction(
  _state: CustomerAuthActionState,
  formData: FormData
): Promise<CustomerAuthActionState> {
  const parsed = otpSchema.safeParse({ otp: formData.get("otp") })
  if (!parsed.success) return { message: "Check the verification code.", fieldErrors: parsed.error.flatten().fieldErrors }
  const phone = await getAuthFlowCookie(CUSTOMER_PHONE_FLOW_COOKIE)
  if (!phone) return { message: "This verification session expired. Request a new code." }

  let response
  try {
    response = await verifyOTP(phone, parsed.data.otp)
    await setCustomerSession(response.token, { expiresAt: response.expires_at, persistent: false })
  } catch (error) {
    return apiFailure(error, "That code is incorrect or expired. Request a new one if needed.")
  }
  const returnTo = await getStoredCustomerReturnTo()
  await clearAuthFlowCookies(CUSTOMER_PHONE_FLOW_COOKIE, CUSTOMER_RESEND_AT_COOKIE, CUSTOMER_RETURN_TO_COOKIE)
  redirect(returnTo)
}

export async function loginCustomerEmailAction(
  _state: CustomerAuthActionState,
  formData: FormData
): Promise<CustomerAuthActionState> {
  const currentValues = values(formData)
  const parsed = emailLoginSchema.safeParse({
    email: currentValues.email,
    password: formData.get("password"),
    rememberMe: formData.get("rememberMe") === "on",
  })
  if (!parsed.success) return { message: "Check the highlighted fields.", fieldErrors: parsed.error.flatten().fieldErrors, values: currentValues }

  const returnTo = await storeCustomerReturnTo(returnToValue(formData))
  let response
  try {
    response = await loginCustomer({ email: parsed.data.email, password: parsed.data.password, remember_me: parsed.data.rememberMe })
    await setCustomerSession(response.token, { expiresAt: response.expires_at, persistent: parsed.data.rememberMe })
  } catch (error) {
    return apiFailure(error, "Email or password is incorrect.", currentValues)
  }
  await clearAuthFlowCookies(CUSTOMER_RETURN_TO_COOKIE)
  redirect(returnTo)
}

export async function registerCustomerAction(
  _state: CustomerAuthActionState,
  formData: FormData
): Promise<CustomerAuthActionState> {
  const currentValues = values(formData)
  const parsed = registrationSchema.safeParse({ ...currentValues, password: formData.get("password"), confirmPassword: formData.get("confirmPassword") })
  if (!parsed.success) return { message: "Check the highlighted fields.", fieldErrors: parsed.error.flatten().fieldErrors, values: currentValues }

  const returnTo = await storeCustomerReturnTo(returnToValue(formData))
  try {
    const challenge = await registerCustomer({
      name: parsed.data.name,
      email: parsed.data.email,
      phone: toBangladeshPhone(parsed.data.phone),
      password: parsed.data.password,
    })
    await Promise.all([
      setAuthFlowCookie(CUSTOMER_REGISTRATION_CHALLENGE_COOKIE, challenge.challenge_id),
      setAuthFlowCookie(CUSTOMER_REGISTRATION_DRAFT_COOKIE, encodeURIComponent(JSON.stringify(currentValues))),
      setAuthResendAt(challenge.resend_available_at),
    ])
  } catch (error) {
    return apiFailure(error, "We could not start registration. Try again.", currentValues)
  }
  redirect(withCustomerReturnTo("/register/verify", returnTo))
}

export async function resendRegistrationAction(
  _state: CustomerAuthActionState,
  _formData: FormData
): Promise<CustomerAuthActionState> {
  void _state
  void _formData
  const challengeId = await getAuthFlowCookie(CUSTOMER_REGISTRATION_CHALLENGE_COOKIE)
  const returnTo = await getStoredCustomerReturnTo()
  if (!challengeId) redirect(withCustomerReturnTo("/register", returnTo))
  try {
    const challenge = await resendCustomerRegistration(challengeId)
    await Promise.all([
      setAuthFlowCookie(CUSTOMER_REGISTRATION_CHALLENGE_COOKIE, challenge.challenge_id),
      setAuthResendAt(challenge.resend_available_at),
    ])
  } catch (error) {
    return apiFailure(error, "We could not send another code. Try again.")
  }
  redirect(withCustomerReturnTo("/register/verify", returnTo))
}

export async function verifyRegistrationAction(
  _state: CustomerAuthActionState,
  formData: FormData
): Promise<CustomerAuthActionState> {
  const parsed = otpSchema.safeParse({ otp: formData.get("otp") })
  if (!parsed.success) return { message: "Check the verification code.", fieldErrors: parsed.error.flatten().fieldErrors }
  const challengeId = await getAuthFlowCookie(CUSTOMER_REGISTRATION_CHALLENGE_COOKIE)
  if (!challengeId) return { message: "This registration session expired. Start again." }
  try {
    const response = await verifyCustomerRegistration(challengeId, parsed.data.otp)
    await setCustomerSession(response.token, { expiresAt: response.expires_at, persistent: false })
  } catch (error) {
    return apiFailure(error, "That code is incorrect or expired.")
  }
  const returnTo = await getStoredCustomerReturnTo()
  await clearAuthFlowCookies(CUSTOMER_REGISTRATION_CHALLENGE_COOKIE, CUSTOMER_REGISTRATION_DRAFT_COOKIE, CUSTOMER_RESEND_AT_COOKIE, CUSTOMER_RETURN_TO_COOKIE)
  redirect(returnTo)
}

export async function requestPasswordResetAction(
  _state: CustomerAuthActionState,
  formData: FormData
): Promise<CustomerAuthActionState> {
  const currentValues = values(formData)
  const parsed = forgotPasswordSchema.safeParse({ email: currentValues.email })
  if (!parsed.success) return { message: "Check the email address.", fieldErrors: parsed.error.flatten().fieldErrors, values: currentValues }
  const returnTo = await storeCustomerReturnTo(returnToValue(formData))
  try {
    const { data, cookie } = await requestCustomerPasswordReset(parsed.data.email)
    if (!cookie) return { message: "We could not start password recovery. Try again.", values: currentValues }
    await Promise.all([
      setAuthFlowCookie(CUSTOMER_RESET_CHALLENGE_COOKIE, cookie, 10 * 60),
      setAuthFlowCookie(CUSTOMER_RESET_EMAIL_COOKIE, parsed.data.email, 10 * 60),
      setAuthResendAt(data.resend_available_at),
    ])
  } catch (error) {
    return apiFailure(error, "We could not start password recovery. Try again.", currentValues)
  }
  redirect(withCustomerReturnTo("/forgot-password/verify", returnTo))
}

export async function resendPasswordResetAction(
  _state: CustomerAuthActionState,
  _formData: FormData
): Promise<CustomerAuthActionState> {
  void _state
  void _formData
  const email = await getAuthFlowCookie(CUSTOMER_RESET_EMAIL_COOKIE)
  const returnTo = await getStoredCustomerReturnTo()
  if (!email) redirect(withCustomerReturnTo("/forgot-password", returnTo))
  try {
    const { data, cookie } = await requestCustomerPasswordReset(email)
    if (cookie) {
      await Promise.all([
        setAuthFlowCookie(CUSTOMER_RESET_CHALLENGE_COOKIE, cookie, 10 * 60),
        setAuthResendAt(data.resend_available_at),
      ])
    }
  } catch (error) {
    return apiFailure(error, "We could not send another code. Try again.")
  }
  redirect(withCustomerReturnTo("/forgot-password/verify", returnTo))
}

export async function verifyPasswordResetAction(
  _state: CustomerAuthActionState,
  formData: FormData
): Promise<CustomerAuthActionState> {
  const parsed = otpSchema.safeParse({ otp: formData.get("otp") })
  if (!parsed.success) return { message: "Check the verification code.", fieldErrors: parsed.error.flatten().fieldErrors }
  const challengeId = await getAuthFlowCookie(CUSTOMER_RESET_CHALLENGE_COOKIE)
  if (!challengeId) return { message: "This recovery session expired. Start again." }
  try {
    const { cookie } = await verifyCustomerPasswordReset(challengeId, parsed.data.otp)
    if (!cookie) return { message: "We could not continue password recovery. Try again." }
    await setAuthFlowCookie(CUSTOMER_RESET_TOKEN_COOKIE, cookie, 10 * 60)
  } catch (error) {
    return apiFailure(error, "That code is incorrect or expired.")
  }
  const returnTo = await getStoredCustomerReturnTo()
  await clearAuthFlowCookies(CUSTOMER_RESET_CHALLENGE_COOKIE, CUSTOMER_RESEND_AT_COOKIE)
  redirect(withCustomerReturnTo("/forgot-password/new-password", returnTo))
}

export async function completePasswordResetAction(
  _state: CustomerAuthActionState,
  formData: FormData
): Promise<CustomerAuthActionState> {
  const parsed = newPasswordSchema.safeParse({ password: formData.get("password"), confirmPassword: formData.get("confirmPassword") })
  if (!parsed.success) return { message: "Check the highlighted fields.", fieldErrors: parsed.error.flatten().fieldErrors }
  const resetToken = await getAuthFlowCookie(CUSTOMER_RESET_TOKEN_COOKIE)
  if (!resetToken) return { message: "This recovery session expired. Start again." }
  try {
    const response = await completeCustomerPasswordReset(resetToken, parsed.data.password)
    await setCustomerSession(response.token, { expiresAt: response.expires_at, persistent: false })
  } catch (error) {
    return apiFailure(error, "We could not reset your password. Start recovery again.")
  }
  const returnTo = await getStoredCustomerReturnTo()
  await clearAuthFlowCookies(CUSTOMER_RESET_TOKEN_COOKIE, CUSTOMER_RESET_EMAIL_COOKIE, CUSTOMER_RETURN_TO_COOKIE)
  redirect(returnTo)
}

export async function checkCustomerAuth() {
  const token = await getCustomerToken()
  if (!token) return { authenticated: false }
  const user = await getCurrentCustomerUser()
  return user ? { authenticated: true, user } : { authenticated: false }
}

export async function logoutCustomerAction() {
  await clearCustomerSession()
  redirect("/")
}
