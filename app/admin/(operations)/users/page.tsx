import {
  PencilIcon,
  PlusIcon,
  RotateCcwIcon,
  UserXIcon,
} from "lucide-react"
import Link from "next/link"

import { AccessDenied } from "@/components/admin/access-denied"
import { PageHeader } from "@/components/admin/page-header"
import {
  StaffRoleBadge,
  UserStatusBadge,
} from "@/components/admin/status-badge"
import { Button } from "@/components/ui/button"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { deactivateUserAction } from "@/features/users/actions/user-actions"
import { listUsers } from "@/lib/api/admin"
import { requireAdminToken, requireAdminUser } from "@/lib/auth/session"
import {
  STAFF_ROLES,
  USER_STATUSES,
  isStaffRole,
  isUserStatus,
  staffRoleLabels,
  userStatusLabels,
} from "@/lib/domain/users"
import { formatDateTime } from "@/lib/format/date"

type UsersPageProps = {
  searchParams: Promise<Record<string, string | string[] | undefined>>
}

function firstParam(value: string | string[] | undefined) {
  return Array.isArray(value) ? value[0] : value
}

const selectClassName =
  "h-8 rounded-lg border border-input bg-background px-2.5 py-1 text-sm outline-none transition-colors focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50"

export default async function AdminUsersPage({
  searchParams,
}: UsersPageProps) {
  const currentUser = await requireAdminUser()

  if (currentUser.role !== "admin") {
    return <AccessDenied />
  }

  const params = await searchParams
  const roleParam = firstParam(params.role)
  const statusParam = firstParam(params.status)
  const role = roleParam && isStaffRole(roleParam) ? roleParam : undefined
  const status =
    statusParam && isUserStatus(statusParam) ? statusParam : undefined
  const token = await requireAdminToken()
  const users = await listUsers(token, { role, status })

  return (
    <>
      <PageHeader
        title="Users"
        description="Create and maintain internal staff users. Roles are limited to admin and manager."
        actions={
          <Button render={<Link href="/admin/users/new" />}>
            <PlusIcon aria-hidden />
            New user
          </Button>
        }
      />

      <div className="grid gap-4 p-4 sm:p-6">
        <form className="flex flex-wrap items-end gap-3" action="/admin/users">
          <label className="grid gap-1 text-sm">
            <span className="font-medium">Role</span>
            <select
              name="role"
              defaultValue={role ?? ""}
              className={selectClassName}
            >
              <option value="">All roles</option>
              {STAFF_ROLES.map((option) => (
                <option key={option} value={option}>
                  {staffRoleLabels[option]}
                </option>
              ))}
            </select>
          </label>
          <label className="grid gap-1 text-sm">
            <span className="font-medium">Status</span>
            <select
              name="status"
              defaultValue={status ?? ""}
              className={selectClassName}
            >
              <option value="">All statuses</option>
              {USER_STATUSES.map((option) => (
                <option key={option} value={option}>
                  {userStatusLabels[option]}
                </option>
              ))}
            </select>
          </label>
          <Button type="submit" variant="outline">
            Apply filters
          </Button>
          <Button variant="ghost" render={<Link href="/admin/users" />}>
            <RotateCcwIcon aria-hidden />
            Reset
          </Button>
        </form>

        <div className="overflow-hidden rounded-xl border border-border/60 shadow-sm bg-card">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Name</TableHead>
                <TableHead>Email</TableHead>
                <TableHead>Role</TableHead>
                <TableHead>Status</TableHead>
                <TableHead>Last login</TableHead>
                <TableHead className="text-right">Next action</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {users.map((user) => (
                <TableRow key={user.id}>
                  <TableCell className="font-medium">{user.name}</TableCell>
                  <TableCell>{user.email}</TableCell>
                  <TableCell>
                    <StaffRoleBadge role={user.role} />
                  </TableCell>
                  <TableCell>
                    <UserStatusBadge status={user.status} />
                  </TableCell>
                  <TableCell>{formatDateTime(user.last_login_at)}</TableCell>
                  <TableCell>
                    <div className="flex justify-end gap-2">
                      <Button
                        variant="outline"
                        size="sm"
                        render={<Link href={`/admin/users/${user.id}/edit`} />}
                      >
                        <PencilIcon aria-hidden />
                        Edit
                      </Button>
                      <form action={deactivateUserAction.bind(null, user.id)}>
                        <Button
                          type="submit"
                          variant="destructive"
                          size="sm"
                          disabled={
                            user.status === "inactive" ||
                            user.id === currentUser.id
                          }
                        >
                          <UserXIcon aria-hidden />
                          Deactivate
                        </Button>
                      </form>
                    </div>
                  </TableCell>
                </TableRow>
              ))}

              {users.length === 0 && (
                <TableRow>
                  <TableCell
                    colSpan={6}
                    className="h-24 text-center text-muted-foreground"
                  >
                    No users match the current filters.
                  </TableCell>
                </TableRow>
              )}
            </TableBody>
          </Table>
        </div>
      </div>
    </>
  )
}
