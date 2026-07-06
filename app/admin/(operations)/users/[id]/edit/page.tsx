import { notFound } from "next/navigation"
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
import {
  updateUserAction,
  updateUserPasswordAction,
} from "@/features/users/actions/user-actions"
import { PasswordForm } from "@/features/users/components/password-form"
import { UserForm } from "@/features/users/components/user-form"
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
      <div className="grid max-w-3xl gap-4 p-4 sm:p-6">
        <Card className="rounded-md">
          <CardHeader>
            <CardTitle>Staff account</CardTitle>
          </CardHeader>
          <CardContent>
            <UserForm
              action={updateUserAction.bind(null, user.id)}
              user={user}
              mode="edit"
            />
          </CardContent>
        </Card>

        <Card className="rounded-md">
          <CardHeader>
            <CardTitle>Password</CardTitle>
          </CardHeader>
          <CardContent>
            <PasswordForm
              action={updateUserPasswordAction.bind(null, user.id)}
            />
          </CardContent>
        </Card>
      </div>
    </>
  )
}
