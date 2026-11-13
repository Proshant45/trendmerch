import { afterEach, describe, expect, it } from "vitest"

import { absoluteUrl, serializeJsonLd, siteUrl } from "@/lib/seo/site"

const originalSiteUrl = process.env.NEXT_PUBLIC_SITE_URL

afterEach(() => {
  if (originalSiteUrl === undefined) delete process.env.NEXT_PUBLIC_SITE_URL
  else process.env.NEXT_PUBLIC_SITE_URL = originalSiteUrl
})

describe("SEO site URL", () => {
  it("normalizes absolute URLs against the configured origin", () => {
    process.env.NEXT_PUBLIC_SITE_URL = "https://trendmerch.example"
    expect(siteUrl().origin).toBe("https://trendmerch.example")
    expect(absoluteUrl("/products/example")).toBe("https://trendmerch.example/products/example")
  })

  it.each([
    "https://user:password@trendmerch.example",
    "https://trendmerch.example/path",
    "https://trendmerch.example?preview=1",
    "ftp://trendmerch.example",
  ])("rejects an unsafe or non-origin site URL: %s", (value) => {
    process.env.NEXT_PUBLIC_SITE_URL = value
    expect(() => siteUrl()).toThrow()
  })

  it("escapes markup-sensitive JSON-LD content", () => {
    expect(serializeJsonLd({ name: "</script><script>" })).not.toContain("<")
  })
})
