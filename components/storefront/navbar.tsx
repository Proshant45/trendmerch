"use client";

import React, { useState, useEffect } from "react";
import Link from "next/link";
import { ShoppingBag, Search, Menu, X } from "lucide-react";
import { useCart } from "./cart-context";
import { checkCustomerAuth } from "@/features/auth/actions/customer-session";

export default function Navbar() {
  const { setIsCartOpen, cartCount } = useCart();
  const [isMobileMenuOpen, setIsMobileMenuOpen] = useState(false);
  const [mounted, setMounted] = useState(false);
  const [isAuthenticated, setIsAuthenticated] = useState(false);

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

  return (
    <header className="sticky top-0 z-40 border-b border-white/5 bg-[#09090b]/80 backdrop-blur-md">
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
                viewBox="0 0 1600 440"
                className="h-8 w-auto"
                fill="none"
              >
                <defs>
                  <path
                    id="shirt"
                    d="M132 72c18 35 49 54 84 54s66-19 84-54l76 28c17 6 30 20 36 37l27 79c7 20-1 42-20 52l-61 34-29-50v105c0 24-19 43-43 43H146c-24 0-43-19-43-43V252l-29 50-61-34c-19-10-27-32-20-52l27-79c6-17 19-31 36-37z"
                  />
                  <clipPath id="shirtClip">
                    <use href="#shirt" />
                  </clipPath>
                </defs>

                {/* Symbol */}
                <g transform="translate(38 18)">
                  <use href="#shirt" fill="#8aff00" />
                  <g clipPath="url(#shirtClip)">
                    <path
                      d="M78 329l92-104 55 55 104-118-31-2 75-44-19 84-22-30-106 121-56-55-71 81z"
                      fill="#09090b"
                    />
                    <rect x="103" y="335" width="42" height="65" rx="8" fill="#FFFFFF" />
                  </g>
                </g>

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
                  <tspan fill="#FFFFFF">Trend</tspan>
                  <tspan fill="#8aff00">Merch</tspan>
                </text>

                {/* Descriptor */}
                <text
                  x="915"
                  y="315"
                  textAnchor="middle"
                  fill="#71717A"
                  fontFamily="var(--font-sans), Arial, sans-serif"
                  fontSize="32"
                  fontWeight="700"
                  letterSpacing="8"
                >
                  {"WEAR WHAT'S TRENDING"}
                </text>
              </svg>
            </Link>
          </div>

          {/* Desktop Navigation */}
          <nav className="hidden md:flex space-x-10">
            <Link
              href="/shop"
              className="text-sm font-medium text-zinc-400 hover:text-white transition-colors"
            >
              SHOP
            </Link>
            <Link
              href="/drop"
              className="text-sm font-medium text-zinc-400 hover:text-white transition-colors"
            >
              DROP
            </Link>
            <Link
              href={isAuthenticated ? "/account" : "/login"}
              className="text-sm font-medium text-zinc-400 hover:text-white transition-colors"
            >
              {isAuthenticated ? "ACCOUNT" : "LOGIN"}
            </Link>
          </nav>

          {/* Right Utilities */}
          <div className="flex items-center space-x-4">
            {/* Search */}
            <button
              type="button"
              className="rounded-full p-2 text-zinc-400 hover:text-white hover:bg-white/5 transition-all"
              aria-label="Search"
            >
              <Search className="h-5 w-5" />
            </button>

            {/* Cart */}
            <button
              onClick={() => setIsCartOpen(true)}
              type="button"
              className="relative rounded-full p-2 text-zinc-400 hover:text-white hover:bg-white/5 transition-all"
              aria-label="Cart"
            >
              <ShoppingBag className="h-5 w-5" />
              {mounted && cartCount > 0 && (
                <span className="absolute top-0 right-0 flex h-4 w-4 items-center justify-center rounded-full bg-[#8aff00] text-[10px] font-black text-black ring-2 ring-[#09090b]">
                  {cartCount}
                </span>
              )}
            </button>

            {/* Mobile Menu Button */}
            <button
              onClick={() => setIsMobileMenuOpen(!isMobileMenuOpen)}
              type="button"
              className="md:hidden rounded-full p-2 text-zinc-400 hover:text-white hover:bg-white/5 transition-all"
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
        <div className="md:hidden border-t border-white/5 bg-[#09090b] px-4 py-4 space-y-3">
          <Link
            href="/shop"
            onClick={() => setIsMobileMenuOpen(false)}
            className="block rounded-lg px-3 py-2 text-base font-semibold text-zinc-400 hover:bg-white/5 hover:text-white transition-all"
          >
            SHOP
          </Link>
          <Link
            href="/drop"
            onClick={() => setIsMobileMenuOpen(false)}
            className="block rounded-lg px-3 py-2 text-base font-semibold text-zinc-400 hover:bg-white/5 hover:text-white transition-all"
          >
            DROP
          </Link>
          <Link
            href={isAuthenticated ? "/account" : "/login"}
            onClick={() => setIsMobileMenuOpen(false)}
            className="block rounded-lg px-3 py-2 text-base font-semibold text-zinc-400 hover:bg-white/5 hover:text-white transition-all"
          >
            {isAuthenticated ? "ACCOUNT" : "LOGIN"}
          </Link>
        </div>
      )}
    </header>
  );
}
