"use client";

import React, { useState } from "react";
import { Space_Grotesk } from "next/font/google";
import { Plus, Minus } from "lucide-react";

import { CartProvider } from "@/components/storefront/cart-context";
import Navbar from "@/components/storefront/navbar";
import Footer from "@/components/storefront/footer";
import CartDrawer from "@/components/storefront/cart-drawer";
import CountdownTimer from "@/components/storefront/countdown-timer";
import ProductCard from "@/components/storefront/product-card";
import { preorders } from "@/lib/mock-data";

const spaceGrotesk = Space_Grotesk({
  subsets: ["latin"],
  variable: "--font-space-grotesk",
});

const faqs = [
  {
    id: 1,
    question: "WHAT IS THE PREORDER / DROP MODEL?",
    answer: "Our preorder drop model focuses on sustainable, small-batch streetwear runs. Instead of keeping excess inventory, we manufacture garments exactly in the quantities ordered during the campaign. This eliminates textile waste and ensures each drop remains highly exclusive.",
  },
  {
    id: 2,
    question: "WHEN DOES PRODUCTION AND SHIPPING START?",
    answer: "Production starts immediately after the preorder window closes (typically 4-5 days from launch). Sourcing raw heavyweight cotton, custom dyeing, and screen-printing takes about 7-10 days, followed by quality inspection. Local Bangladesh courier dispatch begins within 12-14 days.",
  },
  {
    id: 3,
    question: "WHAT ARE THE FABRIC & FIT SPECIFICATIONS?",
    answer: "Our preorders feature premium 240 GSM heavy combed cotton. Preshrunk, double-needle stitched, and structured for a perfect oversized boxy drape. Fits wider at the chest and shoulders for a relaxed modern streetwear aesthetic.",
  },
  {
    id: 4,
    question: "HOW DO I PAY FOR MY PREORDER?",
    answer: "Preorders require manual payment verification. During checkout, you can select bKash or Nagad payment. You will send the BDT amount and input your transaction details. Admin users verify the transaction on our dashboard within 12 hours, confirming your item for production.",
  },
];

function FAQItem({ question, answer }: { question: string; answer: string }) {
  const [isOpen, setIsOpen] = useState(false);

  return (
    <div className="border-b border-border last:border-b-0">
      <button
        onClick={() => setIsOpen(!isOpen)}
        className="w-full py-5 flex items-center justify-between text-left focus:outline-none group"
      >
        <span className="font-mono text-xs sm:text-sm font-black tracking-wider text-foreground group-hover:text-brand-accent-ink transition-colors uppercase">
          {question}
        </span>
        {isOpen ? (
          <Minus className="h-4 w-4 text-muted-foreground group-hover:text-brand-accent-ink transition-colors" />
        ) : (
          <Plus className="h-4 w-4 text-muted-foreground group-hover:text-brand-accent-ink transition-colors" />
        )}
      </button>
      <div
        className={`overflow-hidden transition-all duration-300 ease-in-out ${
          isOpen ? "max-h-48 pb-5" : "max-h-0"
        }`}
      >
        <p className="text-xs sm:text-sm text-muted-foreground font-medium leading-relaxed">
          {answer}
        </p>
      </div>
    </div>
  );
}

export default function Drop() {
  return (
    <CartProvider>
      <div
        className={`${spaceGrotesk.variable} bg-background text-foreground min-h-screen flex flex-col font-sans antialiased`}
      >
        {/* Navigation */}
        <Navbar />

        {/* Drop Campaign Hero */}
        <section className="relative overflow-hidden border-b border-border bg-muted/20 py-12 md:py-20">
          <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
            <div className="grid grid-cols-1 lg:grid-cols-12 gap-12 items-center">
              {/* Left Details Column */}
              <div className="lg:col-span-7 flex flex-col space-y-6 md:space-y-8">
                <div className="inline-flex">
                  <span className="inline-flex items-center rounded-full border border-brand-accent-ink/30 bg-brand-accent-ink/10 px-3 py-1 text-xs font-black uppercase tracking-widest text-brand-accent-ink">
                    ● Preorder Drop Active
                  </span>
                </div>

                <h1 className="font-[family-name:var(--font-space-grotesk)] text-4xl sm:text-5xl md:text-6xl font-black uppercase tracking-tight leading-none text-foreground">
                  DHAKA CYBERPUNK <br />
                  <span className="text-brand-accent-ink">{"// DROP 01"}</span>
                </h1>

                <p className="text-muted-foreground text-sm sm:text-base max-w-xl font-medium leading-relaxed">
                  Our inaugural collection is inspired by Dhaka&apos;s neon nights—street vendor bulbs, midnight rickshaw rides, and local tea joints. Heavy cotton structures paired with cultural graphics.
                </p>

                {/* Countdown timer wrapper */}
                <div className="flex flex-col space-y-3">
                  <span className="text-[10px] font-black uppercase tracking-widest text-muted-foreground">
                    Preorder closes in:
                  </span>
                  <CountdownTimer />
                </div>

                {/* Technical specifications */}
                <div className="grid grid-cols-3 gap-6 border-t border-border pt-6 max-w-xl">
                  <div>
                    <span className="block text-[9px] font-bold text-muted-foreground uppercase tracking-widest">
                      FABRIC WEIGHT
                    </span>
                    <span className="text-xs sm:text-sm font-black text-foreground font-mono">
                      240 GSM
                    </span>
                  </div>
                  <div>
                    <span className="block text-[9px] font-bold text-muted-foreground uppercase tracking-widest">
                      FABRIC TYPE
                    </span>
                    <span className="text-xs sm:text-sm font-black text-foreground uppercase">
                      Combed Cotton
                    </span>
                  </div>
                  <div>
                    <span className="block text-[9px] font-bold text-muted-foreground uppercase tracking-widest">
                      FIT PROFILE
                    </span>
                    <span className="text-xs sm:text-sm font-black text-foreground uppercase">
                      Oversized Boxy
                    </span>
                  </div>
                </div>
              </div>

              {/* Right Drop Banner Card */}
              <div className="lg:col-span-5 flex justify-center">
                <div className="w-full max-w-[380px] p-6 sm:p-8 rounded-2xl border border-border bg-card shadow-md relative">
                  <span className="text-[9px] font-mono font-black text-brand-accent-ink tracking-widest block mb-2 uppercase">
                    Drop Schedule
                  </span>
                  <h3 className="font-[family-name:var(--font-space-grotesk)] text-lg font-black uppercase tracking-tight text-foreground mb-4">
                    Dhaka Cyberpunk Series
                  </h3>

                  {/* Timeline steps */}
                  <div className="space-y-4">
                    <div className="flex items-start space-x-3.5">
                      <div className="h-5 w-5 rounded-full border border-brand-accent-ink bg-brand-accent-ink/10 flex items-center justify-center font-mono text-[10px] font-black text-brand-accent-ink flex-shrink-0">
                        1
                      </div>
                      <div>
                        <span className="block text-xs font-black uppercase text-foreground">Preorder Window Open</span>
                        <span className="text-[10px] text-muted-foreground font-bold block">Closing soon</span>
                      </div>
                    </div>

                    <div className="flex items-start space-x-3.5">
                      <div className="h-5 w-5 rounded-full border border-border bg-muted flex items-center justify-center font-mono text-[10px] font-black text-muted-foreground flex-shrink-0">
                        2
                      </div>
                      <div>
                        <span className="block text-xs font-black uppercase text-muted-foreground">Production Phase</span>
                        <span className="text-[10px] text-muted-foreground font-bold block">Duration: 7-10 days</span>
                      </div>
                    </div>

                    <div className="flex items-start space-x-3.5">
                      <div className="h-5 w-5 rounded-full border border-border bg-muted flex items-center justify-center font-mono text-[10px] font-black text-muted-foreground flex-shrink-0">
                        3
                      </div>
                      <div>
                        <span className="block text-xs font-black uppercase text-muted-foreground">Courier Dispatch</span>
                        <span className="text-[10px] text-muted-foreground font-bold block">Expected: July 22-25</span>
                      </div>
                    </div>
                  </div>

                  {/* Preorder Policy Warning banner */}
                  <div className="mt-6 p-4 rounded-lg bg-muted border border-border">
                    <p className="text-[9px] text-muted-foreground font-medium leading-relaxed">
                      * Preorder items require manual payment verification. COD is not available for custom production drops.
                    </p>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </section>

        {/* Drop Products Grid Section */}
        <section id="campaign-products" className="py-16">
          <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
            <div className="text-center mb-12">
              <span className="text-[10px] font-black uppercase tracking-widest text-brand-accent-ink block mb-2">
                {"// Limited Preorder Collection"}
              </span>
              <h2 className="font-[family-name:var(--font-space-grotesk)] text-2xl sm:text-3xl font-black uppercase tracking-tight text-foreground">
                Available Products
              </h2>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-6 md:gap-8 max-w-4xl mx-auto">
              {preorders.map((product) => (
                <ProductCard key={product.id} {...product} />
              ))}
            </div>
          </div>
        </section>

        {/* FAQs & Preorder Details */}
        <section className="py-16 border-t border-border bg-muted/10">
          <div className="mx-auto max-w-3xl px-4 sm:px-6">
            <div className="text-center mb-10">
              <span className="text-[10px] font-black uppercase tracking-widest text-muted-foreground block mb-2">
                {"// Need Help?"}
              </span>
              <h2 className="font-[family-name:var(--font-space-grotesk)] text-xl sm:text-2xl font-black uppercase tracking-tight text-foreground">
                Preorder Campaign FAQ
              </h2>
            </div>

            <div className="border-t border-border">
              {faqs.map((faq) => (
                <FAQItem key={faq.id} question={faq.question} answer={faq.answer} />
              ))}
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
