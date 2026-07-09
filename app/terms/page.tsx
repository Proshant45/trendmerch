"use client";

import React from "react";
import { Space_Grotesk } from "next/font/google";
import { Scale, Info, Truck, Landmark } from "lucide-react";

import { CartProvider } from "@/components/storefront/cart-context";
import Navbar from "@/components/storefront/navbar";
import Footer from "@/components/storefront/footer";
import CartDrawer from "@/components/storefront/cart-drawer";

const spaceGrotesk = Space_Grotesk({
  subsets: ["latin"],
  variable: "--font-space-grotesk",
});

export default function Terms() {
  return (
    <CartProvider>
      <div
        className={`${spaceGrotesk.variable} dark bg-[#09090b] text-white min-h-screen flex flex-col font-sans antialiased`}
      >
        {/* Navigation */}
        <Navbar />

        {/* Terms Hero Section */}
        <section className="relative overflow-hidden border-b border-white/5 py-12 md:py-16">
          {/* Cyberpunk Grid Background */}
          <div className="absolute inset-0 -z-20 cyber-grid opacity-50 [mask-image:radial-gradient(ellipse_at_center,transparent_20%,black_80%)] pointer-events-none" />
          <div className="absolute inset-0 -z-10 bg-gradient-to-b from-transparent via-[#09090b]/40 to-[#09090b] pointer-events-none" />

          {/* Ambient Glows */}
          <div className="absolute right-[-10%] top-[10%] -z-10 h-[300px] w-[300px] rounded-full bg-[#8aff00]/5 blur-[100px] pointer-events-none" />
          <div className="absolute left-[-10%] bottom-[10%] -z-10 h-[250px] w-[250px] rounded-full bg-purple-500/5 blur-[80px] pointer-events-none" />

          <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
            <span className="text-[10px] font-black uppercase tracking-widest text-zinc-500 block mb-2">
              ● Storefront Agreement & Policies
            </span>
            <h1 className="font-[family-name:var(--font-space-grotesk)] text-3xl sm:text-4xl md:text-5xl font-black uppercase tracking-tight text-white">
              Terms of Service
            </h1>
            <p className="mt-2 text-zinc-400 text-xs sm:text-sm max-w-xl font-medium leading-relaxed">
              Last Updated: July 2026. Please review our operational guidelines governing preorder drop campaigns, bKash payments, and deliveries across Bangladesh.
            </p>
          </div>
        </section>

        {/* Policies Content Section */}
        <section className="py-12 md:py-16 flex-1">
          <div className="mx-auto max-w-4xl px-4 sm:px-6 lg:px-8">
            <div className="space-y-12">
              {/* Section 1: Preorder Drop Policy */}
              <div className="flex gap-4 md:gap-6 items-start">
                <div className="rounded-lg p-2.5 bg-zinc-900 border border-white/15 text-[#8aff00] flex-shrink-0 mt-1">
                  <Info className="h-5 w-5" />
                </div>
                <div className="space-y-3">
                  <h3 className="font-mono text-sm font-black text-white uppercase tracking-wider">
                    1. Preorder Campaigns & Sustainable Sourcing
                  </h3>
                  <div className="text-xs sm:text-sm text-zinc-400 font-medium leading-relaxed space-y-2">
                    <p>
                      TrendMerch operates dynamic preorder drop campaigns. By purchasing a preorder variant, you agree that your garment is custom-manufactured inside our local lab after the drop close date.
                    </p>
                    <p>
                      Sourcing premium heavyweight cotton (240 GSM) and completing silk-screen prints takes approximately 7-10 days, with deliveries completing inside 12-14 days. Preorder sales are final and cannot be modified after the drop close date.
                    </p>
                  </div>
                </div>
              </div>

              {/* Section 2: Manual Payment Verification */}
              <div className="flex gap-4 md:gap-6 items-start">
                <div className="rounded-lg p-2.5 bg-zinc-900 border border-white/15 text-[#8aff00] flex-shrink-0 mt-1">
                  <Landmark className="h-5 w-5" />
                </div>
                <div className="space-y-3">
                  <h3 className="font-mono text-sm font-black text-white uppercase tracking-wider">
                    2. Manual Payment Verification Policy
                  </h3>
                  <div className="text-xs sm:text-sm text-zinc-400 font-medium leading-relaxed space-y-2">
                    <p>
                      We accept manual mobile banking payments via bKash and Nagad. When checking out a preorder product, you are required to submit the transaction ID (txID) and sender mobile number.
                    </p>
                    <p>
                      Our operators verify submissions on the operations dashboard within 12-24 hours. Unverified transaction records or non-payments will result in automatic order cancellation. COD (Cash on Delivery) is strictly reserved for Ready Stock products.
                    </p>
                  </div>
                </div>
              </div>

              {/* Section 3: Shipping Rates and Zones */}
              <div className="flex gap-4 md:gap-6 items-start">
                <div className="rounded-lg p-2.5 bg-zinc-900 border border-white/15 text-[#8aff00] flex-shrink-0 mt-1">
                  <Truck className="h-5 w-5" />
                </div>
                <div className="space-y-3">
                  <h3 className="font-mono text-sm font-black text-white uppercase tracking-wider">
                    3. Shipping Rates & Delivery Zones
                  </h3>
                  <div className="text-xs sm:text-sm text-zinc-400 font-medium leading-relaxed space-y-2">
                    <p>
                      Delivery zones are divided into:
                    </p>
                    <ul className="list-disc list-inside space-y-1 font-mono text-xs text-zinc-300">
                      <li>Inside Dhaka City: 80 BDT flat rate (24-48 hrs delivery for Ready Stock)</li>
                      <li>Outside Dhaka: 150 BDT flat rate (3-5 days delivery for Ready Stock)</li>
                    </ul>
                    <p>
                      All ready stock orders are booked and shipped within 24 hours of admin confirmation. Preorders ship in batches immediately when custom manufacturing finishes.
                    </p>
                  </div>
                </div>
              </div>

              {/* Section 4: Returns & Exchanges */}
              <div className="flex gap-4 md:gap-6 items-start">
                <div className="rounded-lg p-2.5 bg-zinc-900 border border-white/15 text-[#8aff00] flex-shrink-0 mt-1">
                  <Scale className="h-5 w-5" />
                </div>
                <div className="space-y-3">
                  <h3 className="font-mono text-sm font-black text-white uppercase tracking-wider">
                    4. Returns, Exchanges, & Defect Policies
                  </h3>
                  <div className="text-xs sm:text-sm text-zinc-400 font-medium leading-relaxed space-y-2">
                    <p>
                      We offer free returns/exchanges if your garment suffers from manufacturing print defects, fabric tearing, or incorrect variant dispatch. You must report issues to our support channels within 48 hours of delivery.
                    </p>
                    <p>
                      For sizing exchanges due to incorrect client selection, the product must be unworn, tags attached, and reported within 3 days. Return shipping courier fees inside/outside Dhaka must be paid by the customer.
                    </p>
                  </div>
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
