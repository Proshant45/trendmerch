import { DropExperience } from "@/components/storefront/drop-experience"
import { getCurrentStorefrontDrop } from "@/lib/api/public-drops"

export default async function DropPage() {
  const drop = await getCurrentStorefrontDrop().catch(() => null)

  return <DropExperience drop={drop} />
}
