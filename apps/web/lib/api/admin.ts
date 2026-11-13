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
  parent_category_id?: string | null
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

// --- Customer Management API ---

import type { CustomerProfile } from "@/lib/domain/orders"

export type CustomerFilters = {
  search?: string
  page?: number
  limit?: number
}

export type UpdateCustomerInput = {
  name?: string
  email?: string
  default_district?: string
  default_area?: string
  default_address?: string
  notes?: string
}

export async function listCustomers(token: string, filters: CustomerFilters = {}) {
  const res = await apiFetch<{ data: CustomerProfile[]; total: number; page: number; limit: number }>(
    "/admin/customers",
    {
      token,
      query: {
        search: filters.search,
        page: filters.page?.toString(),
        limit: filters.limit?.toString(),
      },
    }
  )

  return {
    customers: res.data || [],
    total: res.total || 0,
    page: res.page || 1,
    limit: res.limit || 10,
  }
}

export async function getCustomer(token: string, id: string) {
  return apiFetch<CustomerProfile>(`/admin/customers/${id}`, { token })
}

export async function updateCustomer(
  token: string,
  id: string,
  input: UpdateCustomerInput
) {
  return apiFetch<CustomerProfile>(`/admin/customers/${id}`, {
    method: "PUT",
    token,
    body: JSON.stringify(input),
  })
}

export async function deleteCustomer(token: string, id: string) {
  return apiFetch<void>(`/admin/customers/${id}`, {
    method: "DELETE",
    token,
  })
}

// --- Customer Reviews Moderation ---

export type AdminReview = {
  id: string
  product_id?: string
  customer_id: string
  customer_name: string
  location?: string
  rating: number
  comment: string
  status: "pending" | "approved" | "rejected"
  created_at: string
  updated_at: string
}

export type AdminListReviewsResponse = {
  total: number
  page: number
  limit: number
  data: AdminReview[]
}

export async function listAdminProductReviews(
  token: string,
  status?: string,
  page = 1,
  limit = 20
) {
  return apiFetch<AdminListReviewsResponse>("/admin/product-reviews", {
    token,
    query: {
      status,
      page: page.toString(),
      limit: limit.toString(),
    },
  })
}

export async function listAdminServiceReviews(
  token: string,
  status?: string,
  page = 1,
  limit = 20
) {
  return apiFetch<AdminListReviewsResponse>("/admin/service-reviews", {
    token,
    query: {
      status,
      page: page.toString(),
      limit: limit.toString(),
    },
  })
}

export async function updateProductReviewStatus(
  token: string,
  id: string,
  status: "approved" | "rejected" | "pending"
) {
  return apiFetch<{ message: string }>(`/admin/product-reviews/${id}/status`, {
    method: "PUT",
    token,
    body: JSON.stringify({ status }),
  })
}

export async function updateServiceReviewStatus(
  token: string,
  id: string,
  status: "approved" | "rejected" | "pending"
) {
  return apiFetch<{ message: string }>(`/admin/service-reviews/${id}/status`, {
    method: "PUT",
    token,
    body: JSON.stringify({ status }),
  })
}