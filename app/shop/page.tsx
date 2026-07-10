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
        const res = await listPublicProducts({
          category_slug:
            selectedCategory === ALL_CATEGORY ? undefined : selectedCategory,
          search: searchQuery.trim() || undefined,
          sort: SORT_MAP[sortBy],
          limit: 60,
        });
        if (!cancelled) {
          setProducts(res.data.map(toStorefrontProduct));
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
  }, [selectedCategory, searchQuery, sortBy, refreshTick]);

  const categoryFilters = [
    { label: ALL_CATEGORY, slug: ALL_CATEGORY },
    ...categories.map((category) => ({
      label: category.name,
      slug: category.slug,
    })),
  ];

  const processedProducts = products;

  return (
    <CartProvider>
      <div
        className={`${spaceGrotesk.variable} dark bg-[#09090b] text-white min-h-screen flex flex-col font-sans antialiased`}
      >
        {/* Navigation */}
        <Navbar />

        {/* Shop Hero Section */}
        <section className="relative overflow-hidden border-b border-white/5 py-12 md:py-16">
          {/* Cyberpunk Grid Background */}
          <div className="absolute inset-0 -z-20 cyber-grid opacity-50 [mask-image:radial-gradient(ellipse_at_center,transparent_20%,black_80%)] pointer-events-none" />
          <div className="absolute inset-0 -z-10 bg-gradient-to-b from-transparent via-[#09090b]/40 to-[#09090b] pointer-events-none" />

          {/* Ambient Glows */}
          <div className="absolute right-[-10%] top-[10%] -z-10 h-[300px] w-[300px] rounded-full bg-[#8aff00]/5 blur-[100px] pointer-events-none" />
          <div className="absolute left-[-10%] bottom-[10%] -z-10 h-[250px] w-[250px] rounded-full bg-purple-500/5 blur-[80px] pointer-events-none" />

          <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
            <span className="text-[10px] font-black uppercase tracking-widest text-[#8aff00] block mb-2">
              ● Dispatch Within 24 Hours
            </span>
            <h1 className="font-[family-name:var(--font-space-grotesk)] text-3xl sm:text-4xl md:text-5xl font-black uppercase tracking-tight text-white">
              Ready Stock Shop
            </h1>
            <p className="mt-2 text-zinc-400 text-xs sm:text-sm max-w-xl font-medium leading-relaxed">
              Available in inventory for immediate courier shipping across Bangladesh. COD option available at checkout.
            </p>
          </div>
        </section>

        {/* Catalog Section */}
        <section className="py-10 flex-1">
          <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
            {/* Filter and Control Bar */}
            <div className="flex flex-col lg:flex-row lg:items-center lg:justify-between gap-4 pb-8 mb-8 border-b border-white/5">
              {/* Category Buttons */}
              <div className="flex flex-wrap gap-2 order-2 lg:order-1">
                {categoryFilters.map((category) => (
                  <button
                    key={category.slug}
                    onClick={() => setSelectedCategory(category.slug)}
                    className={`px-4 py-2 rounded text-[11px] font-black uppercase tracking-wider border transition-all ${
                      selectedCategory === category.slug
                        ? "bg-[#8aff00] text-black border-[#8aff00]"
                        : "bg-zinc-900/40 text-zinc-400 border-white/5 hover:border-white/10 hover:text-white"
                    }`}
                  >
                    {category.label}
                  </button>
                ))}
              </div>

              {/* Search and Sort */}
              <div className="flex flex-col sm:flex-row gap-3 order-1 lg:order-2 w-full lg:w-auto">
                {/* Search Input */}
                <div className="relative flex-1 sm:w-64">
                  <Search className="absolute left-3 top-2.5 h-4 w-4 text-zinc-500" />
                  <input
                    type="text"
                    placeholder="Search Products..."
                    value={searchQuery}
                    onChange={(e) => setSearchQuery(e.target.value)}
                    className="w-full rounded bg-zinc-900 border border-white/10 pl-9 pr-4 py-2 text-xs font-bold uppercase tracking-wider text-white placeholder-zinc-600 focus:outline-none focus:border-[#8aff00] focus:ring-1 focus:ring-[#8aff00] transition-all"
                  />
                </div>

                {/* Sort Selector */}
                <div className="sm:w-48">
                  <select
                    value={sortBy}
                    onChange={(e) => setSortBy(e.target.value)}
                    className="w-full rounded bg-zinc-900 border border-white/10 px-3 py-2 text-xs font-bold uppercase tracking-wider text-white focus:outline-none focus:border-[#8aff00] focus:ring-1 focus:ring-[#8aff00] transition-all h-[34px] cursor-pointer"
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
                <p className="font-mono text-sm font-bold text-zinc-500 animate-pulse">
                  LOADING PRODUCTS...
                </p>
              </div>
            ) : error ? (
              <div className="py-24 text-center">
                <p className="font-mono text-sm font-bold text-red-400">
                  {error}
                </p>
                <button
                  onClick={() => setRefreshTick((t) => t + 1)}
                  className="mt-4 text-xs font-black text-[#8aff00] uppercase tracking-widest hover:underline"
                >
                  Retry
                </button>
              </div>
            ) : processedProducts.length === 0 ? (
              <div className="py-24 text-center">
                <p className="font-mono text-sm font-bold text-zinc-500">
                  NO PRODUCTS MATCH THE FILTER CRITERIA.
                </p>
                <button
                  onClick={() => {
                    setSelectedCategory(ALL_CATEGORY);
                    setSearchQuery("");
                    setSortBy("default");
                  }}
                  className="mt-4 text-xs font-black text-[#8aff00] uppercase tracking-widest hover:underline"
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
