import { apiFetch } from "@/lib/api/client"
import type {
  Category,
  CategoryStatus,
  Product,
  ProductStatus,
  ProductVariant,
} from "@/lib/domain/catalog"

// --- Categories API ---

export type CreateCategoryInput = {
  name: string
  slug?: string
  description?: string
  sort_order?: number
}

export type UpdateCategoryInput = {
  name?: string
  slug?: string
  description?: string
  sort_order?: number
  status?: CategoryStatus
}

export async function listCategories(token: string) {
  return apiFetch<Category[]>("/admin/categories", { token })
}

export async function getCategory(token: string, id: string) {
  return apiFetch<Category>(`/admin/categories/${id}`, { token })
}

export async function createCategory(token: string, input: CreateCategoryInput) {
  return apiFetch<Category>("/admin/categories", {
    method: "POST",
    token,
    body: JSON.stringify(input),
  })
}

export async function updateCategory(
  token: string,
  id: string,
  input: UpdateCategoryInput
) {
  return apiFetch<Category>(`/admin/categories/${id}`, {
    method: "PUT",
    token,
    body: JSON.stringify(input),
  })
}

export async function deleteCategory(token: string, id: string) {
  return apiFetch<void>(`/admin/categories/${id}`, {
    method: "DELETE",
    token,
  })
}

// --- Products API ---

export type CreateProductInput = {
  category_id: string
  name: string
  slug?: string
  description?: string
  base_price: number // in BDT integer
}

export type UpdateProductInput = {
  category_id?: string
  name?: string
  slug?: string
  description?: string
  base_price?: number
  status?: ProductStatus
}

export type ProductFilters = {
  category_id?: string
  status?: ProductStatus
}

export async function listProducts(token: string, filters: ProductFilters = {}) {
  return apiFetch<Product[]>("/admin/products", {
    token,
    query: {
      category_id: filters.category_id,
      status: filters.status,
    },
  })
}

export async function getProduct(token: string, id: string) {
  return apiFetch<Product>(`/admin/products/${id}`, { token })
}

export async function createProduct(token: string, input: CreateProductInput) {
  return apiFetch<Product>("/admin/products", {
    method: "POST",
    token,
    body: JSON.stringify(input),
  })
}

export async function updateProduct(
  token: string,
  id: string,
  input: UpdateProductInput
) {
  return apiFetch<Product>(`/admin/products/${id}`, {
    method: "PUT",
    token,
    body: JSON.stringify(input),
  })
}

export async function deleteProduct(token: string, id: string) {
  return apiFetch<void>(`/admin/products/${id}`, {
    method: "DELETE",
    token,
  })
}

// --- Variants API ---

export type CreateVariantInput = {
  size: string
  color_name: string
  color_hex?: string
  tshirt_type?: string
  price_override?: number | null
  stock_quantity?: number
}

export type UpdateVariantInput = {
  size?: string
  color_name?: string
  color_hex?: string
  tshirt_type?: string
  price_override?: number | null
  stock_quantity?: number
  active?: boolean
}

export async function listVariants(token: string, productId: string) {
  return apiFetch<ProductVariant[]>(`/admin/products/${productId}/variants`, {
    token,
  })
}

export async function createVariant(
  token: string,
  productId: string,
  input: CreateVariantInput
) {
  return apiFetch<ProductVariant>(`/admin/products/${productId}/variants`, {
    method: "POST",
    token,
    body: JSON.stringify(input),
  })
}

export async function updateVariant(
  token: string,
  id: string,
  input: UpdateVariantInput
) {
  return apiFetch<ProductVariant>(`/admin/variants/${id}`, {
    method: "PUT",
    token,
    body: JSON.stringify(input),
  })
}

export async function deleteVariant(token: string, id: string) {
  return apiFetch<void>(`/admin/variants/${id}`, {
    method: "DELETE",
    token,
  })
}
