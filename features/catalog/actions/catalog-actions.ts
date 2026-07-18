"use server"

import { revalidatePath } from "next/cache"
import { redirect } from "next/navigation"
import * as z from "zod"

import { ApiError } from "@/lib/api/client"
import {
  createProduct,
  updateProduct,
  deleteProduct,
  createCategory,
  updateCategory,
  deleteCategory,
  createImageUploadURL,
  createProductImage,
  updateProductImage,
  deleteProductImage,
  type CreateProductImageInput,
  type ImageUploadURLResponse,
  type UpdateProductImageInput,
  configureProductOptions,
  updateProductVariantsShippingWeight,
  updateVariantMerchandising,
  setProductSellingMode,
  type ProductOptionInput,
  createCategoryImageUploadURL,
  setCategoryImage,
  deleteCategoryImage,
  type SetCategoryImageInput,
  createProductContentSection,
  updateProductContentSection,
  reorderProductContentSections,
  deleteProductContentSection,
  createProductSpecification,
  updateProductSpecification,
  reorderProductSpecifications,
  deleteProductSpecification,
  createProductSale,
  updateProductSale,
  deleteProductSale,
} from "@/lib/api/catalog"
import { requireAdminToken } from "@/lib/auth/session"
import { revalidateStorefrontDiscovery } from "@/lib/storefront/cache"
import {
  CATEGORY_STATUSES,
  PRODUCT_IMAGE_TYPES,
  PRODUCT_STATUSES,
  type ProductImage,
} from "@/lib/domain/catalog"
import type { CatalogFormState } from "@/features/catalog/catalog-form-state"
import { takaToPoisha } from "@/lib/format/money"

const baseProductSchema = z.object({
  category_id: z.string().uuid("Please select a valid category."),
  name: z.string().trim().min(1, "Name is required."),
  slug: z.string().trim().min(1, "Slug is required."),
  short_description: z.string().trim().optional(),
  long_description: z.string().trim().optional(),
  base_price: z.preprocess(
    (val) => (val === "" ? undefined : Number(val)),
    z.number().int().min(0, "Base price must be a non-negative integer BDT."),
  ),
})

const updateProductSchema = z.object({
  category_id: z.string().uuid("Please select a valid category.").optional(),
  name: z.string().trim().min(1, "Name is required.").optional(),
  slug: z.string().trim().min(1, "Slug is required.").optional(),
  short_description: z.string().trim().optional(),
  long_description: z.string().trim().optional(),
  base_price: z.preprocess(
    (val) => (val === "" || val === null ? undefined : Number(val)),
    z
      .number()
      .int()
      .min(0, "Base price must be a non-negative integer BDT.")
      .optional(),
  ),
  status: z.enum(PRODUCT_STATUSES).optional(),
})

type CatalogActionResult<T> =
  { ok: true; data: T } | { ok: false; message: string; status?: number }

function apiMessage(error: unknown, fallback: string) {
  if (error instanceof ApiError) {
    return error.message
  }
  return fallback
}

export async function setProductSellingModeAction(
  productId: string,
  sellingMode: "ready_stock" | "unavailable",
): Promise<CatalogActionResult<null>> {
  const token = await requireAdminToken()
  try {
    await setProductSellingMode(token, productId, sellingMode)
    revalidatePath("/admin/products")
    revalidatePath(`/admin/products/${productId}`)
    revalidatePath("/shop")
    revalidateStorefrontDiscovery({ seo: true })
    return { ok: true, data: null }
  } catch (error) {
    return apiActionError(error, "Could not update storefront availability.")
  }
}

function apiActionError(error: unknown, fallback: string) {
  if (error instanceof ApiError) {
    return { ok: false as const, message: error.message, status: error.status }
  }

  return { ok: false as const, message: fallback }
}

export async function createProductAction(
  _state: CatalogFormState,
  formData: FormData,
): Promise<CatalogFormState> {
  const parsed = baseProductSchema.safeParse({
    category_id: formData.get("category_id"),
    name: formData.get("name"),
    slug: formData.get("slug"),
    short_description: formData.get("short_description"),
    long_description: formData.get("long_description"),
    base_price: formData.get("base_price"),
  })

  if (!parsed.success) {
    return {
      message: "Check the highlighted fields.",
      fieldErrors: parsed.error.flatten().fieldErrors,
    }
  }

  const token = await requireAdminToken()
  let productId: string

  try {
    const product = await createProduct(token, { ...parsed.data, base_price: takaToPoisha(parsed.data.base_price) })
    productId = product.id
  } catch (error) {
    return {
      message: apiMessage(error, "Could not create product."),
    }
  }

  revalidatePath("/admin/products")
  revalidateStorefrontDiscovery({ seo: true })
  redirect(`/admin/products/${productId}`)
}

export async function updateProductAction(
  productId: string,
  _state: CatalogFormState,
  formData: FormData,
): Promise<CatalogFormState> {
  const parsed = updateProductSchema.safeParse({
    category_id: formData.get("category_id"),
    name: formData.get("name"),
    slug: formData.get("slug"),
    short_description: formData.get("short_description"),
    long_description: formData.get("long_description"),
    base_price: formData.get("base_price"),
    status: formData.get("status"),
  })

  if (!parsed.success) {
    return {
      message: "Check the highlighted fields.",
      fieldErrors: parsed.error.flatten().fieldErrors,
    }
  }

  const token = await requireAdminToken()

  try {
    await updateProduct(token, productId, { ...parsed.data, base_price: parsed.data.base_price === undefined ? undefined : takaToPoisha(parsed.data.base_price) })
  } catch (error) {
    return {
      message: apiMessage(error, "Could not update product."),
    }
  }

  revalidatePath("/admin/products")
  revalidatePath(`/admin/products/${productId}`)
  revalidateStorefrontDiscovery({ seo: true })
  return {
    message: "Product updated successfully.",
    ok: true,
  }
}

const variantMerchandisingSchema = z.object({
  price_override: z.number().int().min(0).nullable(),
  shipping_weight_grams: z.number().int().positive().nullable(),
  active: z.boolean(),
})

export async function updateVariantMerchandisingAction(
  productId: string,
  variantId: string,
  input: unknown,
): Promise<CatalogActionResult<null>> {
  const parsed = variantMerchandisingSchema.safeParse(input)
  if (!parsed.success) return { ok: false, message: "Use whole taka for price and whole grams greater than zero for weight, or leave either field blank." }
  const token = await requireAdminToken()
  try {
    await updateVariantMerchandising(token, variantId, {
      price_override: parsed.data.price_override === null ? null : takaToPoisha(parsed.data.price_override),
      shipping_weight_grams: parsed.data.shipping_weight_grams,
      active: parsed.data.active,
    })
    revalidatePath(`/admin/products/${productId}`)
    revalidatePath("/admin/variants")
    revalidatePath("/admin/inventory")
    return { ok: true, data: null }
  } catch (error) {
    return apiActionError(error, "Could not update variant.")
  }
}

const productVariantsShippingWeightSchema = z.number().int().positive()

export async function updateProductVariantsShippingWeightAction(
  productId: string,
  input: unknown,
): Promise<CatalogActionResult<null>> {
  const parsed = productVariantsShippingWeightSchema.safeParse(input)
  if (!parsed.success) return { ok: false, message: "Enter a positive whole-number weight in grams." }
  const token = await requireAdminToken()
  try {
    await updateProductVariantsShippingWeight(token, productId, parsed.data)
    revalidatePath(`/admin/products/${productId}`)
    revalidatePath("/admin/variants")
    revalidatePath("/admin/inventory")
    return { ok: true, data: null }
  } catch (error) {
    return apiActionError(error, "Could not update variant weights.")
  }
}

export async function deleteProductAction(productId: string) {
  const token = await requireAdminToken()
  await deleteProduct(token, productId)
  revalidatePath("/admin/products")
  redirect("/admin/products")
}

const contentSectionSchema = z.object({
  section_type: z.string().trim().min(1), title: z.string().trim().min(1), body: z.string().trim().min(1), sort_order: z.number().int().min(0),
})

export async function saveProductContentSectionAction(productId: string, sectionId: string | null, input: unknown): Promise<CatalogActionResult<null>> {
  const parsed = contentSectionSchema.safeParse(input)
  if (!parsed.success) return { ok: false, message: "Complete the section type, title, and content." }
  const token = await requireAdminToken()
  try {
    if (sectionId) {
      await updateProductContentSection(token, sectionId, { section_type: parsed.data.section_type, title: parsed.data.title, body: parsed.data.body })
    } else {
      await createProductContentSection(token, productId, parsed.data)
    }
    revalidatePath(`/admin/products/${productId}`)
    return { ok: true, data: null }
  } catch (error) { return apiActionError(error, "Could not save product content.") }
}

export async function reorderProductContentSectionsAction(productId: string, sectionIds: string[]): Promise<CatalogActionResult<null>> {
  const token = await requireAdminToken()
  try { await reorderProductContentSections(token, productId, sectionIds); revalidatePath(`/admin/products/${productId}`); return { ok: true, data: null } }
  catch (error) { return apiActionError(error, "Could not reorder product content.") }
}

export async function deleteProductContentSectionAction(productId: string, sectionId: string): Promise<CatalogActionResult<null>> {
  const token = await requireAdminToken()
  try { await deleteProductContentSection(token, sectionId); revalidatePath(`/admin/products/${productId}`); return { ok: true, data: null } }
  catch (error) { return apiActionError(error, "Could not delete product content.") }
}

const productSpecificationSchema = z.object({
  label: z.string().trim().min(1).max(80),
  value: z.string().trim().min(1).max(500),
  sort_order: z.number().int().min(0),
})

export async function saveProductSpecificationAction(productId: string, specificationId: string | null, input: unknown): Promise<CatalogActionResult<null>> {
  const parsed = productSpecificationSchema.safeParse(input)
  if (!parsed.success) return { ok: false, message: "Enter a label up to 80 characters and a value up to 500 characters." }
  const token = await requireAdminToken()
  try {
    if (specificationId) {
      await updateProductSpecification(token, specificationId, { label: parsed.data.label, value: parsed.data.value })
    } else {
      await createProductSpecification(token, productId, parsed.data)
    }
    revalidatePath(`/admin/products/${productId}`)
    revalidatePath(`/products`)
    return { ok: true, data: null }
  } catch (error) { return apiActionError(error, "Could not save product specification.") }
}

export async function reorderProductSpecificationsAction(productId: string, specificationIds: string[]): Promise<CatalogActionResult<null>> {
  const token = await requireAdminToken()
  try {
    await reorderProductSpecifications(token, productId, specificationIds)
    revalidatePath(`/admin/products/${productId}`)
    return { ok: true, data: null }
  } catch (error) { return apiActionError(error, "Could not reorder product specifications.") }
}

export async function deleteProductSpecificationAction(productId: string, specificationId: string): Promise<CatalogActionResult<null>> {
  const token = await requireAdminToken()
  try {
    await deleteProductSpecification(token, specificationId)
    revalidatePath(`/admin/products/${productId}`)
    revalidatePath(`/products`)
    return { ok: true, data: null }
  } catch (error) { return apiActionError(error, "Could not delete product specification.") }
}

const productSaleSchema = z.object({
  product_id: z.string().uuid(), variant_id: z.string().uuid().nullable().optional(), sale_price: z.number().int().min(0), label: z.string().trim(),
  starts_at: z.string().datetime(), ends_at: z.string().datetime(), active: z.boolean(),
})

export async function saveProductSaleAction(productId: string, saleId: string | null, input: unknown): Promise<CatalogActionResult<null>> {
  const parsed = productSaleSchema.safeParse(input)
  if (!parsed.success) return { ok: false, message: "Enter a valid lower sale price and sales window." }
  const token = await requireAdminToken()
  const payload = { ...parsed.data, sale_price: takaToPoisha(parsed.data.sale_price) }
  try {
    if (saleId) await updateProductSale(token, saleId, payload)
    else await createProductSale(token, payload)
    revalidatePath(`/admin/products/${productId}`); revalidatePath("/shop")
    return { ok: true, data: null }
  } catch (error) { return apiActionError(error, "Could not save product sale.") }
}

export async function deleteProductSaleAction(productId: string, saleId: string): Promise<CatalogActionResult<null>> {
  const token = await requireAdminToken()
  try { await deleteProductSale(token, saleId); revalidatePath(`/admin/products/${productId}`); revalidatePath("/shop"); return { ok: true, data: null } }
  catch (error) { return apiActionError(error, "Could not delete product sale.") }
}

// --- Product Image Actions ---

const imageUploadURLSchema = z.object({
  filename: z.string().trim().min(1, "Filename is required."),
  content_type: z.enum(["image/jpeg", "image/png", "image/webp", "image/gif"]),
  content_length: z
    .number()
    .int()
    .positive()
    .max(5 * 1024 * 1024),
})

const createProductImageSchema = z.object({
  object_key: z.string().trim().min(1, "Object key is required."),
  url: z.string().trim().min(1, "Image URL is required."),
  alt_text: z.string().trim().optional(),
  image_type: z.enum(PRODUCT_IMAGE_TYPES),
  sort_order: z.number().int().min(0).optional(),
  is_primary: z.boolean().optional(),
})

const updateProductImageSchema = z.object({
  alt_text: z.string().trim().optional(),
  image_type: z.enum(PRODUCT_IMAGE_TYPES).optional(),
  sort_order: z.number().int().min(0).optional(),
  is_primary: z.boolean().optional(),
})

export async function requestProductImageUploadURLAction(
  productId: string,
  input: unknown,
): Promise<CatalogActionResult<ImageUploadURLResponse>> {
  const parsed = imageUploadURLSchema.safeParse(input)

  if (!parsed.success) {
    return { ok: false, message: "Check the selected image file." }
  }

  const token = await requireAdminToken()

  try {
    const upload = await createImageUploadURL(token, productId, parsed.data)
    return { ok: true, data: upload }
  } catch (error) {
    return apiActionError(error, "Could not prepare image upload.")
  }
}

export async function createProductImageAction(
  productId: string,
  input: CreateProductImageInput,
): Promise<CatalogActionResult<ProductImage>> {
  const parsed = createProductImageSchema.safeParse(input)

  if (!parsed.success) {
    return { ok: false, message: "Check the image metadata." }
  }

  const token = await requireAdminToken()

  try {
    const image = await createProductImage(token, productId, parsed.data)
    revalidatePath(`/admin/products/${productId}`)
    return { ok: true, data: image }
  } catch (error) {
    return apiActionError(error, "Could not save product image.")
  }
}

export async function updateProductImageAction(
  productId: string,
  imageId: string,
  input: UpdateProductImageInput,
): Promise<CatalogActionResult<ProductImage>> {
  const parsed = updateProductImageSchema.safeParse(input)

  if (!parsed.success) {
    return { ok: false, message: "Check the image metadata." }
  }

  const token = await requireAdminToken()

  try {
    const image = await updateProductImage(token, imageId, parsed.data)
    revalidatePath(`/admin/products/${productId}`)
    return { ok: true, data: image }
  } catch (error) {
    return apiActionError(error, "Could not update product image.")
  }
}

export async function deleteProductImageAction(
  productId: string,
  imageId: string,
): Promise<CatalogActionResult<null>> {
  const token = await requireAdminToken()

  try {
    await deleteProductImage(token, imageId)
    revalidatePath(`/admin/products/${productId}`)
    return { ok: true, data: null }
  } catch (error) {
    return apiActionError(error, "Could not delete product image.")
  }
}

// --- Categories Actions ---

const categorySchema = z.object({
  name: z.string().trim().min(1, "Name is required."),
  slug: z.string().trim().min(1, "Slug is required."),
  description: z.string().trim().optional(),
  sort_order: z.preprocess(
    (val) => (val === "" || val === null ? 0 : Number(val)),
    z.number().int().min(0, "Sort order must be a non-negative integer."),
  ),
  parent_category_id: z.preprocess(
    (val) => (val === "" || val === "null" || val === undefined || val === null ? null : val),
    z.string().uuid("Please select a valid parent category.").nullable(),
  ),
})

const updateCategorySchema = z.object({
  name: z.string().trim().min(1, "Name is required.").optional(),
  slug: z.string().trim().min(1, "Slug is required.").optional(),
  description: z.string().trim().optional(),
  sort_order: z.preprocess(
    (val) => (val === "" || val === null ? undefined : Number(val)),
    z
      .number()
      .int()
      .min(0, "Sort order must be a non-negative integer.")
      .optional(),
  ),
  status: z.enum(CATEGORY_STATUSES).optional(),
  parent_category_id: z.preprocess(
    (val) => (val === "" || val === "null" || val === undefined || val === null ? null : val),
    z.string().uuid("Please select a valid parent category.").nullable(),
  ).optional(),
})

export async function createCategoryAction(
  _state: CatalogFormState,
  formData: FormData,
): Promise<CatalogFormState> {
  const parsed = categorySchema.safeParse({
    name: formData.get("name"),
    slug: formData.get("slug"),
    description: formData.get("description"),
    sort_order: formData.get("sort_order"),
    parent_category_id: formData.get("parent_category_id"),
  })

  if (!parsed.success) {
    return {
      message: "Check the highlighted fields.",
      fieldErrors: parsed.error.flatten().fieldErrors,
    }
  }

  const token = await requireAdminToken()

  try {
    await createCategory(token, parsed.data)
  } catch (error) {
    return {
      message: apiMessage(error, "Could not create category."),
    }
  }

  revalidatePath("/admin/categories")
  revalidatePath("/admin/products")
  return {
    message: "Category created successfully.",
    ok: true,
  }
}

export async function updateCategoryAction(
  categoryId: string,
  _state: CatalogFormState,
  formData: FormData,
): Promise<CatalogFormState> {
  const parsed = updateCategorySchema.safeParse({
    name: formData.get("name"),
    slug: formData.get("slug"),
    description: formData.get("description"),
    sort_order: formData.get("sort_order"),
    status: formData.get("status"),
    parent_category_id: formData.get("parent_category_id"),
  })

  if (!parsed.success) {
    return {
      message: "Check the highlighted fields.",
      fieldErrors: parsed.error.flatten().fieldErrors,
    }
  }

  const token = await requireAdminToken()

  try {
    await updateCategory(token, categoryId, parsed.data)
  } catch (error) {
    return {
      message: apiMessage(error, "Could not update category."),
    }
  }

  revalidatePath("/admin/categories")
  revalidatePath("/admin/products")
  return {
    message: "Category updated successfully.",
    ok: true,
  }
}

export async function deleteCategoryAction(categoryId: string) {
  const token = await requireAdminToken()
  await deleteCategory(token, categoryId)
  revalidatePath("/admin/categories")
  revalidatePath("/admin/products")
}

export async function requestCategoryImageUploadURLAction(categoryId: string, input: unknown): Promise<CatalogActionResult<ImageUploadURLResponse>> {
  const parsed = imageUploadURLSchema.safeParse(input)
  if (!parsed.success) return { ok: false, message: "Check the selected image file." }
  const token = await requireAdminToken()
  try {
    return { ok: true, data: await createCategoryImageUploadURL(token, categoryId, parsed.data) }
  } catch (error) {
    return apiActionError(error, "Could not prepare category image upload.")
  }
}

export async function setCategoryImageAction(categoryId: string, input: SetCategoryImageInput) {
  const parsed = z.object({ object_key: z.string().min(1), url: z.string().min(1), alt_text: z.string().optional() }).safeParse(input)
  if (!parsed.success) return { ok: false as const, message: "Check the category image metadata." }
  const token = await requireAdminToken()
  try {
    const category = await setCategoryImage(token, categoryId, parsed.data)
    revalidatePath("/")
    revalidatePath("/admin/categories")
    return { ok: true as const, data: category }
  } catch (error) {
    return apiActionError(error, "Could not save category image.")
  }
}

export async function deleteCategoryImageAction(categoryId: string) {
  const token = await requireAdminToken()
  try {
    const category = await deleteCategoryImage(token, categoryId)
    revalidatePath("/")
    revalidatePath("/admin/categories")
    return { ok: true as const, data: category }
  } catch (error) {
    return apiActionError(error, "Could not remove category image.")
  }
}

const productOptionsSchema = z.array(z.object({
  id: z.string().uuid().optional(),
  name: z.string().trim().min(1),
  presentation_type: z.enum(["text", "color", "image"]),
  sort_order: z.number().int().min(0),
  values: z.array(z.object({
    id: z.string().uuid().optional(),
    label: z.string().trim().min(1),
    swatch_hex: z.string().trim().optional(),
    image_url: z.string().trim().optional(),
    sort_order: z.number().int().min(0),
  })).min(1),
})).max(8)

export async function configureProductOptionsAction(
  productId: string,
  input: ProductOptionInput[],
): Promise<{ ok: boolean; message: string }> {
  const parsed = productOptionsSchema.safeParse(input)
  if (!parsed.success) {
    return { ok: false, message: "Every option needs a name and at least one value." }
  }

  try {
    const token = await requireAdminToken()
    await configureProductOptions(token, productId, parsed.data)
    revalidatePath(`/admin/products/${productId}`)
    revalidatePath("/admin/variants")
    return { ok: true, message: "Options saved and variants generated." }
  } catch (error) {
    const raw = apiMessage(error, "Could not generate variants.")
    if (/explicit migration/i.test(raw)) {
      return {
        ok: false,
        message:
          "This product already has orders or active reservations, so its option structure can't be changed. Contact engineering to migrate existing variants before renaming, adding, or removing options.",
      }
    }
    return { ok: false, message: raw }
  }
}
