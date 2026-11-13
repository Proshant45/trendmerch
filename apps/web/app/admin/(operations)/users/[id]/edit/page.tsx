import { notFound } from "next/navigation"
import Link from "next/link"

import { AccessDenied } from "@/components/admin/access-denied"
import { PageHeader } from "@/components/admin/page-header"
import { Button } from "@/components/ui/button"
import { EditUserPanels } from "@/features/users/components/user-form-panels"
import { ApiError } from "@/lib/api/client"
import { getUser } from "@/lib/api/admin"
import { requireAdminToken, requireAdminUser } from "@/lib/auth/session"

type EditUserPageProps = {
  params: Promise<{ id: string }>
}

export default async function EditAdminUserPage({ params }: EditUserPageProps) {
  const currentUser = await requireAdminUser()

  if (currentUser.role !== "admin") {
    return <AccessDenied />
  }

  const { id } = await params
  const token = await requireAdminToken()
  let user

  try {
    user = await getUser(token, id)
  } catch (error) {
    if (error instanceof ApiError && error.status === 404) {
      notFound()
    }

    throw error
  }

  return (
    <>
      <PageHeader
        title="Edit user"
        description="Update staff identity, role, status, or password."
        actions={
          <Button variant="outline" render={<Link href="/admin/users" />}>
            Back to users
          </Button>
        }
      />
      <div className="p-4 sm:p-6">
        <EditUserPanels user={user} />
      </div>
    </>
  )
}
