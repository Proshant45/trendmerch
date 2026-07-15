import type { PublicCategory } from "@/lib/api/public-catalog"

export type PublicCategoryNode = PublicCategory & {
  children: PublicCategoryNode[]
}

function compareCategories(a: PublicCategory, b: PublicCategory) {
  return a.sort_order - b.sort_order || a.name.localeCompare(b.name)
}

export function buildPublicCategoryTree(categories: PublicCategory[]): PublicCategoryNode[] {
  const byId = new Map(categories.map((category) => [category.id, category]))
  const childrenByParent = new Map<string, PublicCategory[]>()
  const rootCandidates: PublicCategory[] = []

  for (const category of categories) {
    const parentId = category.parent_category_id
    if (!parentId || !byId.has(parentId) || parentId === category.id) {
      rootCandidates.push(category)
      continue
    }

    const siblings = childrenByParent.get(parentId) ?? []
    siblings.push(category)
    childrenByParent.set(parentId, siblings)
  }

  const visited = new Set<string>()
  const buildNode = (category: PublicCategory, path: Set<string>): PublicCategoryNode | null => {
    if (path.has(category.id) || visited.has(category.id)) return null

    visited.add(category.id)
    const nextPath = new Set(path).add(category.id)
    const children = (childrenByParent.get(category.id) ?? [])
      .sort(compareCategories)
      .map((child) => buildNode(child, nextPath))
      .filter((child): child is PublicCategoryNode => child !== null)

    return { ...category, children }
  }

  const roots = rootCandidates
    .sort(compareCategories)
    .map((category) => buildNode(category, new Set()))
    .filter((category): category is PublicCategoryNode => category !== null)

  // Public data should be cycle-free, but keeping malformed branches reachable is
  // safer than silently dropping an entire category group from navigation.
  for (const category of [...categories].sort(compareCategories)) {
    if (visited.has(category.id)) continue
    const node = buildNode(category, new Set())
    if (node) roots.push(node)
  }

  return roots
}

export function getCategoryTrail(
  category: PublicCategory | undefined,
  categories: PublicCategory[],
) {
  if (!category) return []

  const byId = new Map(categories.map((item) => [item.id, item]))
  const trail: PublicCategory[] = []
  const visited = new Set<string>()
  let current: PublicCategory | undefined = category

  while (current && !visited.has(current.id)) {
    visited.add(current.id)
    trail.unshift(current)
    current = current.parent_category_id ? byId.get(current.parent_category_id) : undefined
  }

  return trail
}
