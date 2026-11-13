import {
  listPublicCategories,
  listPublicProducts,
  toStorefrontProduct,
  type PublicCategory,
  type PublicProductFilters,
  type StorefrontProduct,
} from "@/lib/api/public-catalog";
import { readyStock } from "@/lib/mock-data";

export type StorefrontCatalogResult = {
  categories: PublicCategory[];
  products: StorefrontProduct[];
  total: number;
  available: boolean;
  isPreview: boolean;
};

export async function getStorefrontCatalog(
  filters: PublicProductFilters = {},
  options: { includeCategories?: boolean; requestInit?: RequestInit } = {}
): Promise<StorefrontCatalogResult> {
  try {
    const [response, categories] = await Promise.all([
      listPublicProducts({ ...filters, selling_mode: "ready_stock" }, options.requestInit),
      options.includeCategories ? listPublicCategories(options.requestInit) : Promise.resolve([]),
    ]);

    return {
      // Keep the complete public tree. The shop decides which branch to reveal;
      // filtering roots here made every subcategory unreachable in the storefront.
      categories,
      products: response.data.map(toStorefrontProduct),
      total: response.total,
      available: true,
      isPreview: false,
    };
  } catch {
    if (process.env.NODE_ENV !== "production") {
      const search = filters.search?.toLowerCase();
      let preview = readyStock.filter((product) => {
        const matchesCategory = !filters.category_slug || merchandiseTypeSlug(product.merchandiseType) === filters.category_slug;
        const matchesSearch = !search || `${product.name} ${product.description} ${product.category} ${product.merchandiseType} ${product.inspiration ?? ""}`.toLowerCase().includes(search);
        const matchesFeatured = !filters.featured || product.badgeText === "Best Seller";
        return matchesCategory && matchesSearch && matchesFeatured;
      });

      preview = [...preview].sort((a, b) => {
        if (filters.sort === "price_asc") return a.price - b.price;
        if (filters.sort === "price_desc") return b.price - a.price;
        if (filters.sort === "name_asc") return a.name.localeCompare(b.name);
        return 0;
      });

      const categories: PublicCategory[] = options.includeCategories
        ? Array.from(new Set(readyStock.map((product) => product.merchandiseType))).map((name, index) => ({ id: `preview-${index}`, name, slug: merchandiseTypeSlug(name), description: `Browse ${name.toLowerCase()} across the current catalogue.`, image_url: previewCategoryImage(name), sort_order: index, status: "active" }))
        : [];
      const products = preview.map<StorefrontProduct>((product) => ({ ...product, offerKind: "ready_stock", variants: [], contentSections: [] }));
      return { categories, products, total: products.length, available: true, isPreview: true };
    }

    return { categories: [], products: [], total: 0, available: false, isPreview: false };
  }
}

function previewCategoryImage(name: string) {
  const normalized = name.toLowerCase()
  if (normalized.includes("hood")) return "/images/cha_stall_tee.jpg"
  if (normalized.includes("cap")) return "/images/bengali_script_tee.jpg"
  if (normalized.includes("bag")) return "/images/neon_rickshaw_back.jpg"
  return "/images/neon_rickshaw_tee.jpg"
}

function merchandiseTypeSlug(value: string) {
  return value.toLowerCase().replace(/[^a-z0-9]+/g, "-").replace(/^-|-$/g, "")
}
