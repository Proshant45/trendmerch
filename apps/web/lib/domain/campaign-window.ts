import type { DropStatus } from "@/lib/domain/drops"

export type CampaignPurchasability = {
  purchasable: boolean
  reason: string
}

export function campaignPurchasability(
  campaign: {
    status: DropStatus
    startsAt?: string | null
    closesAt?: string | null
  },
  now = new Date(),
): CampaignPurchasability {
  if (campaign.status !== "live") {
    return {
      purchasable: false,
      reason: campaign.status === "scheduled" ? "This drop has not opened yet." : "This drop is closed.",
    }
  }

  const startsAt = campaign.startsAt ? new Date(campaign.startsAt) : null
  if (startsAt && now.getTime() < startsAt.getTime()) {
    return { purchasable: false, reason: "This drop has not opened yet." }
  }

  const closesAt = campaign.closesAt ? new Date(campaign.closesAt) : null
  if (closesAt && now.getTime() >= closesAt.getTime()) {
    return { purchasable: false, reason: "This drop is closed." }
  }

  return { purchasable: true, reason: "Preorder open." }
}
