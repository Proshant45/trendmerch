import Link from "next/link"

import { AccessDenied } from "@/components/admin/access-denied"
import { PageHeader } from "@/components/admin/page-header"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { createUserAction } from "@/features/users/actions/user-actions"
import { UserForm } from "@/features/users/components/user-form"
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
        <Card className="max-w-2xl rounded-md">
          <CardHeader>
            <CardTitle>Staff account</CardTitle>
          </CardHeader>
          <CardContent>
            <UserForm action={createUserAction} mode="create" />
          </CardContent>
        </Card>
      </div>
    </>
  )
}
