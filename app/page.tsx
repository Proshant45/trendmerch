"use client";

import React from "react";
import Image from "next/image";
import Link from "next/link";
import { Space_Grotesk } from "next/font/google";
import { ArrowRight, ShieldCheck, Truck, RefreshCw } from "lucide-react";

import { CartProvider } from "@/components/storefront/cart-context";
import Navbar from "@/components/storefront/navbar";
import Footer from "@/components/storefront/footer";
import CartDrawer from "@/components/storefront/cart-drawer";
import CountdownTimer from "@/components/storefront/countdown-timer";
import ProductCard from "@/components/storefront/product-card";
import CustomerReviews from "@/components/storefront/customer-reviews";

import { preorders, readyStock } from "@/lib/mock-data";

const spaceGrotesk = Space_Grotesk({
  subsets: ["latin"],
  variable: "--font-space-grotesk",
});

export default function Home() {
  return (
    <CartProvider>
      <div
        className={`${spaceGrotesk.variable} bg-background text-foreground min-h-screen flex flex-col font-sans antialiased`}
      >
        {/* Navigation */}
        <Navbar />

        {/* Hero Section */}
        <section className="relative overflow-hidden border-b border-border bg-muted/20 py-12 md:py-20 lg:py-24">
          <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
            <div className="grid grid-cols-1 lg:grid-cols-12 gap-12 lg:gap-8 items-center">
              {/* Left Column (Hero Content) */}
              <div className="lg:col-span-7 flex flex-col space-y-6 md:space-y-8">
                {/* Preorder Badge */}
                <div className="inline-flex">
                  <span className="inline-flex items-center rounded-full border border-brand-green-text/30 bg-brand-green-text/10 px-3 py-1 text-xs font-black uppercase tracking-widest text-brand-green-text">
                    ● Preorder Drop Active
                  </span>
                </div>

                {/* Main Heading */}
                <h1 className="font-[family-name:var(--font-space-grotesk)] text-4xl sm:text-5xl md:text-6xl font-black uppercase tracking-tight leading-none text-foreground">
                  DHAKA CYBERPUNK <br />
                  <span className="text-brand-green-text">{"// DROP 01"}</span>
                </h1>

                {/* Description */}
                <p className="text-muted-foreground text-sm sm:text-base max-w-xl font-medium leading-relaxed">
                  Inspired by Dhaka&apos;s streets after midnight—neon rain, rickshaw spokes, and old tea stalls. Limited streetwear preorder drop. Production starts immediately when preorder closes.
                </p>

                {/* Countdown Timer Block */}
                <div className="flex flex-col space-y-3">
                  <span className="text-[10px] font-black uppercase tracking-widest text-muted-foreground">
                    Preorder Closes In:
                  </span>
                  <CountdownTimer />
                </div>

                {/* Specs and Pricing */}
                <div className="flex items-center space-x-8 border-y border-border py-4 max-w-xl">
                  <div>
                    <span className="block text-[10px] font-bold text-muted-foreground uppercase tracking-wider">
                      Price
                    </span>
                    <span className="font-mono text-xl font-black text-foreground">
                      1,200 BDT
                    </span>
                  </div>
                  <div className="h-8 w-px bg-border" />
                  <div>
                    <span className="block text-[10px] font-bold text-muted-foreground uppercase tracking-wider">
                      Fabric
                    </span>
                    <span className="text-xs font-bold text-foreground">
                      240 GSM Combed Cotton
                    </span>
                  </div>
                  <div className="h-8 w-px bg-border" />
                  <div>
                    <span className="block text-[10px] font-bold text-muted-foreground uppercase tracking-wider">
                      Fit
                    </span>
                    <span className="text-xs font-bold text-foreground">
                      Streetwear Oversized
                    </span>
                  </div>
                </div>

                {/* Primary CTA */}
                <div className="flex flex-col sm:flex-row space-y-3 sm:space-y-0 sm:space-x-4">
                  <Link
                    href="#drop"
                    className="inline-flex items-center justify-center rounded-lg bg-brand-neon px-6 py-3.5 text-xs font-black uppercase tracking-widest text-black hover:bg-brand-neon-hover active:scale-[0.98] transition-all"
                  >
                    <span>Shop the Drop</span>
                    <ArrowRight className="ml-2 h-4 w-4" />
                  </Link>
                  <Link
                    href="#shop"
                    className="inline-flex items-center justify-center rounded-lg border border-border bg-muted/50 px-6 py-3.5 text-xs font-black uppercase tracking-widest text-foreground hover:bg-muted transition-all"
                  >
                    <span>View Ready Stock</span>
                  </Link>
                </div>
              </div>

              {/* Right Column (Hero Mockup Image Showcase) */}
              <div className="lg:col-span-5 relative flex justify-center">
                <div className="relative aspect-[3/4] w-full max-w-[360px] sm:max-w-[400px] overflow-hidden rounded-2xl border border-border bg-card shadow-md transition-transform duration-500 hover:scale-[1.02]">
                  <Image
                    src="/images/neon_rickshaw_tee.jpg"
                    alt="Featured Neon Rickshaw Tee"
                    fill
                    priority
                    className="object-cover"
                  />
                  <div className="absolute inset-x-0 bottom-0 bg-gradient-to-t from-black/80 via-transparent to-transparent p-6 flex items-end justify-between text-white">
                    <div>
                      <span className="font-mono text-xs font-black uppercase tracking-wider block">
                        Neon Rickshaw Tee
                      </span>
                      <span className="text-[10px] font-bold text-zinc-400">
                        Dhaka Cyberpunk Series
                      </span>
                    </div>
                    <span className="font-mono text-sm font-black text-brand-neon">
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
            <div className="flex flex-col md:flex-row md:items-end justify-between mb-12">
              <div>
                <span className="text-[10px] font-black uppercase tracking-widest text-brand-green-text block mb-2">
                  {"// Preorder Collection"}
                </span>
                <h2 className="font-[family-name:var(--font-space-grotesk)] text-2xl sm:text-3xl font-black uppercase tracking-tight text-foreground">
                  Active Drops (Preorder)
                </h2>
                <p className="mt-2 text-muted-foreground text-xs sm:text-sm max-w-lg">
                  Made-to-order garments. Production begins as soon as the preorder closes in 4 days. Expected delivery in 10-14 days.
                </p>
              </div>
              <div className="mt-4 md:mt-0 flex items-center space-x-2 text-xs font-bold text-muted-foreground">
                <span>Production Starts: July 15</span>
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
            <div className="flex flex-col md:flex-row md:items-end justify-between mb-12">
              <div>
                <span className="text-[10px] font-black uppercase tracking-widest text-muted-foreground block mb-2">
                  {"// Dispatch Within 24 Hrs"}
                </span>
                <h2 className="font-[family-name:var(--font-space-grotesk)] text-2xl sm:text-3xl font-black uppercase tracking-tight text-foreground">
                  Ready Stock Collection
                </h2>
                <p className="mt-2 text-muted-foreground text-xs sm:text-sm max-w-lg">
                  Available in stock for immediate courier shipment across Bangladesh. COD option available.
                </p>
              </div>
              <div className="mt-4 md:mt-0">
                <span className="inline-flex items-center text-xs font-black uppercase tracking-widest text-muted-foreground">
                  Quick Dispatch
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

        {/* Section 3: Brand Core Features */}
        <section className="py-16 bg-muted/30 border-b border-border">
          <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
            <div className="grid grid-cols-1 md:grid-cols-3 gap-8">
              {/* Feature 1 */}
              <div className="flex items-start space-x-4 p-6 rounded-xl border border-border bg-card shadow-sm">
                <div className="rounded-lg p-2.5 bg-muted text-brand-green-text flex-shrink-0">
                  <ShieldCheck className="h-6 w-6" />
                </div>
                <div>
                  <h3 className="font-mono text-sm font-black text-foreground uppercase tracking-wider">
                    240 GSM Heavy Cotton
                  </h3>
                  <p className="mt-2 text-xs text-muted-foreground leading-relaxed">
                    Premium heavyweight combed cotton fabric. Preshrunk, structured, and designed for a perfect streetwear drape.
                  </p>
                </div>
              </div>

              {/* Feature 2 */}
              <div className="flex items-start space-x-4 p-6 rounded-xl border border-border bg-card shadow-sm">
                <div className="rounded-lg p-2.5 bg-muted text-brand-green-text flex-shrink-0">
                  <Truck className="h-6 w-6" />
                </div>
                <div>
                  <h3 className="font-mono text-sm font-black text-foreground uppercase tracking-wider">
                    Bangladesh-Wide Delivery
                  </h3>
                  <p className="mt-2 text-xs text-muted-foreground leading-relaxed">
                    Fast courier shipping with full tracking IDs. Cash on Delivery (COD) available for all ready-stock products.
                  </p>
                </div>
              </div>

              {/* Feature 3 */}
              <div className="flex items-start space-x-4 p-6 rounded-xl border border-border bg-card shadow-sm">
                <div className="rounded-lg p-2.5 bg-muted text-brand-green-text flex-shrink-0">
                  <RefreshCw className="h-6 w-6" />
                </div>
                <div>
                  <h3 className="font-mono text-sm font-black text-foreground uppercase tracking-wider">
                    Sustainable Preorders
                  </h3>
                  <p className="mt-2 text-xs text-muted-foreground leading-relaxed">
                    Our drop model produces exactly what is ordered, preventing waste and ensuring unique, small-batch streetwear runs.
                  </p>
                </div>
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
