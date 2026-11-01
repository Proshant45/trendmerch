import { afterEach, expect, it, vi } from "vitest"

import { apiEndpoint } from "@/lib/api/client"

afterEach(() => vi.unstubAllEnvs())

it("browser requests use only the public API URL", () => {
  vi.stubEnv("API_BASE_URL", "https://private-api.example")
  vi.stubEnv("NEXT_PUBLIC_API_BASE_URL", "https://public-api.example")
  expect(apiEndpoint("/products")).toBe("https://public-api.example/v1/products")
})
