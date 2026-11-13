import { AccessDenied } from "@/components/admin/access-denied"
import { PageHeader } from "@/components/admin/page-header"
import { HeroSlideManager } from "@/features/homepage/components/hero-slide-manager"
import { StorefrontCollectionManager } from "@/features/homepage/components/storefront-collection-manager"
import { ApiError } from "@/lib/api/client"
import { listProducts } from "@/lib/api/catalog"
import { listAdminHeroSlides, listHomepageSections, listStorefrontCollections } from "@/lib/api/homepage"
import { requireAdminToken } from "@/lib/auth/session"

export default async function AdminHomepagePage() {
  const token = await requireAdminToken()
  let slides: Awaited<ReturnType<typeof listAdminHeroSlides>> = []
  let collections: Awaited<ReturnType<typeof listStorefrontCollections>> = []
  let sections: Awaited<ReturnType<typeof listHomepageSections>> = []
  let products: Awaited<ReturnType<typeof listProducts>> = []
  let loadError: string | null = null
  try {
    ;[slides, collections, sections, products] = await Promise.all([listAdminHeroSlides(token), listStorefrontCollections(token), listHomepageSections(token), listProducts(token)])
  } catch (error) {
    loadError = error instanceof ApiError ? error.message : "The homepage content API could not be reached."
  }
  return <><PageHeader title="Homepage" description="Manage hero artwork, storefront sections, and curated ready-stock collections." /><div className="grid gap-10 p-4 sm:p-6">{loadError ? <AccessDenied title="Homepage content could not be loaded" description={loadError} /> : <><HeroSlideManager initialSlides={slides} /><StorefrontCollectionManager initialCollections={collections} initialSections={sections} products={products} /></>}</div></>
}
