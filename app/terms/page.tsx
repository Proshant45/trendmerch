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
        className={`${spaceGrotesk.variable} bg-background text-foreground min-h-screen flex flex-col font-sans antialiased`}
      >
        {/* Navigation */}
        <Navbar />

        {/* Terms Hero Section */}
        <section className="relative overflow-hidden border-b border-border bg-muted/20 py-12 md:py-16">
          <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
            <span className="text-[10px] font-black uppercase tracking-widest text-muted-foreground block mb-2">
              ● Storefront Agreement & Policies
            </span>
            <h1 className="font-[family-name:var(--font-space-grotesk)] text-3xl sm:text-4xl md:text-5xl font-black uppercase tracking-tight text-foreground">
              Terms of Service
            </h1>
            <p className="mt-2 text-muted-foreground text-xs sm:text-sm max-w-xl font-medium leading-relaxed">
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
                <div className="rounded-lg p-2.5 bg-muted border border-border text-brand-accent-ink flex-shrink-0 mt-1">
                  <Info className="h-5 w-5" />
                </div>
                <div className="space-y-3">
                  <h3 className="font-mono text-sm font-black text-foreground uppercase tracking-wider">
                    1. Preorder Campaigns & Sustainable Sourcing
                  </h3>
                  <div className="text-xs sm:text-sm text-muted-foreground font-medium leading-relaxed space-y-2">
                    <p>
                      TrendMerch operates dynamic preorder drops. By purchasing a preorder variant, you agree that your merchandise is produced as part of a batch after the drop close date.
                    </p>
                    <p>
                      Materials, decoration methods, and production time vary by merchandise type and are shown on the relevant product or drop page. The stated delivery window governs that run. Preorder sales cannot be modified after the drop close date.
                    </p>
                  </div>
                </div>
              </div>

              {/* Section 2: Manual Payment Verification */}
              <div className="flex gap-4 md:gap-6 items-start">
                <div className="rounded-lg p-2.5 bg-muted border border-border text-brand-accent-ink flex-shrink-0 mt-1">
                  <Landmark className="h-5 w-5" />
                </div>
                <div className="space-y-3">
                  <h3 className="font-mono text-sm font-black text-foreground uppercase tracking-wider">
                    2. Manual Payment Verification Policy
                  </h3>
                  <div className="text-xs sm:text-sm text-muted-foreground font-medium leading-relaxed space-y-2">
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
                <div className="rounded-lg p-2.5 bg-muted border border-border text-brand-accent-ink flex-shrink-0 mt-1">
                  <Truck className="h-5 w-5" />
                </div>
                <div className="space-y-3">
                  <h3 className="font-mono text-sm font-black text-foreground uppercase tracking-wider">
                    3. Shipping Rates & Delivery Zones
                  </h3>
                  <div className="text-xs sm:text-sm text-muted-foreground font-medium leading-relaxed space-y-2">
                    <p>
                      Delivery zones are divided into:
                    </p>
                    <ul className="list-disc list-inside space-y-1 font-mono text-xs text-foreground">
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
                <div className="rounded-lg p-2.5 bg-muted border border-border text-brand-accent-ink flex-shrink-0 mt-1">
                  <Scale className="h-5 w-5" />
                </div>
                <div className="space-y-3">
                  <h3 className="font-mono text-sm font-black text-foreground uppercase tracking-wider">
                    4. Returns, Exchanges, & Defect Policies
                  </h3>
                  <div className="text-xs sm:text-sm text-muted-foreground font-medium leading-relaxed space-y-2">
                    <p>
                      We offer free returns or exchanges when merchandise has a manufacturing defect, damaged materials or decoration, or an incorrect variant dispatch. You must report issues to our support channels within 48 hours of delivery.
                    </p>
                    <p>
                      For option-selection exchanges, the product must be unused, unworn where applicable, with original tags and packaging, and reported within 3 days. Return shipping courier fees inside or outside Dhaka must be paid by the customer.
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
