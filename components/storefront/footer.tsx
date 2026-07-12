"use client";

import React, { useState } from "react";
import Link from "next/link";
import { MapPin } from "lucide-react";

export default function Footer() {
  const [signupMessage, setSignupMessage] = useState<string | null>(null);

  return (
    <footer className="border-t border-border bg-secondary/40 py-12 mt-auto">
      <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
        <div className="grid grid-cols-1 md:grid-cols-12 gap-8 md:gap-12 pb-8 border-b border-border">
          {/* Branding column */}
          <div className="md:col-span-5 flex flex-col space-y-4">
            <Link href="/" className="w-fit block" aria-label="TrendMerch">
              <svg
                xmlns="http://www.w3.org/2000/svg"
                viewBox="455 80 920 280"
                className="h-14 w-auto"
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

                {/* Descriptor */}
                <text
                  x="915"
                  y="330"
                  textAnchor="middle"
                  fill="#71717A"
                  fontFamily="var(--font-sans), Arial, sans-serif"
                  fontSize="48"
                  fontWeight="800"
                  letterSpacing="6"
                >
                  {"WEAR WHAT'S TRENDING"}
                </text>
              </svg>
            </Link>
            <p className="text-xs text-muted-foreground max-w-xs leading-relaxed font-medium">
              Bangladesh-focused social-commerce streetwear label. Re-imagining cultural symbols through heavy cotton aesthetics.
            </p>
            <div className="flex items-center space-x-2 text-muted-foreground text-xs font-semibold">
              <MapPin className="h-3.5 w-3.5 text-brand-accent-ink shrink-0" />
              <span>House 42, Road 11, Banani, Dhaka, Bangladesh</span>
            </div>
            <div className="flex space-x-3 pt-2">
              <Link
                href="https://instagram.com"
                target="_blank"
                className="p-2 rounded-full border border-border hover:border-brand-accent-ink text-muted-foreground hover:text-brand-accent-ink transition-colors"
                aria-label="Instagram"
              >
                <svg className="h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                  <rect x="2" y="2" width="20" height="20" rx="5" ry="5" />
                  <path d="M16 11.37A4 4 0 1 1 12.63 8 4 4 0 0 1 16 11.37z" />
                  <line x1="17.5" y1="6.5" x2="17.51" y2="6.5" />
                </svg>
              </Link>
              <Link
                href="https://facebook.com"
                target="_blank"
                className="p-2 rounded-full border border-border hover:border-brand-accent-ink text-muted-foreground hover:text-brand-accent-ink transition-colors"
                aria-label="Facebook"
              >
                <svg className="h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                  <path d="M18 2h-3a5 5 0 0 0-5 5v3H7v4h3v8h4v-8h3l1-4h-4V7a1 1 0 0 1 1-1h3z" />
                </svg>
              </Link>
            </div>
          </div>

          {/* Quick links */}
          <div className="md:col-span-3 flex flex-col space-y-3">
            <span className="font-mono text-xs font-black uppercase text-muted-foreground tracking-wider">
              Navigation
            </span>
            <Link href="/shop" className="text-xs font-bold text-muted-foreground hover:text-foreground transition-colors w-fit">
              Ready Stock Shop
            </Link>
            <Link href="/drop" className="text-xs font-bold text-muted-foreground hover:text-foreground transition-colors w-fit">
              Drop Campaign
            </Link>
            <Link href="/about" className="text-xs font-bold text-muted-foreground hover:text-foreground transition-colors w-fit">
              About Us
            </Link>
            <Link href="/terms" className="text-xs font-bold text-muted-foreground hover:text-foreground transition-colors w-fit">
              Terms of Service
            </Link>
            <Link href="/contact" className="text-xs font-bold text-muted-foreground hover:text-foreground transition-colors w-fit">
              Contact Support
            </Link>
          </div>

          {/* Newsletter */}
          <div className="md:col-span-4 flex flex-col space-y-3">
            <span className="font-mono text-xs font-black uppercase text-muted-foreground tracking-wider">
              Stay Notified
            </span>
            <p className="text-xs text-muted-foreground leading-normal font-medium">
              Subscribe to get SMS/Email alerts the second a new preorder drop goes live.
            </p>
            <form
              onSubmit={(e) => {
                e.preventDefault();
                setSignupMessage(
                  "Thanks — newsletter signup will be available when messaging is connected."
                );
              }}
              className="flex space-x-2 mt-2"
            >
              <label htmlFor="newsletter-email" className="sr-only">
                Email address for preorder drop alerts
              </label>
              <input
                type="email"
                id="newsletter-email"
                placeholder="ENTER YOUR EMAIL"
                required
                aria-describedby={signupMessage ? "newsletter-status" : undefined}
                className="flex-1 rounded bg-muted border border-border px-3 py-2 text-xs font-bold uppercase tracking-wider text-foreground placeholder-muted-foreground/60 focus:outline-none focus:border-brand-accent-ink focus:ring-1 focus:ring-brand-accent-ink transition-all"
              />
              <button
                type="submit"
                className="bg-primary hover:bg-primary/90 text-primary-foreground px-4 py-2 rounded text-xs font-black uppercase tracking-widest transition-colors"
              >
                JOIN
              </button>
            </form>
            <p id="newsletter-status" role="status" className="min-h-5 text-xs text-muted-foreground">
              {signupMessage}
            </p>
          </div>
        </div>

        {/* Bottom block */}
        <div className="pt-6 flex flex-col sm:flex-row items-center justify-between text-[10px] text-muted-foreground font-bold">
          <span>© {new Date().getFullYear()} TRENDMERCH. ALL RIGHTS RESERVED.</span>
          <span className="mt-2 sm:mt-0 font-mono tracking-widest text-[9px]">
            MADE IN BANGLADESH {"//"} DHAKA CITY
          </span>
        </div>
      </div>
    </footer>
  );
}
