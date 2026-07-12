"use client";

import React, { useState, useEffect } from "react";
import { Space_Grotesk } from "next/font/google";
import { Search } from "lucide-react";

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

const spaceGrotesk = Space_Grotesk({
  subsets: ["latin"],
  variable: "--font-space-grotesk",
});

const ALL_CATEGORY = "All";

// Maps the storefront sort selector to the backend `sort` query value.
const SORT_MAP: Record<string, PublicProductSort | undefined> = {
  default: "newest",
  price_asc: "price_asc",
  price_desc: "price_desc",
  name_asc: "name_asc",
};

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

  return (
    <CartProvider>
      <div
        className={`${spaceGrotesk.variable} bg-background text-foreground min-h-screen flex flex-col font-sans antialiased`}
      >
        {/* Navigation */}
        <Navbar />

        {/* Shop Hero Section */}
        <section className="relative overflow-hidden border-b border-border bg-muted/20 py-12 md:py-16">
          <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
            <span className="text-[10px] font-black uppercase tracking-widest text-brand-accent-ink block mb-2">
              ● Dispatch Within 24 Hours
            </span>
            <h1 className="font-[family-name:var(--font-space-grotesk)] text-3xl sm:text-4xl md:text-5xl font-black uppercase tracking-tight text-foreground">
              Ready Stock Shop
            </h1>
            <p className="mt-2 text-muted-foreground text-xs sm:text-sm max-w-xl font-medium leading-relaxed">
              Available in inventory for immediate courier shipping across Bangladesh. COD option available at checkout.
            </p>
          </div>
        </section>

        {/* Catalog Section */}
        <section className="py-10 flex-1">
          <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
            {/* Filter and Control Bar */}
            <div className="flex flex-col lg:flex-row lg:items-start lg:justify-between gap-4 pb-8 mb-8 border-b border-border">
              {/* Category Filters Container */}
              <div className="flex flex-col gap-2 order-2 lg:order-1 flex-1">
                {/* Parent Row */}
                <div className="flex flex-wrap gap-2">
                  <button
                    onClick={() => setSelectedCategory(ALL_CATEGORY)}
                    className={`px-4 py-2 rounded text-[11px] font-black uppercase tracking-wider border transition-all ${
                      selectedCategory === ALL_CATEGORY
                        ? "bg-brand-accent text-white border-brand-accent"
                        : "bg-muted text-muted-foreground border-border hover:border-brand-accent-ink/30 hover:text-foreground"
                    }`}
                  >
                    All
                  </button>
                  {rootCategories.map((category) => {
                    const isParentActive = activeParent?.id === category.id;
                    const isChildActive = isParentActive && selectedCategory !== category.slug;
                    const isDirectlyActive = selectedCategory === category.slug;

                    let btnClass = "bg-muted text-muted-foreground border-border hover:border-brand-accent-ink/30 hover:text-foreground";
                    if (isDirectlyActive) {
                      btnClass = "bg-brand-accent text-white border-brand-accent";
                    } else if (isChildActive) {
                      btnClass = "border-brand-accent-ink text-brand-accent-ink bg-brand-accent-ink/10";
                    }

                    return (
                      <button
                        key={category.slug}
                        onClick={() => setSelectedCategory(category.slug)}
                        className={`px-4 py-2 rounded text-[11px] font-black uppercase tracking-wider border transition-all ${btnClass}`}
                      >
                        {category.name}
                      </button>
                    );
                  })}
                </div>

                {/* Subcategories Row */}
                {activeParent && subcategories.length > 0 && (
                  <div className="flex flex-wrap gap-2 p-2 bg-muted/30 rounded-lg border border-border/40 max-w-fit animate-fade-in">
                    <button
                      onClick={() => setSelectedCategory(activeParent.slug)}
                      className={`px-3 py-1.5 rounded text-[10px] font-black uppercase tracking-wider border transition-all ${
                        selectedCategory === activeParent.slug
                          ? "bg-brand-accent text-white border-brand-accent"
                          : "bg-background text-muted-foreground border-border hover:border-brand-accent-ink/30 hover:text-foreground"
                      }`}
                    >
                      View All {activeParent.name}
                    </button>
                    {subcategories.map((subcat) => (
                      <button
                        key={subcat.slug}
                        onClick={() => setSelectedCategory(subcat.slug)}
                        className={`px-3 py-1.5 rounded text-[10px] font-black uppercase tracking-wider border transition-all ${
                          selectedCategory === subcat.slug
                            ? "bg-brand-accent text-white border-brand-accent"
                            : "bg-background text-muted-foreground border-border hover:border-brand-accent-ink/30 hover:text-foreground"
                        }`}
                      >
                        {subcat.name}
                      </button>
                    ))}
                  </div>
                )}
              </div>

              {/* Search and Sort */}
              <div className="flex flex-col sm:flex-row gap-3 order-1 lg:order-2 w-full lg:w-auto">
                {/* Search Input */}
                <div className="relative flex-1 sm:w-64">
                  <Search className="absolute left-3 top-2.5 h-4 w-4 text-muted-foreground" />
                  <input
                    type="text"
                    placeholder="Search Products..."
                    value={searchQuery}
                    onChange={(e) => setSearchQuery(e.target.value)}
                    className="w-full rounded bg-muted border border-border pl-9 pr-4 py-2 text-xs font-bold uppercase tracking-wider text-foreground placeholder-muted-foreground/60 focus:outline-none focus:border-brand-accent-ink focus:ring-1 focus:ring-brand-accent-ink transition-all"
                  />
                </div>

                {/* Sort Selector */}
                <div className="sm:w-48">
                  <select
                    value={sortBy}
                    onChange={(e) => setSortBy(e.target.value)}
                    className="w-full rounded bg-muted border border-border px-3 py-2 text-xs font-bold uppercase tracking-wider text-foreground focus:outline-none focus:border-brand-accent-ink focus:ring-1 focus:ring-brand-accent-ink transition-all h-[34px] cursor-pointer"
                  >
                    <option value="default">SORT BY: DEFAULT</option>
                    <option value="price_asc">PRICE: LOW TO HIGH</option>
                    <option value="price_desc">PRICE: HIGH TO LOW</option>
                    <option value="name_asc">NAME: A-Z</option>
                  </select>
                </div>
              </div>
            </div>

            {/* Products Grid */}
            {isLoading ? (
              <div className="py-24 text-center">
                <p className="font-mono text-sm font-bold text-muted-foreground animate-pulse">
                  LOADING PRODUCTS...
                </p>
              </div>
            ) : error ? (
              <div className="py-24 text-center">
                <p className="font-mono text-sm font-bold text-destructive">
                  {error}
                </p>
                <button
                  onClick={() => setRefreshTick((t) => t + 1)}
                  className="mt-4 text-xs font-black text-brand-accent-ink uppercase tracking-widest hover:underline"
                >
                  Retry
                </button>
              </div>
            ) : processedProducts.length === 0 ? (
              <div className="py-24 text-center">
                <p className="font-mono text-sm font-bold text-muted-foreground">
                  NO PRODUCTS MATCH THE FILTER CRITERIA.
                </p>
                <button
                  onClick={() => {
                    setSelectedCategory(ALL_CATEGORY);
                    setSearchQuery("");
                    setSortBy("default");
                  }}
                  className="mt-4 text-xs font-black text-brand-accent-ink uppercase tracking-widest hover:underline"
                >
                  Clear Filters
                </button>
              </div>
            ) : (
              <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-6 md:gap-8">
                {processedProducts.map((product) => (
                  <ProductCard key={product.id} {...product} />
                ))}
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
