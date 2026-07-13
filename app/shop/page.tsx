"use client";

import React, { useState, useEffect } from "react";
import Image from "next/image";
import Link from "next/link";
import { Search, Truck, RefreshCw, X } from "lucide-react";

import { CartProvider } from "@/components/storefront/cart-context";
import Navbar from "@/components/storefront/navbar";
import Footer from "@/components/storefront/footer";
import CartDrawer from "@/components/storefront/cart-drawer";
import ProductCard from "@/components/storefront/product-card";
import {
  listPublicCategories,
  listPublicProducts,
  toStorefrontProduct,
  type PublicCategory,
  type PublicProductSort,
  type StorefrontProduct,
} from "@/lib/api/public-catalog";

const ALL_CATEGORY = "All";

// Maps the storefront sort selector to the backend `sort` query value.
const SORT_MAP: Record<string, PublicProductSort | undefined> = {
  default: "newest",
  price_asc: "price_asc",
  price_desc: "price_desc",
  name_asc: "name_asc",
};

const SORT_LABELS: { value: string; label: string }[] = [
  { value: "default", label: "Newest" },
  { value: "price_asc", label: "Price: low to high" },
  { value: "price_desc", label: "Price: high to low" },
  { value: "name_asc", label: "Name: A–Z" },
];

function getDescendantSlugs(parentSlug: string, categoriesList: PublicCategory[]): string[] {
  const parent = categoriesList.find((c) => c.slug === parentSlug);
  if (!parent) return [parentSlug];

  const slugs = [parentSlug];
  const queue = [parent.id];

  while (queue.length > 0) {
    const currentId = queue.shift()!;
    const children = categoriesList.filter((c) => c.parent_category_id === currentId);
    children.forEach((child) => {
      slugs.push(child.slug);
      queue.push(child.id);
    });
  }

  return slugs;
}

export default function Shop() {
  const [searchQuery, setSearchQuery] = useState("");
  const [selectedCategory, setSelectedCategory] = useState(ALL_CATEGORY);
  const [sortBy, setSortBy] = useState("default");

  const [categories, setCategories] = useState<PublicCategory[]>([]);
  const [products, setProducts] = useState<StorefrontProduct[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [refreshTick, setRefreshTick] = useState(0);

  // Load category filter buttons once.
  useEffect(() => {
    let cancelled = false;
    listPublicCategories()
      .then((data) => {
        if (!cancelled) setCategories(data);
      })
      .catch(() => {
        // Categories are a progressive enhancement; a failure just leaves the
        // "All" button, so we swallow it rather than blocking the catalog.
      });
    return () => {
      cancelled = true;
    };
  }, []);

  // Fetch products whenever a server-driven filter changes. Search is debounced
  // so typing does not fire a request per keystroke.
  useEffect(() => {
    let cancelled = false;
    const timer = setTimeout(async () => {
      setIsLoading(true);
      setError(null);
      try {
        if (selectedCategory === ALL_CATEGORY) {
          const res = await listPublicProducts({
            search: searchQuery.trim() || undefined,
            sort: SORT_MAP[sortBy],
            limit: 60,
          });
          if (!cancelled) {
            setProducts(res.data.map(toStorefrontProduct));
          }
        } else {
          // Resolve descendant category slugs
          const slugs = getDescendantSlugs(selectedCategory, categories);

          // Fetch products in parallel for all slugs
          const results = await Promise.all(
            slugs.map((slug) =>
              listPublicProducts({
                category_slug: slug,
                search: searchQuery.trim() || undefined,
                sort: SORT_MAP[sortBy],
                limit: 60,
              }).catch(() => ({ data: [] }))
            )
          );

          if (!cancelled) {
            // Merge all data
            const allProducts = results.flatMap((res) => res.data);

            // Deduplicate by slug
            const uniqueMap = new Map();
            allProducts.forEach((p) => {
              uniqueMap.set(p.slug, p);
            });
            const uniqueProducts = Array.from(uniqueMap.values());

            // Client-side sort
            const sorted = [...uniqueProducts].sort((a, b) => {
              if (sortBy === "price_asc") {
                return a.base_price - b.base_price;
              } else if (sortBy === "price_desc") {
                return b.base_price - a.base_price;
              } else if (sortBy === "name_asc") {
                return a.name.localeCompare(b.name);
              }
              return 0;
            });

            setProducts(sorted.map(toStorefrontProduct));
          }
        }
      } catch (err) {
        if (!cancelled) {
          setError(
            err instanceof Error
              ? err.message
              : "Could not load products right now."
          );
          setProducts([]);
        }
      } finally {
        if (!cancelled) setIsLoading(false);
      }
    }, 250);

    return () => {
      cancelled = true;
      clearTimeout(timer);
    };
  }, [selectedCategory, categories, searchQuery, sortBy, refreshTick]);

  // Identify root categories and active parent branch
  const rootCategories = categories.filter(
    (c) => !c.parent_category_id || !categories.some((p) => p.id === c.parent_category_id)
  );

  const activeCategory = categories.find((c) => c.slug === selectedCategory);
  const activeParent = activeCategory
    ? (!activeCategory.parent_category_id || !categories.some((p) => p.id === activeCategory.parent_category_id)
        ? activeCategory
        : categories.find((p) => p.id === activeCategory.parent_category_id))
    : null;

  const subcategories = activeParent
    ? categories.filter((c) => c.parent_category_id === activeParent.id)
    : [];

  const processedProducts = products;
  const hasActiveFilters =
    selectedCategory !== ALL_CATEGORY || searchQuery.trim() !== "" || sortBy !== "default";

  return (
    <CartProvider>
      <div className="min-h-screen flex flex-col font-sans antialiased bg-background text-foreground">
        {/* Navigation */}
        <Navbar />

        {/* Shop Hero */}
        <section className="relative border-b border-border overflow-hidden bg-background">
          <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
            <div className="grid grid-cols-1 lg:grid-cols-12 gap-10 lg:gap-12 items-center py-14 md:py-20">
              <div className="lg:col-span-7 flex flex-col space-y-5">
                <span className="inline-flex items-center gap-1.5 self-start text-[11px] font-semibold tracking-[0.18em] uppercase text-brand-accent-ink">
                  <span className="h-1.5 w-1.5 rounded-full bg-brand-accent" aria-hidden />
                  Ready stock
                </span>

                <h1 className="text-3xl sm:text-4xl lg:text-5xl font-bold tracking-[-0.025em] leading-[1.12] text-foreground text-balance">
                  T-shirts ready to ship across Bangladesh
                </h1>

                <p className="text-sm sm:text-base max-w-xl leading-relaxed text-muted-foreground text-pretty">
                  Available in inventory for immediate courier dispatch. Cash on
                  delivery is available at checkout so you can pay only when your
                  order arrives.
                </p>

                <div className="flex flex-wrap items-center gap-x-6 gap-y-3 pt-1">
                  <span className="inline-flex items-center gap-1.5 text-xs font-medium text-muted-foreground">
                    <Truck className="h-3.5 w-3.5 text-brand-accent-ink" aria-hidden />
                    Dispatch within 24 hours
                  </span>
                  <span className="hidden sm:block h-4 w-px bg-border" aria-hidden />
                  <span className="text-xs font-medium text-muted-foreground">
                    COD at checkout
                  </span>
                </div>
              </div>

              {/* Hero image rail */}
              <div className="lg:col-span-5 flex justify-center lg:justify-end">
                <div className="relative aspect-[4/5] w-full max-w-[360px] sm:max-w-[420px] overflow-hidden rounded-2xl border border-border bg-card">
                  <Image
                    src="https://images.unsplash.com/photo-1521572163474-6864f9cf17ab?auto=format&fit=crop&w=1200&q=80"
                    alt="A neat stack of folded heavyweight cotton T-shirts"
                    fill
                    priority
                    sizes="(min-width: 1024px) 40vw, (min-width: 640px) 60vw, 90vw"
                    className="object-cover"
                  />
                </div>
              </div>
            </div>
          </div>
        </section>

        {/* Catalog */}
        <section className="py-12 md:py-16 flex-1">
          <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
            {/* Filter and control bar */}
            <div className="flex flex-col lg:flex-row lg:items-start lg:justify-between gap-6 pb-8 mb-10 border-b border-border">
              {/* Categories */}
              <div className="flex flex-col gap-3 order-2 lg:order-1 flex-1">
                {/* Parent row */}
                <div className="flex flex-wrap gap-2">
                  <FilterChip
                    isActive={selectedCategory === ALL_CATEGORY}
                    onClick={() => setSelectedCategory(ALL_CATEGORY)}
                  >
                    All
                  </FilterChip>
                  {rootCategories.map((category) => {
                    const isParentActive = activeParent?.id === category.id;
                    const isChildActive = isParentActive && selectedCategory !== category.slug;
                    const isDirectlyActive = selectedCategory === category.slug;

                    return (
                      <FilterChip
                        key={category.slug}
                        isActive={isDirectlyActive}
                        isChildActive={isChildActive}
                        onClick={() => setSelectedCategory(category.slug)}
                      >
                        {category.name}
                      </FilterChip>
                    );
                  })}
                </div>

                {/* Subcategories */}
                {activeParent && subcategories.length > 0 && (
                  <div className="flex flex-wrap gap-2 pt-1 animate-fade-in">
                    <FilterChip
                      isActive={selectedCategory === activeParent.slug}
                      compact
                      onClick={() => setSelectedCategory(activeParent.slug)}
                    >
                      All {activeParent.name}
                    </FilterChip>
                    {subcategories.map((subcat) => (
                      <FilterChip
                        key={subcat.slug}
                        isActive={selectedCategory === subcat.slug}
                        compact
                        onClick={() => setSelectedCategory(subcat.slug)}
                      >
                        {subcat.name}
                      </FilterChip>
                    ))}
                  </div>
                )}
              </div>

              {/* Search and sort */}
              <div className="flex flex-col sm:flex-row gap-3 order-1 lg:order-2 w-full lg:w-auto">
                {/* Search */}
                <div className="relative flex-1 sm:w-64">
                  <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground pointer-events-none" aria-hidden />
                  <label htmlFor="shop-search" className="sr-only">
                    Search products
                  </label>
                  <input
                    id="shop-search"
                    type="text"
                    placeholder="Search products"
                    value={searchQuery}
                    onChange={(e) => setSearchQuery(e.target.value)}
                    className="w-full rounded-lg bg-background border border-border pl-9 pr-9 py-2.5 text-sm font-medium text-foreground placeholder:text-muted-foreground focus:outline-none focus:border-brand-accent-ink focus:ring-1 focus:ring-brand-accent-ink transition-colors"
                  />
                  {searchQuery && (
                    <button
                      type="button"
                      onClick={() => setSearchQuery("")}
                      aria-label="Clear search"
                      className="absolute right-2.5 top-1/2 -translate-y-1/2 rounded-md p-1 text-muted-foreground hover:text-foreground hover:bg-accent transition-all"
                    >
                      <X className="h-4 w-4" />
                    </button>
                  )}
                </div>

                {/* Sort */}
                <div className="sm:w-52">
                  <label htmlFor="shop-sort" className="sr-only">
                    Sort products
                  </label>
                  <select
                    id="shop-sort"
                    value={sortBy}
                    onChange={(e) => setSortBy(e.target.value)}
                    className="w-full rounded-lg bg-background border border-border px-3 py-2.5 text-sm font-medium text-foreground transition-colors h-[42px]"
                  >
                    {SORT_LABELS.map((opt) => (
                      <option key={opt.value} value={opt.value}>
                        {opt.label}
                      </option>
                    ))}
                  </select>
                </div>
              </div>
            </div>

            {/* Result count line */}
            {!isLoading && !error && processedProducts.length > 0 && (
              <p className="mb-6 text-xs font-medium text-muted-foreground">
                {processedProducts.length}{" "}
                {processedProducts.length === 1 ? "product" : "products"}
                {activeCategory ? ` in ${activeCategory.name}` : ""}
              </p>
            )}

            {/* Products grid */}
            {isLoading ? (
              <div className="py-24 text-center">
                <p className="text-sm font-medium text-muted-foreground animate-pulse">
                  Loading products…
                </p>
              </div>
            ) : error ? (
              <div className="py-24 text-center">
                <p className="text-sm font-medium text-destructive">{error}</p>
                <button
                  onClick={() => setRefreshTick((t) => t + 1)}
                  className="mt-5 inline-flex items-center gap-2 rounded-lg border border-border bg-background px-4 py-2.5 text-xs font-bold uppercase tracking-[0.14em] text-foreground hover:border-foreground/30 active:scale-[0.98] transition-all"
                >
                  <RefreshCw className="h-3.5 w-3.5" aria-hidden />
                  Retry
                </button>
              </div>
            ) : processedProducts.length === 0 ? (
              <div className="py-24 text-center">
                <p className="text-sm font-medium text-muted-foreground">
                  No products match these filters.
                </p>
                {hasActiveFilters && (
                  <button
                    onClick={() => {
                      setSelectedCategory(ALL_CATEGORY);
                      setSearchQuery("");
                      setSortBy("default");
                    }}
                    className="mt-5 inline-flex items-center gap-2 rounded-lg border border-border bg-background px-4 py-2.5 text-xs font-bold uppercase tracking-[0.14em] text-foreground hover:border-foreground/30 active:scale-[0.98] transition-all"
                  >
                    Clear filters
                  </button>
                )}
              </div>
            ) : (
              <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-6 md:gap-8">
                {processedProducts.map((product) => (
                  <ProductCard key={product.id} {...product} />
                ))}
              </div>
            )}

            {/* Cross-link to drops for ready-stock shoppers */}
            {!isLoading && !error && (
              <div className="mt-16 sm:mt-20 border-t border-border pt-10 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
                <div>
                  <h2 className="text-lg font-semibold tracking-tight text-foreground">
                    Looking for made-to-order drops?
                  </h2>
                  <p className="mt-1 text-sm text-muted-foreground text-pretty">
                    Preorder campaigns are produced in limited runs once the
                    window closes — join before production starts.
                  </p>
                </div>
                <Link
                  href="/drop"
                  className="inline-flex items-center justify-center self-start sm:self-auto rounded-lg border border-border bg-background px-5 py-3 text-xs font-bold uppercase tracking-[0.14em] text-foreground hover:border-foreground/30 active:scale-[0.98] transition-all"
                >
                  View active drops
                </Link>
              </div>
            )}
          </div>
        </section>

        {/* Footer */}
        <Footer />

        {/* Global Cart Sidebar */}
        <CartDrawer />
      </div>
    </CartProvider>
  );
}

/** Category / filter chip. Cobalt is reserved for the selected (active) state —
 * the next-step affordance — never for idle decoration. */
function FilterChip({
  children,
  isActive,
  isChildActive = false,
  compact = false,
  onClick,
}: {
  children: React.ReactNode;
  isActive: boolean;
  isChildActive?: boolean;
  compact?: boolean;
  onClick: () => void;
}) {
  const base =
    "rounded-lg border font-medium transition-all duration-200 active:scale-[0.98]";
  const size = compact ? "px-3 py-1.5 text-xs" : "px-3.5 py-2 text-xs";

  let stateClass =
    "border-border text-muted-foreground bg-background hover:border-foreground/30 hover:text-foreground";
  if (isActive) {
    stateClass = "border-brand-accent bg-brand-accent text-white";
  } else if (isChildActive) {
    stateClass = "border-brand-accent-ink bg-brand-accent-ink/5 text-brand-accent-ink";
  }

  return (
    <button
      type="button"
      onClick={onClick}
      aria-pressed={isActive || isChildActive}
      className={`${base} ${size} ${stateClass}`}
    >
      {children}
    </button>
  );
}