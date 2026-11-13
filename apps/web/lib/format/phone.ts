export const BD_PHONE_REGEX = /^(?:\+?88)?01[3-9]\d{8}$/

/**
 * Validates whether the given string is a valid 11-digit Bangladeshi mobile number.
 */
export function isValidBangladeshiPhone(phone: string): boolean {
  if (!phone) return false
  const clean = phone.replace(/[\s\-()]/g, "")
  return BD_PHONE_REGEX.test(clean)
}

/**
 * Normalizes a Bangladeshi phone number into canonical format: +8801XXXXXXXXX.
 */
export function normalizeBangladeshiPhone(phone: string): string {
  const digits = phone.replace(/\D/g, "")
  if (digits.startsWith("8801") && digits.length === 13) {
    return `+${digits}`
  }
  if (digits.startsWith("01") && digits.length === 11) {
    return `+88${digits}`
  }
  if (digits.startsWith("1") && digits.length === 10) {
    return `+880${digits}`
  }
  return phone.trim()
}

/**
 * Masks a phone number for privacy display (e.g. "017****3344").
 */
export function maskPhoneNumber(phone: string): string {
  const clean = phone.trim()
  if (clean.length < 7) return clean
  if (clean.startsWith("+88")) {
    const local = clean.slice(3)
    if (local.length === 11) {
      return `+88${local.slice(0, 3)}****${local.slice(7)}`
    }
  }
  if (clean.length === 11) {
    return `${clean.slice(0, 3)}****${clean.slice(7)}`
  }
  return `${clean.slice(0, 3)}****${clean.slice(-4)}`
}
