import { Building2Icon, FileCheck2Icon } from "lucide-react"

import { AccessDenied } from "@/components/admin/access-denied"
import { PageHeader } from "@/components/admin/page-header"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { BusinessProfileForm } from "@/features/documents/components/business-profile-form"
import { ApiError } from "@/lib/api/client"
import { getBusinessProfile, type BusinessProfile } from "@/lib/api/documents"
import { listAdminManualPaymentMethods, type AdminManualPaymentMethod } from "@/lib/api/payment-methods"
import { requireAdminToken, requireAdminUser } from "@/lib/auth/session"
import { listSocialLinks } from "@/lib/api/site-operations"
import { SocialLinksManager } from "@/features/site-operations/social-links-manager"

export default async function BusinessProfilePage() {
  const user = await requireAdminUser()
  if (user.role !== "admin") return <AccessDenied />

  const token = await requireAdminToken()
  let profile: BusinessProfile | undefined
  let paymentMethods: AdminManualPaymentMethod[] = []
  try {
    profile = await getBusinessProfile(token)
  } catch (error) {
    if (!(error instanceof ApiError) || error.status !== 422) throw error
  }
  paymentMethods = await listAdminManualPaymentMethods(token)
  const socialLinks = profile ? await listSocialLinks(token) : []

  return (
    <div className="pb-12">
      <PageHeader
        title="Business profile"
        description="Manage the official identity used by commerce documents, the storefront footer, and contact surfaces."
      />
      <div className="grid items-start gap-5 p-4 sm:p-6 xl:grid-cols-[minmax(0,1fr)_20rem]">
        <Card>
          <CardHeader className="border-b">
            <div className="flex items-center gap-2">
              <Building2Icon className="size-4 text-muted-foreground" aria-hidden />
              <CardTitle>Issuer details</CardTitle>
            </div>
          </CardHeader>
          <CardContent>
            <BusinessProfileForm profile={profile} paymentMethods={paymentMethods} />
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="border-b"><CardTitle>Public social links</CardTitle></CardHeader>
          <CardContent>{profile ? <SocialLinksManager initial={socialLinks} /> : <p className="text-sm leading-relaxed text-muted-foreground">Save the required Business Profile details first. Social links must belong to the persisted Business Profile.</p>}</CardContent>
        </Card>

        <aside className="rounded-xl bg-muted/45 p-5">
          <FileCheck2Icon className="size-5 text-muted-foreground" aria-hidden />
          <h2 className="mt-4 font-semibold">Required before issuance</h2>
          <p className="mt-2 text-sm leading-relaxed text-muted-foreground">
            Ready-stock confirmation and preorder submission are blocked until the required issuer details are complete. Existing documents keep the profile captured when they were issued.
          </p>
        </aside>
      </div>
    </div>
  )
}
