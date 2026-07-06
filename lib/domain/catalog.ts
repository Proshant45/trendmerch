export const CATEGORY_STATUSES = ["active", "inactive"] as const
export type CategoryStatus = (typeof CATEGORY_STATUSES)[number]

export const PRODUCT_STATUSES = ["draft", "active", "paused", "archived"] as const
export type ProductStatus = (typeof PRODUCT_STATUSES)[number]

export const T_SHIRT_TYPES = ["regular", "oversized", "drop-shoulder"] as const
export type TShirtType = (typeof T_SHIRT_TYPES)[number]

export type Category = {
  id: string
  name: string
  slug: string
  description?: string
  sort_order: number
  status: CategoryStatus
  created_at: string
  updated_at: string
}

export type Product = {
  id: string
  category_id: string
  name: string
  slug: string
  description?: string
  base_price: number // in integer BDT
  status: ProductStatus
  created_at: string
  updated_at: string
  variants?: ProductVariant[]
}

export type ProductVariant = {
  id: string
  product_id: string
  size: string
  color_name: string
  color_hex?: string
  tshirt_type: TShirtType
  price_override?: number | null
  resolved_price: number
  stock_quantity: number
  available_stock: number
  active: boolean
  created_at: string
  updated_at: string
}

export const categoryStatusLabels: Record<CategoryStatus, string> = {
  active: "Active",
  inactive: "Inactive",
}

export const productStatusLabels: Record<ProductStatus, string> = {
  draft: "Draft",
  active: "Active",
  paused: "Paused",
  archived: "Archived",
}

export const tshirtTypeLabels: Record<TShirtType, string> = {
  regular: "Regular Fit",
  oversized: "Oversized Fit",
  "drop-shoulder": "Drop Shoulder",
}
