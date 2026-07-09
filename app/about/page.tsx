"use client";

import React from "react";
import { Space_Grotesk } from "next/font/google";
import { Shield, Sparkles, Earth } from "lucide-react";

import { CartProvider } from "@/components/storefront/cart-context";
import Navbar from "@/components/storefront/navbar";
import Footer from "@/components/storefront/footer";
import CartDrawer from "@/components/storefront/cart-drawer";

const spaceGrotesk = Space_Grotesk({
  subsets: ["latin"],
  variable: "--font-space-grotesk",
});

export default function About() {
  return (
    <CartProvider>
      <div
        className={`${spaceGrotesk.variable} dark bg-[#09090b] text-white min-h-screen flex flex-col font-sans antialiased`}
      >
        {/* Navigation */}
        <Navbar />

        {/* About Hero Section */}
        <section className="relative overflow-hidden border-b border-white/5 py-16 md:py-24">
          {/* Cyberpunk Grid Background */}
          <div className="absolute inset-0 -z-20 cyber-grid opacity-50 [mask-image:radial-gradient(ellipse_at_center,transparent_20%,black_80%)] pointer-events-none" />
          <div className="absolute inset-0 -z-10 bg-gradient-to-b from-transparent via-[#09090b]/40 to-[#09090b] pointer-events-none" />

          {/* Ambient Glows */}
          <div className="absolute right-[-10%] top-[10%] -z-10 h-[300px] w-[300px] rounded-full bg-[#8aff00]/5 blur-[120px] pointer-events-none" />
          <div className="absolute left-[-10%] bottom-[10%] -z-10 h-[250px] w-[250px] rounded-full bg-purple-500/5 blur-[90px] pointer-events-none" />

          <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8 text-center">
            <span className="text-[10px] font-black uppercase tracking-widest text-[#8aff00] block mb-3">
              ● Re-Imagining Cultural Heritage
            </span>
            <h1 className="font-[family-name:var(--font-space-grotesk)] text-4xl sm:text-5xl md:text-6xl font-black uppercase tracking-tight text-white max-w-4xl mx-auto leading-none">
              WEAR WHAT&apos;S <span className="text-[#8aff00] drop-shadow-[0_0_15px_rgba(138,255,0,0.3)]">TRENDING</span>
            </h1>
            <p className="mt-4 text-zinc-400 text-sm sm:text-base max-w-2xl mx-auto font-medium leading-relaxed">
              TrendMerch is a Dhaka-based social-commerce streetwear label. We bridge the gap between rich Bangladeshi local symbols and modern streetwear design.
            </p>
          </div>
        </section>

        {/* Core Narrative / Philosophy */}
        <section className="py-16 md:py-24 border-b border-white/5">
          <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
            <div className="grid grid-cols-1 lg:grid-cols-12 gap-12 items-center">
              <div className="lg:col-span-7 space-y-6">
                <span className="text-[10px] font-black uppercase tracking-widest text-[#8aff00] block">
                  {"// The Narrative"}
                </span>
                <h2 className="font-[family-name:var(--font-space-grotesk)] text-2xl sm:text-3xl font-black uppercase tracking-tight text-white leading-tight">
                  Inspired by Dhaka after Midnight
                </h2>
                <div className="space-y-4 text-sm text-zinc-400 font-medium leading-relaxed">
                  <p>
                    Dhaka is a city that never really sleeps. From the colorful hand-painted rickshaw boards reflecting under streetlamps, to the steam rising from local tea stalls, cultural motifs are painted into every corner.
                  </p>
                  <p>
                    We believe these local symbols shouldn&apos;t just live in memories—they belong on the streets. TrendMerch reinterprets these traditional aesthetics through a modern, tech-focused cyberpunk lens, giving youth a premium medium to carry their cultural identity.
                  </p>
                </div>
              </div>

              {/* Graphic visual box */}
              <div className="lg:col-span-5 relative flex justify-center">
                <div className="w-full max-w-[400px] aspect-[4/3] rounded-2xl border border-white/10 bg-zinc-900/40 p-8 flex flex-col justify-between shadow-2xl relative overflow-hidden">
                  <div className="absolute top-0 right-0 translate-x-[20%] translate-y-[-20%] -z-10 h-[200px] w-[200px] rounded-full bg-[#8aff00]/5 blur-[60px] pointer-events-none" />
                  <div>
                    <span className="font-mono text-xs font-black text-[#8aff00] tracking-widest block uppercase mb-1">
                      Made in Bangladesh
                    </span>
                    <h3 className="font-[family-name:var(--font-space-grotesk)] text-xl font-black uppercase tracking-tight text-white">
                      Dhaka City <br />
                      Street Canvas
                    </h3>
                  </div>
                  <p className="text-[10px] font-bold text-zinc-500 font-mono tracking-wider uppercase">
                    EST. 2026 // DHAKA, BD
                  </p>
                </div>
              </div>
            </div>
          </div>
        </section>

        {/* Core Values / Features */}
        <section className="py-16 md:py-24 bg-black/20">
          <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
            <div className="text-center mb-16">
              <span className="text-[10px] font-black uppercase tracking-widest text-zinc-500 block mb-2">
                {"// Our Values"}
              </span>
              <h2 className="font-[family-name:var(--font-space-grotesk)] text-2xl sm:text-3xl font-black uppercase tracking-tight text-white">
                How We Build
              </h2>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-3 gap-8">
              {/* Value 1 */}
              <div className="flex flex-col space-y-4 p-6 rounded-xl border border-white/5 bg-zinc-900/20">
                <div className="rounded-lg p-2.5 bg-zinc-800/80 text-[#8aff00] w-fit">
                  <Shield className="h-6 w-6" />
                </div>
                <h3 className="font-mono text-sm font-black text-white uppercase tracking-wider">
                  Heavyweight Fabrics
                </h3>
                <p className="text-xs text-zinc-400 leading-relaxed font-medium">
                  We use pre-shrunk, 240 GSM heavy combed cotton. This ensures structured drapes, durable graphic prints, and long-term wearability designed for local climates.
                </p>
              </div>

              {/* Value 2 */}
              <div className="flex flex-col space-y-4 p-6 rounded-xl border border-white/5 bg-zinc-900/20">
                <div className="rounded-lg p-2.5 bg-zinc-800/80 text-[#8aff00] w-fit">
                  <Earth className="h-6 w-6" />
                </div>
                <h3 className="font-mono text-sm font-black text-white uppercase tracking-wider">
                  Zero Waste Production
                </h3>
                <p className="text-xs text-zinc-400 leading-relaxed font-medium">
                  Our Preorder Drop model manufactures garments exactly in the quantities ordered during campaigns. This eliminates textile overproduction waste entirely.
                </p>
              </div>

              {/* Value 3 */}
              <div className="flex flex-col space-y-4 p-6 rounded-xl border border-white/5 bg-zinc-900/20">
                <div className="rounded-lg p-2.5 bg-zinc-800/80 text-[#8aff00] w-fit">
                  <Sparkles className="h-6 w-6" />
                </div>
                <h3 className="font-mono text-sm font-black text-white uppercase tracking-wider">
                  Authentic Graphics
                </h3>
                <p className="text-xs text-zinc-400 leading-relaxed font-medium">
                  Each graphic is custom-designed inside our Dhaka lab, drawing from cultural heritage like Bengali scripts and local hand-painted sign boards.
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
