import { describe, expect, it } from "vitest"

import {
  newPasswordSchema,
  phoneLoginSchema,
  registrationSchema,
  toBangladeshPhone,
} from "@/features/auth/customer-auth-schemas"
import { validateCustomerReturnTo } from "@/lib/auth/return-to"

describe("customer auth validation", () => {
  it("normalizes the storefront phone field", () => {
    expect(phoneLoginSchema.parse({ phone: "1712345678" }).phone).toBe("1712345678")
    expect(phoneLoginSchema.parse({ phone: "01712345678" }).phone).toBe("1712345678")
    expect(toBangladeshPhone("1712345678")).toBe("+8801712345678")
    expect(toBangladeshPhone("01712345678")).toBe("+8801712345678")
  })

  it("links password confirmation errors to the confirmation field", () => {
    const result = registrationSchema.safeParse({ name: "Customer", email: "customer@example.com", phone: "1712345678", password: "password123", confirmPassword: "different123" })
    expect(result.success).toBe(false)
    if (!result.success) expect(result.error.flatten().fieldErrors.confirmPassword).toEqual(["Passwords do not match."])
  })

  it("enforces the bcrypt byte boundary", () => {
    expect(newPasswordSchema.safeParse({ password: "1234567", confirmPassword: "1234567" }).success).toBe(false)
    const longUnicode = "🙂".repeat(19)
    expect(newPasswordSchema.safeParse({ password: longUnicode, confirmPassword: longUnicode }).success).toBe(false)
  })
})

describe("customer return path validation", () => {
  it.each([
    "https://evil.example/account",
    "//evil.example/account",
    "/\\evil.example/account",
    "/%5cevil.example/account",
    "%2F%2Fevil.example/account",
    "/%252f%252fevil.example/account",
  ])("rejects unsafe destination %s", (value) => {
    expect(validateCustomerReturnTo(value)).toBe("/account")
  })

  it("preserves a valid internal path with query and fragment", () => {
    expect(validateCustomerReturnTo("/checkout?step=delivery#address")).toBe("/checkout?step=delivery#address")
  })
})
