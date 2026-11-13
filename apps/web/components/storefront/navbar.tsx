"use client";

import React, { useState, useEffect } from "react";
import Link from "next/link";
import Image from "next/image";
import { ShoppingCart, Search, Menu, X, UserRound } from "lucide-react";
import { usePathname } from "next/navigation";
import { Dialog } from "@base-ui/react/dialog";
import { useCart } from "./cart-context";
import { CatalogueSearch } from "./catalogue-search";
import { checkCustomerAuth } from "@/features/auth/actions/customer-session";
import { useStorefrontConfiguration } from "./use-storefront-configuration";
import { useActiveDrop } from "./use-active-drop";

export default function Navbar() {
  const pathname = usePathname();
  const configuration = useStorefrontConfiguration();
  const hasActiveDrop = useActiveDrop();
  const { setIsCartOpen, cartCount } = useCart();
  const [isMobileMenuOpen, setIsMobileMenuOpen] = useState(false);
  const [mounted, setMounted] = useState(false);
  const [isAuthenticated, setIsAuthenticated] = useState(false);
  const [isSearchOpen, setIsSearchOpen] = useState(false);
  const [announcementIndex, setAnnouncementIndex] = useState(0);
  const [reducedMotion, setReducedMotion] = useState(false);

  const announcements = React.useMemo(
    () => (configuration?.announcements ?? []).filter(
      (announcement) =>
        hasActiveDrop ||
        !announcement.action_url ||
        !/^\/drops?(?:\/|$)/.test(announcement.action_url),
    ),
    [configuration?.announcements, hasActiveDrop],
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

  }, []);

  useEffect(() => {
    const query = window.matchMedia("(prefers-reduced-motion: reduce)");
    const update = () => setReducedMotion(query.matches);
    update();
    query.addEventListener("change", update);
    return () => query.removeEventListener("change", update);
  }, []);

  useEffect(() => {
    if (announcements.length <= 1 || reducedMotion) return;
    const timer = setInterval(() => setAnnouncementIndex((prev) => (prev + 1) % announcements.length), 4000);
    return () => clearInterval(timer);
  }, [announcements.length, reducedMotion]);

  return (
    <>
      {/* Announcement Bar — Working Ink (cobalt reserved for selection / next step) */}
      {announcements.length > 0 ? <div className="bg-primary text-primary-foreground text-xs font-medium py-2 text-center relative overflow-hidden select-none border-b border-border">
        <div key={announcements[announcementIndex % announcements.length]?.id} className="inline-block px-4 transition-opacity duration-300">
          {announcements[announcementIndex % announcements.length]?.message}
          {announcements[announcementIndex % announcements.length]?.action_url ? <Link className="ml-2 underline underline-offset-2" href={announcements[announcementIndex % announcements.length].action_url!}>{announcements[announcementIndex % announcements.length].action_label}</Link> : null}
        </div>
      </div> : null}

      <Dialog.Root open={isMobileMenuOpen} onOpenChange={setIsMobileMenuOpen}>
      <header className="sticky top-0 z-40 border-b border-border bg-background/90 backdrop-blur-md">
        <div className="mx-auto max-w-[1800px] px-4 sm:px-6 lg:px-8">
          <div className="relative flex h-16 items-center justify-between md:h-[4.5rem]">
            {/* Logo */}
            <div className="flex shrink-0 items-center">
              <Link
                href="/"
                className="flex items-center"
                aria-label="TrendMerch"
              >
                <Image
                  src="/brand/trendmerch-logo.svg"
                  alt="TrendMerch"
                  width={1350}
                  height={320}
                  className="h-8 w-auto md:h-9"
                  preload
                />
              </Link>
            </div>

            {/* Desktop Navigation */}
            <nav className="absolute left-1/2 top-0 bottom-0 -translate-x-1/2 hidden items-stretch gap-1 md:flex" aria-label="Primary navigation">
              <Link
                href="/shop"
                aria-current={isShopPath(pathname) ? "page" : undefined}
                className={navLinkClass(isShopPath(pathname))}
              >
                Shop
              </Link>
              {hasActiveDrop ? (
                <Link
                  href="/drop"
                  aria-current={isDropPath(pathname) ? "page" : undefined}
                  className={navLinkClass(isDropPath(pathname))}
                >
                  Drops
                </Link>
              ) : null}
            </nav>

            {/* Right Utilities */}
            <div className="ml-auto flex items-center gap-1">
              {/* Search */}
              <Dialog.Root open={isSearchOpen} onOpenChange={setIsSearchOpen}>
                <Dialog.Trigger
                  render={<button type="button" className="flex size-11 items-center justify-center rounded-full text-muted-foreground transition-colors hover:bg-accent hover:text-foreground" aria-label="Search" />}
                >
                  <Search className="h-5 w-5" aria-hidden />
                </Dialog.Trigger>
                <Dialog.Portal>
                  <Dialog.Backdrop className="fixed inset-0 z-50 bg-background/90 backdrop-blur-sm transition-opacity data-ending-style:opacity-0 data-starting-style:opacity-0" />
                  <Dialog.Popup className="fixed left-1/2 top-16 z-50 max-h-[calc(100svh-5rem)] w-[calc(100%-1.5rem)] max-w-2xl -translate-x-1/2 overflow-y-auto rounded-xl bg-card p-4 outline-none ring-1 ring-foreground/10 shadow-[0_4px_8px_rgb(0_0_0/0.08)] transition-[transform,opacity] duration-150 data-ending-style:-translate-y-2 data-ending-style:opacity-0 data-starting-style:-translate-y-2 data-starting-style:opacity-0 motion-reduce:transition-none sm:top-24 sm:max-h-[calc(100svh-7rem)] sm:p-6">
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

              {/* Account */}
              <Link
                href={isAuthenticated ? "/account" : "/login"}
                className="hidden min-h-11 items-center gap-2 rounded-md px-3 text-base font-semibold text-muted-foreground transition-colors hover:bg-accent hover:text-foreground md:inline-flex"
                aria-current={pathname === "/account" || pathname === "/login" ? "page" : undefined}
              >
                <UserRound className="size-5" aria-hidden />
                {isAuthenticated ? "Account" : "Login"}
              </Link>

              {/* Cart */}
              <button
                onClick={() => setIsCartOpen(true)}
                type="button"
                className="relative flex size-11 items-center justify-center rounded-full text-muted-foreground transition-colors hover:bg-accent hover:text-foreground"
                aria-label="Cart"
              >
                <ShoppingCart className="h-5 w-5" />
                {mounted && cartCount > 0 && (
                  <span className="absolute right-1 top-1 flex min-h-4 min-w-4 items-center justify-center rounded-full bg-brand-accent px-1 text-xs font-bold text-white ring-2 ring-background">
                    {cartCount}
                  </span>
                )}
              </button>

              {/* Mobile Menu Button */}
              <Dialog.Trigger
                render={<button type="button" className="flex size-11 items-center justify-center rounded-full text-muted-foreground transition-colors hover:bg-accent hover:text-foreground md:hidden" aria-label="Open navigation" />}
              >
                <Menu className="h-5 w-5" aria-hidden />
              </Dialog.Trigger>
            </div>
          </div>
        </div>
      </header>

        <Dialog.Portal>
          <Dialog.Backdrop className="fixed inset-0 z-50 bg-black/55 transition-opacity duration-200 data-ending-style:opacity-0 data-starting-style:opacity-0 motion-reduce:transition-none md:hidden" />
          <Dialog.Popup className="fixed inset-y-0 right-0 z-50 flex h-dvh w-[min(22rem,88vw)] flex-col border-l border-border bg-card p-5 shadow-2xl outline-none transition-[transform,opacity] duration-200 ease-out data-ending-style:translate-x-full data-ending-style:opacity-0 data-starting-style:translate-x-full data-starting-style:opacity-0 motion-reduce:transition-none md:hidden">
            <div className="flex items-center justify-between border-b border-border pb-4">
              <Dialog.Title className="text-lg font-semibold">Navigation</Dialog.Title>
              <Dialog.Close className="flex size-11 items-center justify-center rounded-full text-muted-foreground transition-colors hover:bg-accent hover:text-foreground" aria-label="Close navigation">
                <X className="size-5" aria-hidden />
              </Dialog.Close>
            </div>
            <nav aria-label="Mobile navigation" className="mt-5 space-y-2">
            <Link
              href="/shop"
              onClick={() => setIsMobileMenuOpen(false)}
              className="flex min-h-12 items-center rounded-lg px-3 text-base font-semibold text-muted-foreground transition-colors hover:bg-accent hover:text-foreground"
            >
              Shop
            </Link>
            {hasActiveDrop ? (
              <Link
                href="/drop"
                onClick={() => setIsMobileMenuOpen(false)}
                className="flex min-h-12 items-center rounded-lg px-3 text-base font-semibold text-muted-foreground transition-colors hover:bg-accent hover:text-foreground"
              >
                Drops
              </Link>
            ) : null}
            <Link
              href="/track-order"
              onClick={() => setIsMobileMenuOpen(false)}
              className="flex min-h-12 items-center rounded-lg px-3 text-base font-semibold text-muted-foreground transition-colors hover:bg-accent hover:text-foreground"
            >
              Track Order
            </Link>
            <Link
              href={isAuthenticated ? "/account" : "/login"}
              onClick={() => setIsMobileMenuOpen(false)}
              className="flex min-h-12 items-center rounded-lg px-3 text-base font-semibold text-muted-foreground transition-colors hover:bg-accent hover:text-foreground"
            >
              {isAuthenticated ? "Account" : "Login"}
            </Link>
            </nav>
          </Dialog.Popup>
        </Dialog.Portal>
      </Dialog.Root>

    </>
  );
}

function isShopPath(pathname: string) {
  return pathname === "/shop" || pathname.startsWith("/shop/") || pathname.startsWith("/products/") || pathname.startsWith("/collections/")
}

function isDropPath(pathname: string) {
  return pathname === "/drop" || pathname.startsWith("/drops/")
}

function navLinkClass(active: boolean) {
  return `relative inline-flex items-center px-3.5 text-base font-semibold transition-colors after:absolute after:inset-x-3.5 after:bottom-0 after:h-0.5 after:bg-foreground after:transition-transform ${
    active
      ? "text-foreground after:scale-x-100"
      : "text-muted-foreground hover:text-foreground after:scale-x-0"
  }`
}
