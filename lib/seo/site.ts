import type { Metadata } from "next"

const DEVELOPMENT_SITE_URL = "http://localhost:3000"

export function siteUrl(): URL {
  const configured = process.env.NEXT_PUBLIC_SITE_URL
  if (!configured) {
    if (process.env.NODE_ENV === "production") {
      throw new Error("NEXT_PUBLIC_SITE_URL is required for production builds.")
    }
    return new URL(DEVELOPMENT_SITE_URL)
  }

  const url = new URL(configured)
  if (url.username || url.password || url.search || url.hash || url.pathname !== "/") {
    throw new Error("NEXT_PUBLIC_SITE_URL must be an origin without credentials, path, query, or fragment.")
  }
  if (process.env.NODE_ENV === "production" && url.protocol !== "https:") {
    throw new Error("NEXT_PUBLIC_SITE_URL must use HTTPS in production.")
  }
  if (url.protocol !== "https:" && url.protocol !== "http:") {
    throw new Error("NEXT_PUBLIC_SITE_URL must use HTTP or HTTPS.")
  }
  return url
}

export function absoluteUrl(pathname = "/"): string {
  return new URL(pathname, siteUrl()).toString()
}

export function pageMetadata({
  title,
  description,
  pathname,
  image,
  noIndex = false,
}: {
  title: string
  description: string
  pathname: string
  image?: string
  noIndex?: boolean
}): Metadata {
  const url = absoluteUrl(pathname)
  const images = image ? [absoluteUrl(image)] : undefined
  return {
    title,
    description,
    alternates: { canonical: url },
    robots: noIndex ? { index: false, follow: true } : undefined,
    openGraph: { title, description, url, siteName: "TrendMerch", locale: "en_BD", type: "website", images },
    twitter: { card: "summary_large_image", title, description, images },
  }
}

export function serializeJsonLd(value: unknown): string {
  return JSON.stringify(value).replace(/</g, "\\u003c")
}
