"use server"

import { revalidatePath } from "next/cache"
import { redirect } from "next/navigation"
import * as z from "zod"

import { ApiError } from "@/lib/api/client"
import {
  createProduct,
  updateProduct,
  deleteProduct,
  createVariant,
  updateVariant,
  deleteVariant,
  createCategory,
  updateCategory,
  deleteCategory,
} from "@/lib/api/catalog"
import { requireAdminToken } from "@/lib/auth/session"
import { PRODUCT_STATUSES, T_SHIRT_TYPES, CATEGORY_STATUSES } from "@/lib/domain/catalog"
import type { CatalogFormState } from "@/features/catalog/catalog-form-state"

const baseProductSchema = z.object({
  category_id: z.string().uuid("Please select a valid category."),
  name: z.string().trim().min(1, "Name is required."),
  slug: z.string().trim().min(1, "Slug is required."),
  description: z.string().trim().optional(),
  base_price: z.preprocess(
    (val) => (val === "" ? undefined : Number(val)),
    z.number().int().min(0, "Base price must be a non-negative integer BDT.")
  ),
})

const updateProductSchema = z.object({
  category_id: z.string().uuid("Please select a valid category.").optional(),
  name: z.string().trim().min(1, "Name is required.").optional(),
  slug: z.string().trim().min(1, "Slug is required.").optional(),
  description: z.string().trim().optional(),
  base_price: z.preprocess(
    (val) => (val === "" || val === null ? undefined : Number(val)),
    z.number().int().min(0, "Base price must be a non-negative integer BDT.").optional()
  ),
  status: z.enum(PRODUCT_STATUSES).optional(),
})

const variantSchema = z.object({
  size: z.string().trim().min(1, "Size is required."),
  color_name: z.string().trim().min(1, "Color name is required."),
  color_hex: z.string().trim().optional(),
  tshirt_type: z.enum(T_SHIRT_TYPES),
  price_override: z.preprocess(
    (val) => (val === "" || val === null || val === undefined ? null : Number(val)),
    z.number().int().min(0, "Price override must be a non-negative integer.").nullable().optional()
  ),
  stock_quantity: z.preprocess(
    (val) => (val === "" || val === null ? 0 : Number(val)),
    z.number().int().min(0, "Stock quantity must be a non-negative integer.")
  ),
})

const updateVariantSchema = z.object({
  size: z.string().trim().min(1, "Size is required.").optional(),
  color_name: z.string().trim().min(1, "Color name is required.").optional(),
  color_hex: z.string().trim().optional(),
  tshirt_type: z.enum(T_SHIRT_TYPES).optional(),
  price_override: z.preprocess(
    (val) => (val === "" || val === null || val === undefined ? null : Number(val)),
    z.number().int().min(0, "Price override must be a non-negative integer.").nullable().optional()
  ),
  stock_quantity: z.preprocess(
    (val) => (val === "" || val === null ? undefined : Number(val)),
    z.number().int().min(0, "Stock quantity must be a non-negative integer.").optional()
  ),
  active: z.preprocess(
    (val) => val === "true" || val === true,
    z.boolean()
  ).optional(),
})

function apiMessage(error: unknown, fallback: string) {
  if (error instanceof ApiError) {
    return error.message
  }
  return fallback
}

export async function createProductAction(
  _state: CatalogFormState,
  formData: FormData
): Promise<CatalogFormState> {
  const parsed = baseProductSchema.safeParse({
    category_id: formData.get("category_id"),
    name: formData.get("name"),
    slug: formData.get("slug"),
    description: formData.get("description"),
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
    const product = await createProduct(token, parsed.data)
    productId = product.id
  } catch (error) {
    return {
      message: apiMessage(error, "Could not create product."),
    }
  }

  revalidatePath("/admin/products")
  redirect(`/admin/products/${productId}`)
}

export async function updateProductAction(
  productId: string,
  _state: CatalogFormState,
  formData: FormData
): Promise<CatalogFormState> {
  const parsed = updateProductSchema.safeParse({
    category_id: formData.get("category_id"),
    name: formData.get("name"),
    slug: formData.get("slug"),
    description: formData.get("description"),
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
    await updateProduct(token, productId, parsed.data)
  } catch (error) {
    return {
      message: apiMessage(error, "Could not update product."),
    }
  }

  revalidatePath("/admin/products")
  revalidatePath(`/admin/products/${productId}`)
  return {
    message: "Product updated successfully.",
    ok: true,
  }
}

export async function deleteProductAction(productId: string) {
  const token = await requireAdminToken()
  await deleteProduct(token, productId)
  revalidatePath("/admin/products")
  redirect("/admin/products")
}

export async function createVariantAction(
  productId: string,
  _state: CatalogFormState,
  formData: FormData
): Promise<CatalogFormState> {
  const parsed = variantSchema.safeParse({
    size: formData.get("size"),
    color_name: formData.get("color_name"),
    color_hex: formData.get("color_hex"),
    tshirt_type: formData.get("tshirt_type"),
    price_override: formData.get("price_override"),
    stock_quantity: formData.get("stock_quantity"),
  })

  if (!parsed.success) {
    return {
      message: "Check the highlighted fields.",
      fieldErrors: parsed.error.flatten().fieldErrors,
    }
  }

  const token = await requireAdminToken()

  try {
    await createVariant(token, productId, parsed.data)
  } catch (error) {
    return {
      message: apiMessage(error, "Could not create product variant."),
    }
  }

  revalidatePath(`/admin/products/${productId}`)
  return {
    message: "Variant created successfully.",
    ok: true,
  }
}

export async function updateVariantAction(
  productId: string,
  variantId: string,
  _state: CatalogFormState,
  formData: FormData
): Promise<CatalogFormState> {
  const parsed = updateVariantSchema.safeParse({
    size: formData.get("size"),
    color_name: formData.get("color_name"),
    color_hex: formData.get("color_hex"),
    tshirt_type: formData.get("tshirt_type"),
    price_override: formData.get("price_override"),
    stock_quantity: formData.get("stock_quantity"),
    active: formData.get("active"),
  })

  if (!parsed.success) {
    return {
      message: "Check the highlighted fields.",
      fieldErrors: parsed.error.flatten().fieldErrors,
    }
  }

  const token = await requireAdminToken()

  try {
    await updateVariant(token, variantId, parsed.data)
  } catch (error) {
    return {
      message: apiMessage(error, "Could not update product variant."),
    }
  }

  revalidatePath(`/admin/products/${productId}`)
  return {
    message: "Variant updated successfully.",
    ok: true,
  }
}

export async function deleteVariantAction(productId: string, variantId: string) {
  const token = await requireAdminToken()
  await deleteVariant(token, variantId)
  revalidatePath(`/admin/products/${productId}`)
}

// --- Categories Actions ---

const categorySchema = z.object({
  name: z.string().trim().min(1, "Name is required."),
  slug: z.string().trim().min(1, "Slug is required."),
  description: z.string().trim().optional(),
  sort_order: z.preprocess(
    (val) => (val === "" || val === null ? 0 : Number(val)),
    z.number().int().min(0, "Sort order must be a non-negative integer.")
  ),
})

const updateCategorySchema = z.object({
  name: z.string().trim().min(1, "Name is required.").optional(),
  slug: z.string().trim().min(1, "Slug is required.").optional(),
  description: z.string().trim().optional(),
  sort_order: z.preprocess(
    (val) => (val === "" || val === null ? undefined : Number(val)),
    z.number().int().min(0, "Sort order must be a non-negative integer.").optional()
  ),
  status: z.enum(CATEGORY_STATUSES).optional(),
})

export async function createCategoryAction(
  _state: CatalogFormState,
  formData: FormData
): Promise<CatalogFormState> {
  const parsed = categorySchema.safeParse({
    name: formData.get("name"),
    slug: formData.get("slug"),
    description: formData.get("description"),
    sort_order: formData.get("sort_order"),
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
  formData: FormData
): Promise<CatalogFormState> {
  const parsed = updateCategorySchema.safeParse({
    name: formData.get("name"),
    slug: formData.get("slug"),
    description: formData.get("description"),
    sort_order: formData.get("sort_order"),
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
