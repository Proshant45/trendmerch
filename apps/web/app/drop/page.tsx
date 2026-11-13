import { DropExperience } from "@/components/storefront/drop-experience"
import { getCurrentStorefrontDrop } from "@/lib/api/public-drops"
import type { Metadata } from "next"

export const metadata: Metadata = {
  title: "Current drop",
  description: "Explore the current limited TrendMerch preorder drop.",
  robots: { index: false, follow: true },
}

export default async function DropPage() {
  const drop = await getCurrentStorefrontDrop().catch(() => null)

  return <DropExperience drop={drop} />
}
