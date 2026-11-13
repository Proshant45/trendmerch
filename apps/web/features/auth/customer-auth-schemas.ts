import { z } from "zod"

const passwordSchema = z.string().superRefine((value, context) => {
  const bytes = new TextEncoder().encode(value).byteLength
  if (bytes < 8) context.addIssue({ code: "custom", message: "Use at least 8 characters." })
  if (bytes > 72) context.addIssue({ code: "custom", message: "Password must be 72 bytes or fewer." })
})

export const phoneDigitsSchema = z
  .string()
  .trim()
  .transform((value) => value.startsWith("0") ? value.slice(1) : value)
  .pipe(z.string().regex(/^1[3-9]\d{8}$/, "Enter a valid mobile number."))

export const phoneLoginSchema = z.object({ phone: phoneDigitsSchema })

export const otpSchema = z.object({
  otp: z.string().trim().regex(/^\d{6}$/, "Enter the 6-digit code."),
})

export const emailLoginSchema = z.object({
  email: z.email("Enter a valid email address."),
  password: passwordSchema,
  rememberMe: z.boolean(),
})

export const registrationSchema = z
  .object({
    name: z.string().trim().min(1, "Enter your full name."),
    email: z.email("Enter a valid email address."),
    phone: phoneDigitsSchema,
    password: passwordSchema,
    confirmPassword: z.string(),
  })
  .refine((value) => value.password === value.confirmPassword, {
    message: "Passwords do not match.",
    path: ["confirmPassword"],
  })

export const forgotPasswordSchema = z.object({
  email: z.email("Enter a valid email address."),
})

export const newPasswordSchema = z
  .object({ password: passwordSchema, confirmPassword: z.string() })
  .refine((value) => value.password === value.confirmPassword, {
    message: "Passwords do not match.",
    path: ["confirmPassword"],
  })

export function toBangladeshPhone(digits: string) {
  return `+880${digits.replace(/^0/, "")}`
}
