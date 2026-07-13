"use client";

import React, { useState } from "react";
import Image from "next/image";
import { Plus, Minus, Truck, Layers, Banknote } from "lucide-react";

import { CartProvider } from "@/components/storefront/cart-context";
import Navbar from "@/components/storefront/navbar";
import Footer from "@/components/storefront/footer";
import CartDrawer from "@/components/storefront/cart-drawer";
import CountdownTimer from "@/components/storefront/countdown-timer";
import ProductCard from "@/components/storefront/product-card";
import { preorders } from "@/lib/mock-data";

const faqs = [
  {
    id: 1,
    question: "What is the preorder / drop model?",
    answer:
      "Our preorder drop model focuses on sustainable, small-batch streetwear runs. Instead of keeping excess inventory, we manufacture garments exactly in the quantities ordered during the campaign. This eliminates textile waste and ensures each drop remains highly exclusive.",
  },
  {
    id: 2,
    question: "When does production and shipping start?",
    answer:
      "Production starts immediately after the preorder window closes (typically 4–5 days from launch). Sourcing raw heavyweight cotton, custom dyeing, and screen-printing takes about 7–10 days, followed by quality inspection. Local Bangladesh courier dispatch begins within 12–14 days.",
  },
  {
    id: 3,
    question: "What are the fabric and fit specifications?",
    answer:
      "Our preorders feature premium 240 GSM heavy combed cotton. Preshrunk, double-needle stitched, and structured for a perfect oversized boxy drape. Fits wider at the chest and shoulders for a relaxed modern streetwear aesthetic.",
  },
  {
    id: 4,
    question: "How do I pay for my preorder?",
    answer:
      "Preorders require manual payment verification. During checkout, you can select bKash or Nagad payment. You will send the BDT amount and input your transaction details. Admin users verify the transaction on our dashboard within 12 hours, confirming your item for production.",
  },
];

function FAQItem({ question, answer }: { question: string; answer: string }) {
  const [isOpen, setIsOpen] = useState(false);

  return (
    <div className="border-b border-border last:border-b-0">
      <button
        onClick={() => setIsOpen(!isOpen)}
        className="w-full py-5 flex items-center justify-between text-left focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink focus-visible:ring-offset-2 focus-visible:ring-offset-background rounded group"
        aria-expanded={isOpen}
      >
        <span className="text-sm sm:text-base font-semibold text-foreground pr-4 text-balance">
          {question}
        </span>
        <span
          className={`flex-shrink-0 flex h-6 w-6 items-center justify-center rounded-full border border-border text-muted-foreground transition-all duration-300 ${
            isOpen ? "rotate-180 border-brand-accent-ink text-brand-accent-ink" : "group-hover:border-foreground/40 group-hover:text-foreground"
          }`}
          aria-hidden
        >
          {isOpen ? <Minus className="h-3.5 w-3.5" /> : <Plus className="h-3.5 w-3.5" />}
        </span>
      </button>
      <div
        className={`overflow-hidden transition-all duration-300 ease-out ${
          isOpen ? "max-h-64 pb-5" : "max-h-0"
        }`}
        style={isOpen ? { transitionTimingFunction: "cubic-bezier(0.16, 1, 0.3, 1)" } : undefined}
      >
        <p className="text-sm text-muted-foreground leading-relaxed max-w-2xl text-pretty">
          {answer}
        </p>
      </div>
    </div>
  );
}

const timeline = [
  {
    step: "1",
    title: "Preorder window open",
    detail: "Place your order and verify payment.",
    state: "active" as const,
  },
  {
    step: "2",
    title: "Production phase",
    detail: "7–10 days · sourcing, dyeing, screen-printing.",
    state: "pending" as const,
  },
  {
    step: "3",
    title: "Courier dispatch",
    detail: "Expected Jul 22–25 across Bangladesh.",
    state: "pending" as const,
  },
];

export default function Drop() {
  return (
    <CartProvider>
      <div className="min-h-screen flex flex-col font-sans antialiased bg-background text-foreground">
        {/* Navigation */}
        <Navbar />

        {/* Drop campaign hero */}
        <section className="relative border-b border-border overflow-hidden bg-background">
          <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
            <div className="grid grid-cols-1 lg:grid-cols-12 gap-10 lg:gap-12 items-center py-14 md:py-20">
              {/* Left — campaign details */}
              <div className="lg:col-span-7 flex flex-col space-y-5 sm:space-y-6">
                <span className="inline-flex items-center gap-1.5 self-start rounded-full border border-brand-accent-ink/25 bg-brand-accent-ink/5 px-3 py-1 text-[11px] font-semibold text-brand-accent-ink">
                  <span className="h-1.5 w-1.5 rounded-full bg-brand-accent" aria-hidden />
                  Preorder drop active
                </span>

                <h1 className="text-3xl sm:text-4xl lg:text-5xl font-bold tracking-[-0.025em] leading-[1.12] text-foreground text-balance">
                  Dhaka Cyberpunk — Drop 01
                </h1>

                <p className="text-sm sm:text-base max-w-xl leading-relaxed text-muted-foreground text-pretty">
                  Our inaugural collection draws on Dhaka&rsquo;s neon nights —
                  street-vendor bulbs, midnight rickshaw rides, and local tea
                  joints. Heavyweight cotton, screen-printed in limited runs.
                </p>

                {/* Countdown */}
                <div className="flex flex-col space-y-2.5 pt-1">
                  <span className="text-[11px] font-semibold uppercase tracking-[0.18em] text-muted-foreground">
                    Preorder closes in
                  </span>
                  <CountdownTimer />
                </div>

                {/* Fabric / fit spec rail */}
                <div className="flex flex-wrap items-center gap-x-6 sm:gap-x-8 gap-y-4 border-t border-border pt-6 max-w-xl">
                  <Spec label="Fabric weight" value="240 GSM" mono />
                  <Divider />
                  <Spec label="Fabric type" value="Combed cotton" />
                  <Divider />
                  <Spec label="Fit profile" value="Oversized boxy" />
                </div>
              </div>

              {/* Right — campaign image + schedule panel */}
              <div className="lg:col-span-5 flex flex-col gap-5">
                <div className="relative aspect-[4/5] w-full overflow-hidden rounded-2xl border border-border bg-card">
                  <Image
                    src="https://images.unsplash.com/photo-1576566588028-4147f3842f27?auto=format&fit=crop&w=1200&q=80"
                    alt="Heavyweight cotton T-shirts from the Dhaka Cyberpunk drop campaign"
                    fill
                    priority
                    sizes="(min-width: 1024px) 42vw, (min-width: 640px) 70vw, 90vw"
                    className="object-cover"
                  />
                </div>

                {/* Schedule panel */}
                <div className="rounded-2xl border border-border bg-card p-6">
                  <span className="block text-[11px] font-semibold uppercase tracking-[0.18em] text-muted-foreground">
                    Drop schedule
                  </span>
                  <h2 className="mt-2 text-lg font-semibold tracking-tight text-foreground">
                    How this drop ships
                  </h2>

                  <ol className="mt-5 space-y-5">
                    {timeline.map((item) => {
                      const isActive = item.state === "active";
                      return (
                        <li key={item.step} className="flex items-start gap-3.5">
                          <span
                            className={`flex h-6 w-6 flex-shrink-0 items-center justify-center rounded-full font-mono text-[11px] font-bold ${
                              isActive
                                ? "border border-brand-accent-ink bg-brand-accent-ink/10 text-brand-accent-ink"
                                : "border border-border bg-muted text-muted-foreground"
                            }`}
                            aria-hidden
                          >
                            {item.step}
                          </span>
                          <div className="min-w-0">
                            <span
                              className={`block text-sm font-semibold ${
                                isActive ? "text-foreground" : "text-muted-foreground"
                              }`}
                            >
                              {item.title}
                            </span>
                            <span className="text-xs text-muted-foreground block mt-0.5">
                              {item.detail}
                            </span>
                          </div>
                        </li>
                      );
                    })}
                  </ol>

                  {/* Payment verification note — quiet trust surface, not a footnote */}
                  <div className="mt-6 rounded-lg border border-border bg-muted/40 p-3.5">
                    <p className="text-xs text-muted-foreground leading-relaxed">
                      Preorders require manual payment verification (bKash or
                      Nagad). COD is not available for custom production drops.
                    </p>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </section>

        {/* Drop products */}
        <section id="campaign-products" className="py-14 md:py-20">
          <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
            <div className="mb-10 sm:mb-12">
              <h2 className="text-xl sm:text-2xl font-bold tracking-[-0.02em] text-foreground text-balance">
                Available products
              </h2>
              <p className="mt-2 text-sm text-muted-foreground max-w-lg text-pretty">
                Limited preorder collection. Each piece is produced only in the
                quantity ordered during this window.
              </p>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-6 md:gap-8 max-w-4xl mx-auto">
              {preorders.map((product) => (
                <ProductCard key={product.id} {...product} />
              ))}
            </div>
          </div>
        </section>

        {/* Fulfilment transparency strip */}
        <section className="border-t border-border bg-muted/10">
          <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8 py-12 md:py-16">
            <div className="grid grid-cols-1 sm:grid-cols-3 gap-6 sm:gap-8">
              <FulfilmentPoint
                icon={<Banknote className="h-4 w-4" aria-hidden />}
                title="Manual payment verification"
                body="Pay via bKash or Nagad and submit your transaction ID. Verified within 12 hours."
              />
              <FulfilmentPoint
                icon={<Layers className="h-4 w-4" aria-hidden />}
                title="Made to order in 7–10 days"
                body="Heavy combed cotton is sourced, dyed, and screen-printed only after the preorder closes."
              />
              <FulfilmentPoint
                icon={<Truck className="h-4 w-4" aria-hidden />}
                title="Courier dispatch in 12–14 days"
                body="Local Bangladesh courier delivery once production and quality inspection finish."
              />
            </div>
          </div>
        </section>

        {/* FAQ */}
        <section className="py-14 md:py-20 border-t border-border">
          <div className="mx-auto max-w-3xl px-4 sm:px-6">
            <div className="mb-8 sm:mb-10">
              <h2 className="text-xl sm:text-2xl font-bold tracking-[-0.02em] text-foreground text-balance">
                Preorder campaign FAQ
              </h2>
              <p className="mt-2 text-sm text-muted-foreground text-pretty">
                Common questions about how drops, production, and payment work.
              </p>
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

function Spec({
  label,
  value,
  mono = false,
}: {
  label: string;
  value: string;
  mono?: boolean;
}) {
  return (
    <div>
      <span className="block text-[10px] font-semibold uppercase tracking-[0.14em] text-muted-foreground">
        {label}
      </span>
      <span
        className={`mt-1 block text-sm font-semibold text-foreground ${
          mono ? "font-mono tabular-nums" : ""
        }`}
      >
        {value}
      </span>
    </div>
  );
}

function Divider() {
  return <span className="hidden sm:block h-8 w-px bg-border" aria-hidden />;
}

function FulfilmentPoint({
  icon,
  title,
  body,
}: {
  icon: React.ReactNode;
  title: string;
  body: string;
}) {
  return (
    <div className="flex flex-col gap-2">
      <span className="inline-flex items-center gap-2 text-sm font-semibold text-foreground">
        <span className="flex h-7 w-7 items-center justify-center rounded-full border border-border text-brand-accent-ink">
          {icon}
        </span>
        {title}
      </span>
      <p className="text-xs sm:text-sm text-muted-foreground leading-relaxed max-w-sm text-pretty">
        {body}
      </p>
    </div>
  );
}