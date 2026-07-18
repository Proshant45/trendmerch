import { revalidateTag } from "next/cache"

export function revalidateStorefrontDiscovery({ seo = false }: { seo?: boolean } = {}) {
  revalidateTag("storefront-home", "max")
  if (seo) revalidateTag("seo-index", "max")
}
