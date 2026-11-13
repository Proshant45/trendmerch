import { apiFetch } from "@/lib/api/client"
import type {
  Category,
  CategoryStatus,
  Product,
  ProductImage,
  ProductImageType,
  ProductStatus,
  ProductVariant,
  ProductOption,
  ProductContentSection,
  ProductSpecification,
  ProductSale,
} from "@/lib/domain/catalog"

// --- Categories API ---

export type CreateCategoryInput = {
  name: string
  slug?: string
  description?: string
  sort_order?: number
  parent_category_id?: string | null
}

export type UpdateCategoryInput = {
  name?: string
  slug?: string
  description?: string
  sort_order?: number
  status?: CategoryStatus
  parent_category_id?: string | null
}

export type SetCategoryImageInput = {
  object_key: string
  url: string
  alt_text?: string
}

export async function listCategories(token: string) {
  return apiFetch<Category[]>("/admin/categories", { token })
}

export async function getCategory(token: string, id: string) {
  return apiFetch<Category>(`/admin/categories/${id}`, { token })
}

export async function createCategory(
  token: string,
  input: CreateCategoryInput,
) {
  return apiFetch<Category>("/admin/categories", {
    method: "POST",
    token,
    body: JSON.stringify(input),
  })
}

export async function updateCategory(
  token: string,
  id: string,
  input: UpdateCategoryInput,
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

export async function createCategoryImageUploadURL(
  token: string,
  categoryId: string,
  input: CreateImageUploadURLInput,
) {
  return apiFetch<ImageUploadURLResponse>(`/admin/categories/${categoryId}/image/upload-url`, {
    method: "POST",
    token,
    body: JSON.stringify(input),
  })
}

export async function setCategoryImage(token: string, categoryId: string, input: SetCategoryImageInput) {
  return apiFetch<Category>(`/admin/categories/${categoryId}/image`, {
    method: "PUT",
    token,
    body: JSON.stringify(input),
  })
}

export async function deleteCategoryImage(token: string, categoryId: string) {
  return apiFetch<Category>(`/admin/categories/${categoryId}/image`, {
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
  short_description?: string
  long_description?: string
  base_price: number // integer poisha
}

export type UpdateVariantMerchandisingInput = {
  price_override?: number | null
  shipping_weight_grams?: number | null
  active?: boolean
}

export async function updateVariantMerchandising(
  token: string,
  variantId: string,
  input: UpdateVariantMerchandisingInput,
) {
  return apiFetch<ProductVariant>(`/admin/variants/${variantId}/merchandising`, {
    method: "PUT",
    token,
    body: JSON.stringify(input),
  })
}

export async function updateProductVariantsShippingWeight(token: string, productId: string, shippingWeightGrams: number) {
  return apiFetch<void>(`/admin/products/${productId}/variants/shipping-weight`, {
    method: "PUT",
    token,
    body: JSON.stringify({ shipping_weight_grams: shippingWeightGrams }),
  })
}

export async function setProductSellingMode(
  token: string,
  productId: string,
  sellingMode: "ready_stock" | "unavailable",
) {
  return apiFetch<Product>(`/admin/products/${productId}/selling-mode`, {
    method: "PUT",
    token,
    body: JSON.stringify({ selling_mode: sellingMode }),
  })
}

export type UpdateProductInput = {
  category_id?: string
  name?: string
  slug?: string
  description?: string
  short_description?: string
  long_description?: string
  base_price?: number
  status?: ProductStatus
}

export type ProductContentSectionInput = Omit<ProductContentSection, "id">
export type UpdateProductContentSectionInput = Omit<ProductContentSectionInput, "sort_order">
export type ProductSaleInput = Omit<ProductSale, "id">

export async function listProductContentSections(token: string, productId: string) {
  return apiFetch<ProductContentSection[]>(`/admin/products/${productId}/content-sections`, { token })
}

export async function createProductContentSection(token: string, productId: string, input: ProductContentSectionInput) {
  return apiFetch<ProductContentSection>(`/admin/products/${productId}/content-sections`, { method: "POST", token, body: JSON.stringify(input) })
}

export async function updateProductContentSection(token: string, id: string, input: UpdateProductContentSectionInput) {
  return apiFetch<ProductContentSection>(`/admin/product-content-sections/${id}`, { method: "PUT", token, body: JSON.stringify(input) })
}

export async function reorderProductContentSections(token: string, productId: string, sectionIds: string[]) {
  return apiFetch<ProductContentSection[]>(`/admin/products/${productId}/content-sections/order`, { method: "PUT", token, body: JSON.stringify({ section_ids: sectionIds }) })
}

export async function deleteProductContentSection(token: string, id: string) {
  return apiFetch<void>(`/admin/product-content-sections/${id}`, { method: "DELETE", token })
}

export type ProductSpecificationInput = {
  label: string
  value: string
  sort_order: number
}

export async function listProductSpecifications(token: string, productId: string) {
  return apiFetch<ProductSpecification[]>(`/admin/products/${productId}/specifications`, { token })
}

export async function createProductSpecification(token: string, productId: string, input: ProductSpecificationInput) {
  return apiFetch<ProductSpecification>(`/admin/products/${productId}/specifications`, { method: "POST", token, body: JSON.stringify(input) })
}

export async function updateProductSpecification(token: string, id: string, input: Omit<ProductSpecificationInput, "sort_order">) {
  return apiFetch<ProductSpecification>(`/admin/product-specifications/${id}`, { method: "PUT", token, body: JSON.stringify(input) })
}

export async function reorderProductSpecifications(token: string, productId: string, specificationIds: string[]) {
  return apiFetch<ProductSpecification[]>(`/admin/products/${productId}/specifications/order`, { method: "PUT", token, body: JSON.stringify({ specification_ids: specificationIds }) })
}

export async function deleteProductSpecification(token: string, id: string) {
  return apiFetch<void>(`/admin/product-specifications/${id}`, { method: "DELETE", token })
}

export async function listProductSales(token: string, productId: string) {
  return apiFetch<ProductSale[]>(`/admin/products/${productId}/sales`, { token })
}

export async function createProductSale(token: string, input: ProductSaleInput) {
  return apiFetch<ProductSale>("/admin/product-sales", { method: "POST", token, body: JSON.stringify(input) })
}

export async function updateProductSale(token: string, id: string, input: ProductSaleInput) {
  return apiFetch<ProductSale>(`/admin/product-sales/${id}`, { method: "PUT", token, body: JSON.stringify(input) })
}

export async function deleteProductSale(token: string, id: string) {
  return apiFetch<void>(`/admin/product-sales/${id}`, { method: "DELETE", token })
}

export type ProductFilters = {
  category_id?: string
  status?: ProductStatus
}

export async function listProducts(
  token: string,
  filters: ProductFilters = {},
) {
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
  input: UpdateProductInput,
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

// --- Product Images API ---

export type CreateImageUploadURLInput = {
  filename: string
  content_type: string
  content_length: number
}

export type ImageUploadURLResponse = {
  object_key: string
  upload_url: string
  public_url: string
  expires_at: string
}

export type CreateProductImageInput = {
  object_key: string
  url: string
  alt_text?: string
  image_type: ProductImageType
  sort_order?: number
  is_primary?: boolean
}

export type UpdateProductImageInput = {
  alt_text?: string
  image_type?: ProductImageType
  sort_order?: number
  is_primary?: boolean
}

export async function createImageUploadURL(
  token: string,
  productId: string,
  input: CreateImageUploadURLInput,
) {
  return apiFetch<ImageUploadURLResponse>(
    `/admin/products/${productId}/images/upload-url`,
    {
      method: "POST",
      token,
      body: JSON.stringify(input),
    },
  )
}

export async function createProductImage(
  token: string,
  productId: string,
  input: CreateProductImageInput,
) {
  return apiFetch<ProductImage>(`/admin/products/${productId}/images`, {
    method: "POST",
    token,
    body: JSON.stringify(input),
  })
}

export async function listProductImages(token: string, productId: string) {
  return apiFetch<ProductImage[]>(`/admin/products/${productId}/images`, {
    token,
  })
}

export async function updateProductImage(
  token: string,
  id: string,
  input: UpdateProductImageInput,
) {
  return apiFetch<ProductImage>(`/admin/images/${id}`, {
    method: "PUT",
    token,
    body: JSON.stringify(input),
  })
}

export async function deleteProductImage(token: string, id: string) {
  return apiFetch<void>(`/admin/images/${id}`, {
    method: "DELETE",
    token,
  })
}

export type ProductOptionInput = {
  id?: string
  name: string
  presentation_type: "text" | "color" | "image"
  sort_order: number
  values: Array<{
    id?: string
    label: string
    swatch_hex?: string
    image_url?: string
    sort_order: number
  }>
}

export type ConfigureProductOptionsResponse = {
  options: ProductOption[]
  variants: ProductVariant[]
}

export async function configureProductOptions(
  token: string,
  productId: string,
  options: ProductOptionInput[],
) {
  return apiFetch<ConfigureProductOptionsResponse>(
    `/admin/products/${productId}/options`,
    {
      method: "PUT",
      token,
      body: JSON.stringify({ options }),
    },
  )
}
