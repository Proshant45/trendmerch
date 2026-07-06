import { RouteModal } from "@/components/admin/route-modal"
import { CreateUserPanel } from "@/features/users/components/user-form-panels"
import { requireAdminUser } from "@/lib/auth/session"

export default async function NewAdminUserModal() {
  const currentUser = await requireAdminUser()

  if (currentUser.role !== "admin") {
    return (
      <RouteModal
        title="Admin role required"
        description="This action is limited to staff users with the admin role."
      >
        <p className="text-sm text-muted-foreground">
          You do not have permission to create staff users.
        </p>
      </RouteModal>
    )
  }

  return (
    <RouteModal
      title="New user"
      description="Add an internal staff user with an admin or manager role."
      className="max-w-2xl"
    >
      <CreateUserPanel compact />
    </RouteModal>
  )
}
