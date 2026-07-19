"use client";

import React, { useState, useEffect } from "react";
import Link from "next/link";
import Image from "next/image";
import { ShoppingCart, Search, Menu, X } from "lucide-react";
import { Dialog } from "@base-ui/react/dialog";
import { useCart } from "./cart-context";
import { CatalogueSearch } from "./catalogue-search";
import { checkCustomerAuth } from "@/features/auth/actions/customer-session";
import { useStorefrontConfiguration } from "./use-storefront-configuration";

export default function Navbar() {
  const configuration = useStorefrontConfiguration();
  const { setIsCartOpen, cartCount } = useCart();
  const [isMobileMenuOpen, setIsMobileMenuOpen] = useState(false);
  const [mounted, setMounted] = useState(false);
  const [isAuthenticated, setIsAuthenticated] = useState(false);
  const [isSearchOpen, setIsSearchOpen] = useState(false);
  const [announcementIndex, setAnnouncementIndex] = useState(0);

  const announcements = React.useMemo(
    () => configuration?.announcements ?? [],
    [configuration?.announcements],
  );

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

    if (announcements.length === 0) return;
    const timer = setInterval(() => setAnnouncementIndex((prev) => (prev + 1) % announcements.length), 4000);
    return () => clearInterval(timer);
  }, [announcements.length]);

  return (
    <>
      {/* Announcement Bar — Working Ink (cobalt reserved for selection / next step) */}
      {announcements.length > 0 ? <div className="bg-primary text-primary-foreground text-xs font-medium py-2 text-center relative overflow-hidden select-none border-b border-border">
        <div key={announcements[announcementIndex % announcements.length]?.id} className="inline-block px-4 transition-opacity duration-300">
          {announcements[announcementIndex % announcements.length]?.message}
          {announcements[announcementIndex % announcements.length]?.action_url ? <Link className="ml-2 underline underline-offset-2" href={announcements[announcementIndex % announcements.length].action_url!}>{announcements[announcementIndex % announcements.length].action_label}</Link> : null}
        </div>
      </div> : null}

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
                href={isAuthenticated ? "/account" : "/login"}
                className="text-sm font-medium text-muted-foreground hover:text-foreground transition-colors"
              >
                {isAuthenticated ? "Account" : "Login"}
              </Link>
            </nav>

            {/* Right Utilities */}
            <div className="flex items-center space-x-4">
              {/* Search */}
              <Dialog.Root open={isSearchOpen} onOpenChange={setIsSearchOpen}>
                <Dialog.Trigger
                  render={<button type="button" className="flex size-11 items-center justify-center rounded-full text-muted-foreground transition-colors hover:bg-accent hover:text-foreground" aria-label="Search" />}
                >
                  <Search className="h-5 w-5" aria-hidden />
                </Dialog.Trigger>
                <Dialog.Portal>
                  <Dialog.Backdrop className="fixed inset-0 z-50 bg-background/90 backdrop-blur-sm transition-opacity data-ending-style:opacity-0 data-starting-style:opacity-0" />
                  <Dialog.Popup className="fixed left-1/2 top-16 z-50 max-h-[calc(100svh-5rem)] w-[calc(100%-1.5rem)] max-w-2xl -translate-x-1/2 overflow-y-auto rounded-xl bg-card p-4 outline-none ring-1 ring-foreground/10 shadow-[0_4px_8px_rgb(0_0_0/0.08)] sm:top-24 sm:max-h-[calc(100svh-7rem)] sm:p-6">
                    <Dialog.Close className="absolute right-3 top-3 flex size-11 items-center justify-center rounded-md text-muted-foreground hover:bg-muted hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink/30" aria-label="Close search">
                      <X className="h-5 w-5" aria-hidden />
                    </Dialog.Close>
                    <div className="mb-5 pr-12">
                      <Dialog.Title className="text-xl font-semibold tracking-[-0.02em] text-foreground">What are you looking for?</Dialog.Title>
                      <Dialog.Description className="mt-1 text-sm text-muted-foreground text-pretty">Search merchandise, categories, and collections.</Dialog.Description>
                    </div>
                    <CatalogueSearch source="navbar" autoFocus onNavigate={() => setIsSearchOpen(false)} />
                  </Dialog.Popup>
                </Dialog.Portal>
              </Dialog.Root>

              {/* Cart */}
              <button
                onClick={() => setIsCartOpen(true)}
                type="button"
                className="relative flex size-11 items-center justify-center rounded-full text-muted-foreground hover:text-foreground hover:bg-accent transition-all"
                aria-label="Cart"
              >
                <ShoppingCart className="h-5 w-5" />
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
              href={isAuthenticated ? "/account" : "/login"}
              onClick={() => setIsMobileMenuOpen(false)}
              className="block rounded-lg px-3 py-2 text-base font-semibold text-muted-foreground hover:bg-accent hover:text-foreground transition-all"
            >
              {isAuthenticated ? "Account" : "Login"}
            </Link>
          </div>
        )}
      </header>

    </>
  );
}
