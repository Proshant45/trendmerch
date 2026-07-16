export const CATEGORY_STATUSES = ["active", "inactive"] as const
export type CategoryStatus = (typeof CATEGORY_STATUSES)[number]

export const PRODUCT_STATUSES = [
  "draft",
  "active",
  "paused",
  "archived",
] as const
export type ProductStatus = (typeof PRODUCT_STATUSES)[number]
export type SellingMode = "unavailable" | "ready_stock" | "preorder"

export const PRODUCT_IMAGE_TYPES = [
  "mockup",
  "flatlay",
  "lifestyle",
  "artwork",
] as const
export type ProductImageType = (typeof PRODUCT_IMAGE_TYPES)[number]

export type Category = {
  id: string
  parent_category_id?: string | null
  name: string
  slug: string
  description?: string
  sort_order: number
  status: CategoryStatus
  image_object_key?: string
  image_url?: string
  image_alt_text?: string
  created_at: string
  updated_at: string
}

export type TreeCategory = Category & {
  depth: number
  children: TreeCategory[]
}

/**
 * Builds a visual category tree list sorted by hierarchy and sort order.
 * Safe against potential cyclic reference loops by using a visited tracker.
 */
export function buildCategoryTree(categories: Category[]): TreeCategory[] {
  const categoryMap = new Map<string, TreeCategory>()
  categories.forEach((cat) => {
    categoryMap.set(cat.id, { ...cat, depth: 0, children: [] })
  })

  const roots: TreeCategory[] = []

  categoryMap.forEach((cat) => {
    if (cat.parent_category_id && categoryMap.has(cat.parent_category_id)) {
      const parent = categoryMap.get(cat.parent_category_id)!
      parent.children.push(cat)
    } else {
      roots.push(cat)
    }
  })

  roots.sort((a, b) => a.sort_order - b.sort_order)

  const visited = new Set<string>()
  const flatten = (nodes: TreeCategory[], depth: number): TreeCategory[] => {
    const result: TreeCategory[] = []
    nodes.sort((a, b) => a.sort_order - b.sort_order)
    for (const node of nodes) {
      if (visited.has(node.id)) continue
      visited.add(node.id)

      node.depth = depth
      result.push(node)
      if (node.children.length > 0) {
        result.push(...flatten(node.children, depth + 1))
      }
    }
    return result
  }

  return flatten(roots, 0)
}

/**
 * Gets a set of all subcategory descendant IDs for a given category.
 * Used to prevent category cycles during parent assignment.
 */
export function getDescendantIds(catId: string, categories: Category[]): Set<string> {
  const descendants = new Set<string>()
  const parentToChildrenMap = new Map<string, string[]>()
  
  categories.forEach((c) => {
    if (c.parent_category_id) {
      const children = parentToChildrenMap.get(c.parent_category_id) || []
      children.push(c.id)
      parentToChildrenMap.set(c.parent_category_id, children)
    }
  })

  const queue = [catId]
  while (queue.length > 0) {
    const current = queue.shift()!
    const children = parentToChildrenMap.get(current) || []
    for (const childId of children) {
      if (!descendants.has(childId)) {
        descendants.add(childId)
        queue.push(childId)
      }
    }
  }

  return descendants
}

/**
 * Builds the breadcrumb-style ancestry path for a category (e.g. "Apparel > Men's").
 */
export function getCategoryPath(catId: string, categories: Category[]): string {
  const categoryMap = new Map<string, Category>(categories.map((c) => [c.id, c]))
  const path: string[] = []
  let current = categoryMap.get(catId)
  const visited = new Set<string>()

  while (current && !visited.has(current.id)) {
    visited.add(current.id)
    path.unshift(current.name)
    current = current.parent_category_id ? categoryMap.get(current.parent_category_id) : undefined
  }

  return path.join(" > ")
}

export type Product = {
  id: string
  product_code: string
  category_id: string
  name: string
  slug: string
  description?: string
  short_description?: string
  long_description?: string
  fabric?: string
  gsm?: number | null
  fit?: string
  print_method?: string
  care_instructions?: string
  country_of_origin?: string
  content_sections?: ProductContentSection[]
  sales?: ProductSale[]
  base_price: number // integer poisha
  status: ProductStatus
  selling_mode?: SellingMode
  created_at: string
  updated_at: string
  variants?: ProductVariant[]
  images?: ProductImage[]
  options?: ProductOption[]
}

export type ProductContentSection = {
  id: string
  section_type: string
  title: string
  body: string
  sort_order: number
}

export type ProductSale = {
  id: string
  product_id: string
  variant_id?: string | null
  sale_price: number
  label: string
  starts_at: string
  ends_at: string
  active: boolean
}

export type OptionPresentation = "text" | "color" | "image"

export type SelectedProductOption = {
  name: string
  value: string
}

export type ProductOptionValue = {
  id: string
  product_option_id: string
  label: string
  option_name?: string
  presentation_type?: OptionPresentation
  swatch_hex?: string
  image_url?: string
  sort_order: number
  active: boolean
}

export type ProductOption = {
  id: string
  product_id: string
  name: string
  presentation_type: OptionPresentation
  sort_order: number
  active: boolean
  values: ProductOptionValue[]
}

export type ProductImage = {
  id: string
  product_id: string
  object_key: string
  url: string
  alt_text?: string
  image_type: ProductImageType
  sort_order: number
  is_primary: boolean
  created_at: string
  updated_at: string
}

export type ProductVariant = {
  id: string
  product_id: string
  sku: string
  combination_key: string
  size?: string // legacy wire field; product-owned options are canonical
  color_name?: string // legacy wire field; product-owned options are canonical
  color_hex?: string
  tshirt_type?: string // legacy wire field; do not use in new UI
  price_override?: number | null
  shipping_weight_grams?: number | null
  resolved_price: number
  stock_quantity: number
  available_stock: number
  active: boolean
  option_values?: ProductOptionValue[]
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

export const productImageTypeLabels: Record<ProductImageType, string> = {
  mockup: "Mockup",
  flatlay: "Flatlay",
  lifestyle: "Lifestyle",
  artwork: "Artwork",
}
