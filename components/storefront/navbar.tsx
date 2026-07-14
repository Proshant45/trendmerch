"use client";

import React, { useState, useEffect, useRef } from "react";
import Link from "next/link";
import Image from "next/image";
import { ShoppingBag, Search, Menu, X } from "lucide-react";
import { useCart } from "./cart-context";
import { checkCustomerAuth } from "@/features/auth/actions/customer-session";

export default function Navbar() {
  const { setIsCartOpen, cartCount } = useCart();
  const [isMobileMenuOpen, setIsMobileMenuOpen] = useState(false);
  const [mounted, setMounted] = useState(false);
  const [isAuthenticated, setIsAuthenticated] = useState(false);
  const [isSearchOpen, setIsSearchOpen] = useState(false);
  const [searchQuery, setSearchQuery] = useState("");
  const [announcementIndex, setAnnouncementIndex] = useState(0);
  const searchTriggerRef = useRef<HTMLButtonElement>(null);
  const searchDialogRef = useRef<HTMLDivElement>(null);

  const announcements = React.useMemo(() => [
    "New cultural moments, translated into merchandise",
    "Drop 01 — check the current assortment and campaign status",
    "Free delivery across Bangladesh on orders above 2,000 BDT",
    "Cash on delivery available for all ready-stock items"
  ], []);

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

  useEffect(() => {
    if (!isSearchOpen) return;

    const previousOverflow = document.body.style.overflow;
    const searchTrigger = searchTriggerRef.current;
    document.body.style.overflow = "hidden";

    return () => {
      document.body.style.overflow = previousOverflow;
      searchTrigger?.focus();
    };
  }, [isSearchOpen]);

  const closeSearch = () => {
    setIsSearchOpen(false);
    setSearchQuery("");
  };

  const handleSearchDialogKeyDown = (event: React.KeyboardEvent) => {
    if (event.key === "Escape") {
      event.preventDefault();
      closeSearch();
      return;
    }

    if (event.key !== "Tab") return;
    const focusable = searchDialogRef.current?.querySelectorAll<HTMLElement>(
      'button:not([disabled]), input:not([disabled]), a[href], [tabindex]:not([tabindex="-1"])'
    );
    if (!focusable?.length) return;
    const first = focusable[0];
    const last = focusable[focusable.length - 1];
    if (event.shiftKey && document.activeElement === first) {
      event.preventDefault();
      last.focus();
    } else if (!event.shiftKey && document.activeElement === last) {
      event.preventDefault();
      first.focus();
    }
  };

  return (
    <>
      {/* Announcement Bar — Working Ink (cobalt reserved for selection / next step) */}
      <div className="bg-primary text-primary-foreground text-xs font-medium py-2 text-center relative overflow-hidden select-none border-b border-border">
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
                <Image
                  src="/brand/trendmerch-logo.svg"
                  alt="TrendMerch"
                  width={1350}
                  height={320}
                  className="h-8 w-auto"
                  priority
                />
              </Link>
            </div>

            {/* Desktop Navigation */}
            <nav className="hidden md:flex items-center gap-8">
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
                Drops
              </Link>
              <Link
                href="/contact"
                className="text-sm font-medium text-muted-foreground hover:text-foreground transition-colors"
              >
                Custom & bulk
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
                ref={searchTriggerRef}
                onClick={() => setIsSearchOpen(true)}
                type="button"
                className="flex size-11 items-center justify-center rounded-full text-muted-foreground hover:text-foreground hover:bg-accent transition-all"
                aria-label="Search"
              >
                <Search className="h-5 w-5" />
              </button>

              {/* Cart */}
              <button
                onClick={() => setIsCartOpen(true)}
                type="button"
                className="relative flex size-11 items-center justify-center rounded-full text-muted-foreground hover:text-foreground hover:bg-accent transition-all"
                aria-label="Cart"
              >
                <ShoppingBag className="h-5 w-5" />
                {mounted && cartCount > 0 && (
                  <span className="absolute right-0 top-0 flex min-h-4 min-w-4 items-center justify-center rounded-full bg-brand-accent px-1 text-xs font-bold text-white ring-2 ring-background">
                    {cartCount}
                  </span>
                )}
              </button>

              {/* Mobile Menu Button */}
              <button
                onClick={() => setIsMobileMenuOpen(!isMobileMenuOpen)}
                type="button"
                className="md:hidden flex size-11 items-center justify-center rounded-full text-muted-foreground hover:text-foreground hover:bg-accent transition-all"
                aria-label={isMobileMenuOpen ? "Close navigation" : "Open navigation"}
                aria-expanded={isMobileMenuOpen}
                aria-controls="mobile-navigation"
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
          <div id="mobile-navigation" className="md:hidden border-t border-border bg-card px-4 py-4 space-y-3">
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
              Drops
            </Link>
            <Link
              href="/contact"
              onClick={() => setIsMobileMenuOpen(false)}
              className="block rounded-lg px-3 py-2 text-base font-semibold text-muted-foreground hover:bg-accent hover:text-foreground transition-all"
            >
              Custom & bulk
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
        <div
          className="fixed inset-0 z-50 bg-background/95 backdrop-blur-md flex items-start justify-center pt-20 sm:pt-24 px-4 overflow-y-auto"
          onKeyDown={handleSearchDialogKeyDown}
          onMouseDown={(event) => {
            if (event.target === event.currentTarget) closeSearch();
          }}
        >
          <div ref={searchDialogRef} role="dialog" aria-modal="true" aria-labelledby="storefront-search-title" className="relative my-8 w-full max-w-2xl rounded-xl border border-border bg-card p-6">
            {/* Close Button */}
            <button
              onClick={closeSearch}
                className="absolute right-4 top-4 flex size-11 items-center justify-center rounded-full text-muted-foreground hover:bg-muted hover:text-brand-accent-ink active:scale-95 transition-all"
              aria-label="Close search"
            >
              <X className="h-5 w-5" />
            </button>

{/* Title */}
            <div className="mb-6">
              <h2 id="storefront-search-title" className="text-lg font-semibold tracking-tight text-foreground">
                Search products
              </h2>
              <p className="mt-1 text-xs text-muted-foreground text-pretty">
                Find merchandise by product type, concept, collection, or name.
              </p>
            </div>

            <form action="/shop" onSubmit={closeSearch}>
            <div className="relative mb-6">
              <Search className="absolute left-4 top-3.5 h-5 w-5 text-muted-foreground" />
              <input
                type="text"
                name="q"
                autoFocus
                aria-label="Search products"
                placeholder="Try hoodies, caps, bags, anime, memes, or Bangla type"
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
                className="w-full rounded-xl bg-muted/50 border border-border pl-12 pr-4 py-3.5 text-sm font-medium text-foreground placeholder:text-muted-foreground focus:outline-none focus:border-brand-accent-ink focus:ring-1 focus:ring-brand-accent-ink transition-all"
              />
            </div>

            {/* Popular Tags / Quick Filter Shortcuts */}
            <div className="mb-6">
              <span className="mb-2.5 block text-xs font-semibold text-muted-foreground">
                Popular searches
              </span>
              <div className="flex flex-wrap gap-2">
                {["T-shirts", "Hoodies", "Caps", "Bags", "Anime", "Bangla type"].map((tag) => (
                  <Link
                    key={tag}
                    href={"/shop?q=" + encodeURIComponent(tag)}
                    onClick={closeSearch}
                    className="inline-flex min-h-11 items-center rounded-lg border border-border bg-muted px-3 text-xs font-medium text-muted-foreground hover:border-brand-accent-ink/30 hover:text-foreground transition-all active:scale-95"
                  >
                    {tag}
                  </Link>
                ))}
              </div>
            </div>

            <button type="submit" className="flex min-h-11 w-full items-center justify-center rounded-lg bg-primary px-5 text-sm font-semibold text-primary-foreground transition-colors hover:bg-primary/90">
              Search the catalogue
            </button>
            </form>
          </div>
        </div>
      )}
    </>
  );
}
