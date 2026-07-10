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
        className={`${spaceGrotesk.variable} dark bg-[#09090b] text-white min-h-screen flex flex-col font-sans antialiased`}
      >
        {/* Navigation */}
        <Navbar />

        {/* Hero Section */}
        <section className="relative overflow-hidden border-b border-white/5 py-12 md:py-20 lg:py-24">
          {/* Cyberpunk Grid Background with Radial Fade */}
          <div className="absolute inset-0 -z-20 cyber-grid opacity-75 [mask-image:radial-gradient(ellipse_at_center,transparent_10%,black_80%)] pointer-events-none" />
          <div className="absolute inset-0 -z-10 bg-gradient-to-b from-transparent via-[#09090b]/50 to-[#09090b] pointer-events-none" />

          {/* Neon Glow Circle Behind Mockup */}
          <div className="absolute right-[-10%] top-[10%] -z-10 h-[400px] w-[400px] rounded-full bg-[#8aff00]/10 blur-[120px] pointer-events-none animate-pulse duration-[6000ms]" />
          <div className="absolute left-[-10%] bottom-[10%] -z-10 h-[300px] w-[300px] rounded-full bg-purple-500/5 blur-[100px] pointer-events-none" />

          <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
            <div className="grid grid-cols-1 lg:grid-cols-12 gap-12 lg:gap-8 items-center">
              {/* Left Column (Hero Content) */}
              <div className="lg:col-span-7 flex flex-col space-y-6 md:space-y-8">
                {/* Preorder Badge */}
                <div className="inline-flex">
                  <span className="inline-flex items-center rounded-full border border-[#8aff00]/30 bg-[#8aff00]/10 px-3 py-1 text-xs font-black uppercase tracking-widest text-[#8aff00]">
                    ● Preorder Drop Active
                  </span>
                </div>

                {/* Main Heading */}
                <h1 className="font-[family-name:var(--font-space-grotesk)] text-4xl sm:text-5xl md:text-6xl font-black uppercase tracking-tight leading-none text-white">
                  DHAKA CYBERPUNK <br />
                  <span className="text-[#8aff00] drop-shadow-[0_0_15px_rgba(138,255,0,0.4)]">{"// DROP 01"}</span>
                </h1>

                {/* Description */}
                <p className="text-zinc-400 text-sm sm:text-base max-w-xl font-medium leading-relaxed">
                  Inspired by Dhaka&apos;s streets after midnight—neon rain, rickshaw spokes, and old tea stalls. Limited streetwear preorder drop. Production starts immediately when preorder closes.
                </p>

                {/* Countdown Timer Block */}
                <div className="flex flex-col space-y-3">
                  <span className="text-[10px] font-black uppercase tracking-widest text-zinc-500">
                    Preorder Closes In:
                  </span>
                  <CountdownTimer />
                </div>

                {/* Specs and Pricing */}
                <div className="flex items-center space-x-8 border-y border-white/5 py-4 max-w-xl">
                  <div>
                    <span className="block text-[10px] font-bold text-zinc-500 uppercase tracking-wider">
                      Price
                    </span>
                    <span className="font-mono text-xl font-black text-white">
                      1,200 BDT
                    </span>
                  </div>
                  <div className="h-8 w-px bg-white/10" />
                  <div>
                    <span className="block text-[10px] font-bold text-zinc-500 uppercase tracking-wider">
                      Fabric
                    </span>
                    <span className="text-xs font-bold text-zinc-300">
                      240 GSM Combed Cotton
                    </span>
                  </div>
                  <div className="h-8 w-px bg-white/10" />
                  <div>
                    <span className="block text-[10px] font-bold text-zinc-500 uppercase tracking-wider">
                      Fit
                    </span>
                    <span className="text-xs font-bold text-zinc-300">
                      Streetwear Oversized
                    </span>
                  </div>
                </div>

                {/* Primary CTA */}
                <div className="flex flex-col sm:flex-row space-y-3 sm:space-y-0 sm:space-x-4">
                  <Link
                    href="#drop"
                    className="inline-flex items-center justify-center rounded-lg bg-[#8aff00] px-6 py-3.5 text-xs font-black uppercase tracking-widest text-black hover:bg-[#a3ff33] active:scale-[0.98] transition-all"
                  >
                    <span>Shop the Drop</span>
                    <ArrowRight className="ml-2 h-4 w-4" />
                  </Link>
                  <Link
                    href="#shop"
                    className="inline-flex items-center justify-center rounded-lg border border-white/10 bg-zinc-900/40 px-6 py-3.5 text-xs font-black uppercase tracking-widest text-white hover:bg-zinc-800 transition-all"
                  >
                    <span>View Ready Stock</span>
                  </Link>
                </div>
              </div>

              {/* Right Column (Hero Mockup Image Showcase) */}
              <div className="lg:col-span-5 relative flex justify-center">
                <div className="relative aspect-[3/4] w-full max-w-[360px] sm:max-w-[400px] overflow-hidden rounded-2xl border border-white/10 bg-zinc-900/60 shadow-2xl transition-transform duration-500 hover:scale-[1.02]">
                  <Image
                    src="/images/neon_rickshaw_tee.jpg"
                    alt="Featured Neon Rickshaw Tee"
                    fill
                    priority
                    className="object-cover"
                  />
                  <div className="absolute inset-x-0 bottom-0 bg-gradient-to-t from-black/80 via-transparent to-transparent p-6 flex items-end justify-between">
                    <div>
                      <span className="font-mono text-xs font-black text-white uppercase tracking-wider block">
                        Neon Rickshaw Tee
                      </span>
                      <span className="text-[10px] font-bold text-zinc-400">
                        Dhaka Cyberpunk Series
                      </span>
                    </div>
                    <span className="font-mono text-sm font-black text-[#8aff00]">
                      1,200 BDT
                    </span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </section>

        {/* Section 1: Active Preorders Drop Grid */}
        <section id="drop" className="py-16 md:py-24 border-b border-white/5 scroll-mt-16">
          <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
            <div className="flex flex-col md:flex-row md:items-end justify-between mb-12">
              <div>
                <span className="text-[10px] font-black uppercase tracking-widest text-[#8aff00] block mb-2">
                  {"// Preorder Collection"}
                </span>
                <h2 className="font-[family-name:var(--font-space-grotesk)] text-2xl sm:text-3xl font-black uppercase tracking-tight text-white">
                  Active Drops (Preorder)
                </h2>
                <p className="mt-2 text-zinc-400 text-xs sm:text-sm max-w-lg">
                  Made-to-order garments. Production begins as soon as the preorder closes in 4 days. Expected delivery in 10-14 days.
                </p>
              </div>
              <div className="mt-4 md:mt-0 flex items-center space-x-2 text-xs font-bold text-zinc-500">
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
        <section id="shop" className="py-16 md:py-24 border-b border-white/5 bg-zinc-950/20 scroll-mt-16">
          <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
            <div className="flex flex-col md:flex-row md:items-end justify-between mb-12">
              <div>
                <span className="text-[10px] font-black uppercase tracking-widest text-zinc-500 block mb-2">
                  {"// Dispatch Within 24 Hrs"}
                </span>
                <h2 className="font-[family-name:var(--font-space-grotesk)] text-2xl sm:text-3xl font-black uppercase tracking-tight text-white">
                  Ready Stock Collection
                </h2>
                <p className="mt-2 text-zinc-400 text-xs sm:text-sm max-w-lg">
                  Available in stock for immediate courier shipment across Bangladesh. COD option available.
                </p>
              </div>
              <div className="mt-4 md:mt-0">
                <span className="inline-flex items-center text-xs font-black uppercase tracking-widest text-zinc-400">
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
        <section className="py-16 bg-black/40">
          <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
            <div className="grid grid-cols-1 md:grid-cols-3 gap-8">
              {/* Feature 1 */}
              <div className="flex items-start space-x-4 p-6 rounded-xl border border-white/5 bg-zinc-900/20">
                <div className="rounded-lg p-2.5 bg-zinc-800/80 text-[#8aff00] flex-shrink-0">
                  <ShieldCheck className="h-6 w-6" />
                </div>
                <div>
                  <h3 className="font-mono text-sm font-black text-white uppercase tracking-wider">
                    240 GSM Heavy Cotton
                  </h3>
                  <p className="mt-2 text-xs text-zinc-400 leading-relaxed">
                    Premium heavyweight combed cotton fabric. Preshrunk, structured, and designed for a perfect streetwear drape.
                  </p>
                </div>
              </div>

              {/* Feature 2 */}
              <div className="flex items-start space-x-4 p-6 rounded-xl border border-white/5 bg-zinc-900/20">
                <div className="rounded-lg p-2.5 bg-zinc-800/80 text-[#8aff00] flex-shrink-0">
                  <Truck className="h-6 w-6" />
                </div>
                <div>
                  <h3 className="font-mono text-sm font-black text-white uppercase tracking-wider">
                    Bangladesh-Wide Delivery
                  </h3>
                  <p className="mt-2 text-xs text-zinc-400 leading-relaxed">
                    Fast courier shipping with full tracking IDs. Cash on Delivery (COD) available for all ready-stock products.
                  </p>
                </div>
              </div>

              {/* Feature 3 */}
              <div className="flex items-start space-x-4 p-6 rounded-xl border border-white/5 bg-zinc-900/20">
                <div className="rounded-lg p-2.5 bg-zinc-800/80 text-[#8aff00] flex-shrink-0">
                  <RefreshCw className="h-6 w-6" />
                </div>
                <div>
                  <h3 className="font-mono text-sm font-black text-white uppercase tracking-wider">
                    Sustainable Preorders
                  </h3>
                  <p className="mt-2 text-xs text-zinc-400 leading-relaxed">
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
