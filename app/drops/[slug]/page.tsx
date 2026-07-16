import { DropExperience } from "@/components/storefront/drop-experience"
import { getStorefrontDropBySlug } from "@/lib/api/public-drops"

export default async function DropHistoryPage({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = await params
  const drop = await getStorefrontDropBySlug(slug).catch(() => null)
  return <DropExperience drop={drop} />
}
