// @vitest-environment node
import { afterEach, describe, expect, it, vi } from "vitest"

import { apiEndpoint } from "@/lib/api/client"

afterEach(() => vi.unstubAllEnvs())

describe("server API endpoint", () => {
  it("uses the server API URL ahead of the public browser URL", () => {
    vi.stubEnv("API_BASE_URL", "https://server-api.example")
    vi.stubEnv("NEXT_PUBLIC_API_BASE_URL", "https://public-api.example")
    expect(apiEndpoint("/products")).toBe("https://server-api.example/v1/products")
  })

  it("falls back to the public URL without duplicating the version prefix", () => {
    vi.stubEnv("API_BASE_URL", "")
    vi.stubEnv("NEXT_PUBLIC_API_BASE_URL", "https://public-api.example/v1/")
    expect(apiEndpoint("products")).toBe("https://public-api.example/v1/products")
  })
})
