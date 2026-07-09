"use server"

import { redirect } from "next/navigation"
import { z } from "zod"

import { ApiError } from "@/lib/api/client"
import { requestOTP, verifyOTP } from "@/lib/api/customer"
import { clearCustomerSession, setCustomerSession, getCustomerToken, getCurrentCustomerUser } from "@/lib/auth/customer-session"

const requestOTPSchema = z.object({
  phone: z.string().trim().regex(/^(?:\+?88)?01[3-9]\d{8}$/, "Enter a valid 11-digit Bangladeshi phone number."),
})

const verifyOTPSchema = z.object({
  phone: z.string().trim().regex(/^(?:\+?88)?01[3-9]\d{8}$/, "Enter a valid 11-digit Bangladeshi phone number."),
  otp: z.string().trim().length(6, "OTP must be exactly 6 digits."),
})

export type CustomerAuthActionState = {
  success?: boolean
  message?: string
  phone?: string
  fieldErrors?: Record<string, string[] | undefined>
}

function apiMessage(error: unknown, fallback: string) {
  if (error instanceof ApiError) {
    return error.message
  }
  return fallback
}

export async function requestOTPAction(
  _state: CustomerAuthActionState,
  formData: FormData
): Promise<CustomerAuthActionState> {
  const phone = formData.get("phone")?.toString() || ""
  const parsed = requestOTPSchema.safeParse({ phone })

  if (!parsed.success) {
    return {
      success: false,
      message: "Please correct the phone number.",
      fieldErrors: parsed.error.flatten().fieldErrors,
    }
  }

  try {
    await requestOTP(parsed.data.phone)
    return {
      success: true,
      message: "OTP sent successfully! Please check your console/SMS.",
      phone: parsed.data.phone,
    }
  } catch (error) {
    return {
      success: false,
      message: apiMessage(error, "Could not send OTP."),
    }
  }
}

export async function verifyOTPAction(
  _state: CustomerAuthActionState,
  formData: FormData
): Promise<CustomerAuthActionState> {
  const phone = formData.get("phone")?.toString() || ""
  const otp = formData.get("otp")?.toString() || ""

  const parsed = verifyOTPSchema.safeParse({ phone, otp })

  if (!parsed.success) {
    return {
      success: false,
      phone,
      message: "Invalid phone number or OTP code.",
      fieldErrors: parsed.error.flatten().fieldErrors,
    }
  }

  try {
    const response = await verifyOTP(parsed.data.phone, parsed.data.otp)
    await setCustomerSession(response.token)
  } catch (error) {
    return {
      success: false,
      phone,
      message: apiMessage(error, "Incorrect OTP code. Please try again."),
    }
  }

  redirect("/checkout")
}

export async function checkCustomerAuth() {
  const token = await getCustomerToken()
  if (!token) {
    return { authenticated: false }
  }
  const user = await getCurrentCustomerUser()
  if (!user) {
    return { authenticated: false }
  }
  return { authenticated: true, token, user }
}

export async function logoutCustomerAction() {
  await clearCustomerSession()
  redirect("/")
}
