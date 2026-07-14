import { AccessDenied } from "@/components/admin/access-denied"
import { PageHeader } from "@/components/admin/page-header"
import { HeroSlideManager } from "@/features/homepage/components/hero-slide-manager"
import { ApiError } from "@/lib/api/client"
import { listAdminHeroSlides } from "@/lib/api/homepage"
import { requireAdminToken } from "@/lib/auth/session"

export default async function AdminHomepagePage() {
  const token = await requireAdminToken()
  let slides: Awaited<ReturnType<typeof listAdminHeroSlides>> = []
  let loadError: string | null = null
  try {
    slides = await listAdminHeroSlides(token)
  } catch (error) {
    loadError = error instanceof ApiError ? error.message : "The homepage content API could not be reached."
  }
  return <><PageHeader title="Homepage" description="Upload, order, and publish the campaign artwork shown at the top of the storefront." /><div className="p-4 sm:p-6">{loadError ? <AccessDenied title="Homepage content could not be loaded" description={loadError} /> : <HeroSlideManager initialSlides={slides} />}</div></>
}
