export const DEFAULT_CUSTOMER_RETURN_TO = "/account"

const MAX_DECODE_PASSES = 3

function decodeCandidate(value: string) {
  let decoded = value
  for (let pass = 0; pass < MAX_DECODE_PASSES; pass += 1) {
    try {
      const next = decodeURIComponent(decoded)
      if (next === decoded) break
      decoded = next
    } catch {
      return null
    }
  }
  return decoded
}

export function validateCustomerReturnTo(value: unknown): string {
  if (typeof value !== "string") return DEFAULT_CUSTOMER_RETURN_TO

  const candidate = value.trim()
  if (!candidate || !candidate.startsWith("/") || candidate.startsWith("//")) {
    return DEFAULT_CUSTOMER_RETURN_TO
  }

  const decoded = decodeCandidate(candidate)
  if (
    !decoded ||
    !decoded.startsWith("/") ||
    decoded.startsWith("//") ||
    candidate.includes("\\") ||
    decoded.includes("\\") ||
    /[\u0000-\u001f\u007f]/.test(decoded)
  ) {
    return DEFAULT_CUSTOMER_RETURN_TO
  }

  try {
    const origin = "https://trendmerch.invalid"
    const url = new URL(decoded, origin)
    if (url.origin !== origin || !url.pathname.startsWith("/")) {
      return DEFAULT_CUSTOMER_RETURN_TO
    }
  } catch {
    return DEFAULT_CUSTOMER_RETURN_TO
  }

  return candidate
}

export function withCustomerReturnTo(path: string, returnTo: unknown) {
  const validated = validateCustomerReturnTo(returnTo)
  const separator = path.includes("?") ? "&" : "?"
  return `${path}${separator}${new URLSearchParams({ returnTo: validated }).toString()}`
}
