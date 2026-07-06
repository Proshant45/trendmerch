import Link from "next/link"

import { AccessDenied } from "@/components/admin/access-denied"
import { PageHeader } from "@/components/admin/page-header"
import { Button } from "@/components/ui/button"
import { CreateUserPanel } from "@/features/users/components/user-form-panels"
import { requireAdminUser } from "@/lib/auth/session"

export default async function NewAdminUserPage() {
  const currentUser = await requireAdminUser()

  if (currentUser.role !== "admin") {
    return <AccessDenied />
  }

  return (
    <>
      <PageHeader
        title="New user"
        description="Add an internal staff user with an admin or manager role."
        actions={
          <Button variant="outline" render={<Link href="/admin/users" />}>
            Back to users
          </Button>
        }
      />
      <div className="p-4 sm:p-6">
        <CreateUserPanel />
      </div>
    </>
  )
}
