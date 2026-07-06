import { notFound } from "next/navigation"

import { RouteModal } from "@/components/admin/route-modal"
import { getUser } from "@/lib/api/admin"
import { ApiError } from "@/lib/api/client"
import { requireAdminToken, requireAdminUser } from "@/lib/auth/session"
import { EditUserPanels } from "@/features/users/components/user-form-panels"

type EditUserModalProps = {
  params: Promise<{ id: string }>
}

export default async function EditAdminUserModal({
  params,
}: EditUserModalProps) {
  const currentUser = await requireAdminUser()

  if (currentUser.role !== "admin") {
    return (
      <RouteModal
        title="Admin role required"
        description="This action is limited to staff users with the admin role."
      >
        <p className="text-sm text-muted-foreground">
          You do not have permission to edit staff users.
        </p>
      </RouteModal>
    )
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
    <RouteModal
      title="Edit user"
      description={user.email}
      className="max-w-4xl"
    >
      <EditUserPanels user={user} compact />
    </RouteModal>
  )
}
