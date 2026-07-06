import { apiFetch } from "@/lib/api/client"
import type { AdminUser, StaffRole, UserStatus } from "@/lib/domain/users"

export type LoginAdminInput = {
  email: string
  password: string
}

export type LoginAdminResponse = {
  token: string
  user: AdminUser
}

export type UserFilters = {
  role?: StaffRole
  status?: UserStatus
}

export type CreateUserInput = {
  name: string
  email: string
  password: string
  role: StaffRole
  status?: UserStatus
}

export type UpdateUserInput = {
  name?: string
  email?: string
  role?: StaffRole
  status?: UserStatus
}

export type CategorySummary = {
  id: string
  name: string
  slug: string
  status: "active" | "inactive"
}

export type ProductSummary = {
  id: string
  name: string
  slug: string
  status: "draft" | "active" | "paused" | "archived"
  base_price: number
  created_at: string
  updated_at: string
}

export async function loginAdmin(input: LoginAdminInput) {
  return apiFetch<LoginAdminResponse>("/auth/login", {
    method: "POST",
    body: JSON.stringify(input),
  })
}

export async function getCurrentAdmin(token: string) {
  return apiFetch<AdminUser>("/admin/me", { token })
}

export async function listUsers(token: string, filters: UserFilters = {}) {
  return apiFetch<AdminUser[]>("/admin/users", {
    token,
    query: {
      role: filters.role,
      status: filters.status,
    },
  })
}

export async function getUser(token: string, id: string) {
  return apiFetch<AdminUser>(`/admin/users/${id}`, { token })
}

export async function createUser(token: string, input: CreateUserInput) {
  return apiFetch<AdminUser>("/admin/users", {
    method: "POST",
    token,
    body: JSON.stringify(input),
  })
}

export async function updateUser(
  token: string,
  id: string,
  input: UpdateUserInput
) {
  return apiFetch<AdminUser>(`/admin/users/${id}`, {
    method: "PUT",
    token,
    body: JSON.stringify(input),
  })
}

export async function updateUserPassword(
  token: string,
  id: string,
  password: string
) {
  return apiFetch<void>(`/admin/users/${id}/password`, {
    method: "PUT",
    token,
    body: JSON.stringify({ password }),
  })
}

export async function deactivateUser(token: string, id: string) {
  return apiFetch<void>(`/admin/users/${id}`, {
    method: "DELETE",
    token,
  })
}

export async function listCategories(token: string) {
  return apiFetch<CategorySummary[]>("/admin/categories", { token })
}

export async function listProducts(token: string) {
  return apiFetch<ProductSummary[]>("/admin/products", { token })
}
