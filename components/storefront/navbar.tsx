"use client";

import React, { useState, useEffect } from "react";
import Link from "next/link";
import Image from "next/image";
import { ShoppingBag, Search, Menu, X } from "lucide-react";
import { useCart } from "./cart-context";
import { checkCustomerAuth } from "@/features/auth/actions/customer-session";
import { preorders, readyStock } from "@/lib/mock-data";

export default function Navbar() {
  const { setIsCartOpen, cartCount } = useCart();
  const [isMobileMenuOpen, setIsMobileMenuOpen] = useState(false);
  const [mounted, setMounted] = useState(false);
  const [isAuthenticated, setIsAuthenticated] = useState(false);
  const [isSearchOpen, setIsSearchOpen] = useState(false);
  const [searchQuery, setSearchQuery] = useState("");
  const [announcementIndex, setAnnouncementIndex] = useState(0);

  const announcements = React.useMemo(() => [
    "Preorder Drop 01 is live — closing in 4 days",
    "Free delivery across Bangladesh on orders above 2,000 BDT",
    "Cash on delivery available for all ready-stock items"
  ], []);

  const allProducts = [...preorders, ...readyStock];
  const searchResults = searchQuery.trim()
    ? allProducts.filter(
        (product) =>
          product.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
          product.category.toLowerCase().includes(searchQuery.toLowerCase())
      )
    : [];

  useEffect(() => {
    // eslint-disable-next-line react-hooks/set-state-in-effect
    setMounted(true);
    async function checkAuth() {
      try {
        const auth = await checkCustomerAuth();
        setIsAuthenticated(auth.authenticated);
      } catch {
        setIsAuthenticated(false);
      }
    }
    checkAuth();

    const timer = setInterval(() => {
      setAnnouncementIndex((prev) => (prev + 1) % announcements.length);
    }, 4000);
    return () => clearInterval(timer);
  }, [announcements.length]);

  return (
    <>
      {/* Announcement Bar — Working Ink (cobalt reserved for selection / next step) */}
      <div className="bg-primary text-primary-foreground text-[11px] font-medium tracking-wide py-2 text-center relative overflow-hidden select-none border-b border-border">
        <div key={announcementIndex} className="inline-block px-4 transition-opacity duration-300">
          {announcements[announcementIndex]}
        </div>
      </div>

      <header className="sticky top-0 z-40 border-b border-border bg-background/80 backdrop-blur-md">
        <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
          <div className="flex h-16 items-center justify-between">
            {/* Logo */}
            <div className="flex items-center">
              <Link
                href="/"
                className="flex items-center h-8"
                aria-label="TrendMerch"
              >
                <svg
                  xmlns="http://www.w3.org/2000/svg"
                  viewBox="455 100 920 160"
                  className="h-8 w-auto"
                  fill="none"
                >
                  {/* Wordmark */}
                  <text
                    x="915"
                    y="240"
                    textAnchor="middle"
                    fontFamily="var(--font-sans), Arial, sans-serif"
                    fontSize="150"
                    fontWeight="900"
                    letterSpacing="-6"
                  >
                    <tspan fill="#09090b">Trend</tspan>
                    <tspan fill="var(--brand-accent)">Merch</tspan>
                  </text>
                </svg>
              </Link>
            </div>

            {/* Desktop Navigation */}
            <nav className="hidden md:flex space-x-10">
              <Link
                href="/shop"
                className="text-sm font-medium text-muted-foreground hover:text-foreground transition-colors"
              >
                Shop
              </Link>
              <Link
                href="/drop"
                className="text-sm font-medium text-muted-foreground hover:text-foreground transition-colors"
              >
                Drop
              </Link>
              <Link
                href={isAuthenticated ? "/account" : "/login"}
                className="text-sm font-medium text-muted-foreground hover:text-foreground transition-colors"
              >
                {isAuthenticated ? "Account" : "Login"}
              </Link>
            </nav>

            {/* Right Utilities */}
            <div className="flex items-center space-x-4">
              {/* Search */}
              <button
                onClick={() => setIsSearchOpen(true)}
                type="button"
                className="rounded-full p-2 text-muted-foreground hover:text-foreground hover:bg-accent transition-all"
                aria-label="Search"
              >
                <Search className="h-5 w-5" />
              </button>

              {/* Cart */}
              <button
                onClick={() => setIsCartOpen(true)}
                type="button"
                className="relative rounded-full p-2 text-muted-foreground hover:text-foreground hover:bg-accent transition-all"
                aria-label="Cart"
              >
                <ShoppingBag className="h-5 w-5" />
                {mounted && cartCount > 0 && (
                  <span className="absolute top-0 right-0 flex h-4 w-4 items-center justify-center rounded-full bg-brand-accent text-[10px] font-black text-white ring-2 ring-background">
                    {cartCount}
                  </span>
                )}
              </button>

              {/* Mobile Menu Button */}
              <button
                onClick={() => setIsMobileMenuOpen(!isMobileMenuOpen)}
                type="button"
                className="md:hidden rounded-full p-2 text-muted-foreground hover:text-foreground hover:bg-accent transition-all"
              >
                {isMobileMenuOpen ? (
                  <X className="h-5 w-5" />
                ) : (
                  <Menu className="h-5 w-5" />
                )}
              </button>
            </div>
          </div>
        </div>

        {/* Mobile Navigation Drawer */}
        {isMobileMenuOpen && (
          <div className="md:hidden border-t border-border bg-card px-4 py-4 space-y-3">
            <Link
              href="/shop"
              onClick={() => setIsMobileMenuOpen(false)}
              className="block rounded-lg px-3 py-2 text-base font-semibold text-muted-foreground hover:bg-accent hover:text-foreground transition-all"
            >
              Shop
            </Link>
            <Link
              href="/drop"
              onClick={() => setIsMobileMenuOpen(false)}
              className="block rounded-lg px-3 py-2 text-base font-semibold text-muted-foreground hover:bg-accent hover:text-foreground transition-all"
            >
              Drop
            </Link>
            <Link
              href={isAuthenticated ? "/account" : "/login"}
              onClick={() => setIsMobileMenuOpen(false)}
              className="block rounded-lg px-3 py-2 text-base font-semibold text-muted-foreground hover:bg-accent hover:text-foreground transition-all"
            >
              {isAuthenticated ? "Account" : "Login"}
            </Link>
          </div>
        )}
      </header>

      {/* Search Overlay Modal */}
      {isSearchOpen && (
        <div className="fixed inset-0 z-50 bg-background/95 backdrop-blur-md flex items-start justify-center pt-20 sm:pt-24 px-4 overflow-y-auto">
          <div className="w-full max-w-2xl bg-card border border-border rounded-2xl p-6 relative my-8 shadow-2xl">
            {/* Close Button */}
            <button
              onClick={() => {
                setIsSearchOpen(false);
                setSearchQuery("");
              }}
              className="absolute right-6 top-6 text-muted-foreground hover:text-brand-accent-ink active:scale-95 transition-all p-1"
              aria-label="Close search"
            >
              <X className="h-5 w-5" />
            </button>

{/* Title */}
            <div className="mb-6">
              <h2 className="text-lg font-semibold tracking-tight text-foreground">
                Search products
              </h2>
              <p className="mt-1 text-xs text-muted-foreground text-pretty">
                Find preorder drops and ready-stock items by name or category.
              </p>
            </div>

            {/* Input field */}
            <div className="relative mb-6">
              <Search className="absolute left-4 top-3.5 h-5 w-5 text-muted-foreground" />
              <input
                type="text"
                autoFocus
                placeholder="Try a T-shirt name or category (e.g. Cyberpunk)"
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
                className="w-full rounded-xl bg-muted/50 border border-border pl-12 pr-4 py-3.5 text-sm font-medium text-foreground placeholder:text-muted-foreground focus:outline-none focus:border-brand-accent-ink focus:ring-1 focus:ring-brand-accent-ink transition-all"
              />
            </div>

            {/* Popular Tags / Quick Filter Shortcuts */}
            <div className="mb-6">
              <span className="text-[10px] font-semibold text-muted-foreground uppercase tracking-[0.14em] block mb-2.5">
                Popular searches
              </span>
              <div className="flex flex-wrap gap-2">
                {["Cyberpunk", "Minimalist", "Ready Stock", "Preorder"].map((tag) => (
                  <button
                    key={tag}
                    onClick={() => {
                      if (tag === "Ready Stock") {
                        setSearchQuery("stock");
                      } else if (tag === "Preorder") {
                        setSearchQuery("pre");
                      } else {
                        setSearchQuery(tag);
                      }
                    }}
                    className="px-3 py-1.5 rounded-lg bg-muted text-[11px] font-medium text-muted-foreground border border-border hover:border-brand-accent-ink/30 hover:text-foreground transition-all active:scale-95"
                  >
                    {tag}
                  </button>
                ))}
              </div>
            </div>

            {/* Live Search Results */}
            {searchQuery.trim() && (
              <div className="border-t border-border pt-6 space-y-4">
                <span className="text-[10px] font-semibold text-muted-foreground uppercase tracking-[0.14em] block">
                  Results ({searchResults.length})
                </span>

                {searchResults.length > 0 ? (
                  <div className="grid grid-cols-1 sm:grid-cols-2 gap-4 max-h-[300px] overflow-y-auto pr-1">
                    {searchResults.map((product) => (
                      <Link
                        key={product.id}
                        href={`/products/${product.id}`}
                        onClick={() => {
                          setIsSearchOpen(false);
                          setSearchQuery("");
                        }}
                        className="flex items-center space-x-3.5 p-2.5 rounded-xl border border-border bg-muted/20 hover:border-brand-accent-ink/30 hover:bg-muted/40 transition-all group"
                      >
                        <div className="relative h-14 w-10 bg-secondary rounded overflow-hidden flex-shrink-0 border border-border">
                          <Image src={product.image} alt={product.name} fill className="object-cover" />
                        </div>
                        <div className="flex-grow min-w-0">
                          <span className="block text-xs font-semibold text-foreground group-hover:text-brand-accent-ink transition-colors truncate">
                            {product.name}
                          </span>
                          <span className="text-[10px] text-muted-foreground block mt-0.5">
                            {product.category}
                          </span>
                          <span className="text-[11px] font-semibold text-foreground block mt-1 font-mono tabular-nums">
                            {product.price.toLocaleString()} BDT
                          </span>
                        </div>
                      </Link>
                    ))}
                  </div>
                ) : (
                  <div className="text-center py-10 border border-dashed border-border rounded-xl">
                    <p className="text-muted-foreground text-xs font-medium">
                      No products match your search.
                    </p>
                  </div>
                )}
              </div>
            )}
          </div>
        </div>
      )}
    </>
  );
}
