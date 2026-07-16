export const STAFF_ROLES = ["admin", "manager"] as const
export const USER_STATUSES = ["active", "inactive"] as const

export type StaffRole = (typeof STAFF_ROLES)[number]
export type UserStatus = (typeof USER_STATUSES)[number]

export type AdminUser = {
  id: string
  name: string
  email: string
  role: StaffRole
  status: UserStatus
  last_login_at?: string | null
  permissions?: string[]
}

export const staffRoleLabels: Record<StaffRole, string> = {
  admin: "Admin",
  manager: "Manager",
}

export const userStatusLabels: Record<UserStatus, string> = {
  active: "Active",
  inactive: "Inactive",
}

export function isStaffRole(value: string): value is StaffRole {
  return STAFF_ROLES.includes(value as StaffRole)
}

export function isUserStatus(value: string): value is UserStatus {
  return USER_STATUSES.includes(value as UserStatus)
}
