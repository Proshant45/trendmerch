"use client";

import React from "react";
import Image from "next/image";
import Link from "next/link";
import { ArrowRight, ShieldCheck, Truck, RefreshCw } from "lucide-react";

import { CartProvider } from "@/components/storefront/cart-context";
import Navbar from "@/components/storefront/navbar";
import Footer from "@/components/storefront/footer";
import CartDrawer from "@/components/storefront/cart-drawer";
import CountdownTimer from "@/components/storefront/countdown-timer";
import ProductCard from "@/components/storefront/product-card";
import CustomerReviews from "@/components/storefront/customer-reviews";

import { preorders, readyStock } from "@/lib/mock-data";

export default function Home() {
  return (
    <CartProvider>
      <div
        className="bg-background text-foreground min-h-screen flex flex-col font-sans antialiased"
      >
        {/* Navigation */}
        <Navbar />

        {/* Hero Section */}
        <section className="relative overflow-hidden border-b border-border bg-muted/20 py-12 md:py-20 lg:py-24">
          <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
            <div className="grid grid-cols-1 lg:grid-cols-12 gap-12 lg:gap-8 items-center">
              {/* Left Column (Hero Content) */}
              <div className="lg:col-span-7 flex flex-col space-y-6 md:space-y-8">
                {/* Preorder status pill (single, earned kicker) */}
                <div className="inline-flex">
                  <span className="inline-flex items-center gap-1.5 rounded-full border border-brand-accent-ink/25 bg-brand-accent-ink/5 px-3 py-1 text-[11px] font-semibold text-brand-accent-ink">
                    <span className="h-1.5 w-1.5 rounded-full bg-brand-accent" aria-hidden />
                    Preorder Drop 01 live
                  </span>
                </div>

                {/* Main heading — captured Display: 700, -0.025em, 1.2 line-height */}
                <h1 className="text-4xl sm:text-5xl md:text-6xl font-bold tracking-tight leading-[1.15] text-foreground text-balance">
                  Dhaka Cyberpunk
                  <span className="block text-sm font-semibold uppercase tracking-[0.18em] text-brand-accent-ink mt-3">
                    Drop 01 — Preorder
                  </span>
                </h1>

                {/* Description */}
                <p className="text-muted-foreground text-sm sm:text-base max-w-xl font-medium leading-relaxed text-pretty">
                  Inspired by Dhaka&apos;s streets after midnight — neon rain, rickshaw spokes, and old tea stalls. Limited streetwear preorder drop. Production starts immediately when preorder closes.
                </p>

                {/* Countdown Timer Block */}
                <div className="flex flex-col space-y-3">
                  <span className="text-[10px] font-semibold uppercase tracking-[0.14em] text-muted-foreground">
                    Preorder closes in
                  </span>
                  <CountdownTimer />
                </div>

                {/* Specs and Pricing */}
                <div className="flex items-center space-x-8 border-y border-border py-4 max-w-xl">
                  <div>
                    <span className="block text-[10px] font-semibold text-muted-foreground uppercase tracking-[0.14em]">
                      Price
                    </span>
                    <span className="font-mono text-xl font-bold tabular-nums text-foreground">
                      1,200 BDT
                    </span>
                  </div>
                  <div className="h-8 w-px bg-border" />
                  <div>
                    <span className="block text-[10px] font-semibold text-muted-foreground uppercase tracking-[0.14em]">
                      Fabric
                    </span>
                    <span className="text-xs font-bold text-foreground">
                      240 GSM combed cotton
                    </span>
                  </div>
                  <div className="h-8 w-px bg-border" />
                  <div>
                    <span className="block text-[10px] font-semibold text-muted-foreground uppercase tracking-[0.14em]">
                      Fit
                    </span>
                    <span className="text-xs font-bold text-foreground">
                      Streetwear oversized
                    </span>
                  </div>
                </div>

                {/* Primary CTAs */}
                <div className="flex flex-col sm:flex-row space-y-3 sm:space-y-0 sm:space-x-4">
                  <Link
                    href="#drop"
                    className="inline-flex items-center justify-center rounded-lg bg-brand-accent px-6 py-3.5 text-xs font-bold uppercase tracking-[0.14em] text-white hover:bg-brand-accent-hover active:scale-[0.98] transition-all"
                  >
                    <span>Shop the drop</span>
                    <ArrowRight className="ml-2 h-4 w-4" />
                  </Link>
                  <Link
                    href="#shop"
                    className="inline-flex items-center justify-center rounded-lg border border-border bg-muted/50 px-6 py-3.5 text-xs font-bold uppercase tracking-[0.14em] text-foreground hover:bg-muted transition-all"
                  >
                    <span>View ready stock</span>
                  </Link>
                </div>
              </div>

              {/* Right Column (Hero Mockup Image Showcase) */}
              <div className="lg:col-span-5 relative flex justify-center">
                <div className="relative aspect-[3/4] w-full max-w-[360px] sm:max-w-[400px] overflow-hidden rounded-2xl border border-border bg-card transition-transform duration-500 hover:scale-[1.01]">
                  <Image
                    src="/images/neon_rickshaw_tee.jpg"
                    alt="Neon Rickshaw tee — Dhaka Cyberpunk Drop 01"
                    fill
                    priority
                    className="object-cover"
                  />
                  <div className="absolute inset-x-0 bottom-0 bg-gradient-to-t from-black/75 via-black/10 to-transparent p-6 flex items-end justify-between text-white">
                    <div>
                      <span className="text-xs font-bold block text-balance">
                        Neon Rickshaw tee
                      </span>
                      <span className="text-[10px] font-medium text-white/75">
                        Dhaka Cyberpunk Series
                      </span>
                    </div>
                    <span className="font-mono text-sm font-bold tabular-nums text-white">
                      1,200 BDT
                    </span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </section>

        {/* Section 1: Active Preorders Drop Grid */}
        <section id="drop" className="py-16 md:py-24 border-b border-border scroll-mt-16">
          <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
            <div className="flex flex-col md:flex-row md:items-end justify-between mb-12 gap-4">
              <div>
                <h2 className="text-2xl sm:text-3xl font-bold tracking-tight text-foreground text-balance">
                  Active drops — preorder
                </h2>
                <p className="mt-2 text-muted-foreground text-xs sm:text-sm max-w-lg text-pretty">
                  Made-to-order garments. Production begins as soon as the preorder closes in 4 days. Expected delivery in 10–14 days.
                </p>
              </div>
              <div className="mt-1 md:mt-0 flex items-center text-xs font-medium text-muted-foreground">
                <span>Production starts: July 15</span>
              </div>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-6 md:gap-8 max-w-4xl mx-auto">
              {preorders.map((product) => (
                <ProductCard key={product.id} {...product} />
              ))}
            </div>
          </div>
        </section>

        {/* Section 2: Ready Stock Grid */}
        <section id="shop" className="py-16 md:py-24 border-b border-border bg-muted/10 scroll-mt-16">
          <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
            <div className="flex flex-col md:flex-row md:items-end justify-between mb-12 gap-4">
              <div>
                <h2 className="text-2xl sm:text-3xl font-bold tracking-tight text-foreground text-balance">
                  Ready stock collection
                </h2>
                <p className="mt-2 text-muted-foreground text-xs sm:text-sm max-w-lg text-pretty">
                  Available in stock for immediate courier shipment across Bangladesh. Cash on delivery available at checkout.
                </p>
              </div>
              <div className="mt-1 md:mt-0">
                <span className="inline-flex items-center gap-1.5 text-xs font-medium text-muted-foreground">
                  <Truck className="h-3.5 w-3.5" aria-hidden />
                  Dispatch within 24 hours
                </span>
              </div>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-6 md:gap-8 max-w-4xl mx-auto">
              {readyStock.slice(0, 2).map((product) => (
                <ProductCard key={product.id} {...product} />
              ))}
            </div>
          </div>
        </section>

        {/* Customer Reviews Section */}
        <CustomerReviews />

        {/* Section 3: Brand Core Features — flat strip, no card chrome */}
        <section className="py-16 bg-muted/30 border-b border-border">
          <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
            <div className="grid grid-cols-1 md:grid-cols-3 divide-y md:divide-y-0 md:divide-x divide-border">
              {/* Feature 1 */}
              <div className="flex flex-col gap-3 md:px-8 md:first:pl-0 md:last:pr-0 py-6 md:py-0">
                <div className="flex items-center gap-2.5 text-brand-accent-ink">
                  <ShieldCheck className="h-5 w-5" aria-hidden />
                  <span className="text-[10px] font-semibold uppercase tracking-[0.16em] text-muted-foreground">
                    Fabric
                  </span>
                </div>
                <h3 className="text-sm font-semibold text-foreground">
                  240 GSM heavyweight combed cotton
                </h3>
                <p className="text-xs text-muted-foreground leading-relaxed text-pretty">
                  Premium heavyweight cotton, preshrunk and structured for a clean streetwear drape that holds shape after washing.
                </p>
              </div>

              {/* Feature 2 */}
              <div className="flex flex-col gap-3 md:px-8 md:first:pl-0 md:last:pr-0 py-6 md:py-0">
                <div className="flex items-center gap-2.5 text-brand-accent-ink">
                  <Truck className="h-5 w-5" aria-hidden />
                  <span className="text-[10px] font-semibold uppercase tracking-[0.16em] text-muted-foreground">
                    Delivery
                  </span>
                </div>
                <h3 className="text-sm font-semibold text-foreground">
                  Bangladesh-wide courier with tracking
                </h3>
                <p className="text-xs text-muted-foreground leading-relaxed text-pretty">
                  Dispatched within 24 hours for ready stock with full courier tracking IDs. Cash on delivery available.
                </p>
              </div>

              {/* Feature 3 */}
              <div className="flex flex-col gap-3 md:px-8 md:first:pl-0 md:last:pr-0 py-6 md:py-0">
                <div className="flex items-center gap-2.5 text-brand-accent-ink">
                  <RefreshCw className="h-5 w-5" aria-hidden />
                  <span className="text-[10px] font-semibold uppercase tracking-[0.16em] text-muted-foreground">
                    Production
                  </span>
                </div>
                <h3 className="text-sm font-semibold text-foreground">
                  Small-batch preorders, no waste
                </h3>
                <p className="text-xs text-muted-foreground leading-relaxed text-pretty">
                  Our drop model produces exactly what is ordered — preventing waste and keeping every run exclusive to the people who joined it.
                </p>
              </div>
            </div>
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
