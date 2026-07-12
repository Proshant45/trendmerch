"use client";

import React from "react";
import {
  ShieldCheck,
  Truck,
  Clock,
  CreditCard,
  Banknote,
  PackageCheck,
  Ruler,
  Layers,
  Ship,
} from "lucide-react";

import { CartProvider } from "@/components/storefront/cart-context";
import Navbar from "@/components/storefront/navbar";
import Footer from "@/components/storefront/footer";
import CartDrawer from "@/components/storefront/cart-drawer";
import ProductCard from "@/components/storefront/product-card";
import HeroCarousel from "@/components/storefront/hero-carousel";
import CustomerReviews from "@/components/storefront/customer-reviews";

import { preorders, readyStock } from "@/lib/mock-data";

export default function Home() {
  return (
    <CartProvider>
      <div className="bg-background text-foreground min-h-screen flex flex-col font-sans antialiased">
        <Navbar />

        <main>
          {/* 1. Hero — admin-managed carousel (campaign / promotion / drop announcement) */}
          <HeroCarousel />

          {/* 2. Active drops — preorder grid */}
          <section
            id="drop"
            className="py-16 md:py-24 border-b border-border scroll-mt-16"
          >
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
                  <span>Production starts: Jul 15</span>
                </div>
              </div>

              <div className="grid grid-cols-1 sm:grid-cols-2 gap-6 md:gap-8 max-w-4xl mx-auto">
                {preorders.map((product) => (
                  <ProductCard key={product.id} {...product} />
                ))}
              </div>
            </div>
          </section>

          {/* 3. How drops work — flat 3-step strip */}
          <HowDropsWork />

          {/* 4. Ready stock grid */}
          <section
            id="shop"
            className="py-16 md:py-24 border-b border-border bg-muted/10 scroll-mt-16"
          >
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
                {readyStock.slice(0, 4).map((product) => (
                  <ProductCard key={product.id} {...product} />
                ))}
              </div>
            </div>
          </section>

          {/* 5. Payment & fulfilment transparency + fit & fabric mini-strip */}
          <PaymentAndFulfilment />

          {/* 6. Cultural social proof (existing reviews, header tightened) */}
          <CustomerReviews />
        </main>

        <Footer />

        <CartDrawer />
      </div>
    </CartProvider>
  );
}

/** Section 3: "How drops work" — flat rule-separated 3-step strip. The numbers
 * earn their place because a drop IS an ordered sequence with information
 * carried by the order. */
function HowDropsWork() {
  const steps = [
    {
      step: "1",
      title: "Preorder opens",
      body: "Browse the drop, pick your size, and place a preorder at the listed price. No charge until payment is verified.",
    },
    {
      step: "2",
      title: "Drop closes — production begins",
      body: "Once the preorder window closes, we cut, print, and finish exactly the garments that were ordered. No overproduction.",
    },
    {
      step: "3",
      title: "Made and shipped",
      body: "Your tee is packed and handed to a courier with a tracking ID. Delivery across Bangladesh in 10–14 days after production starts.",
    },
  ];

  return (
    <section className="py-16 md:py-24 border-b border-border bg-muted/20">
      <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
        <div className="mb-12 max-w-2xl">
          <h2 className="text-2xl sm:text-3xl font-bold tracking-tight text-foreground text-balance">
            How drops work
          </h2>
          <p className="mt-2 text-muted-foreground text-xs sm:text-sm max-w-lg text-pretty">
            A preorder drop is made-to-order — you reserve your size, we produce exactly what was ordered, and the run stays exclusive to the people who joined it.
          </p>
        </div>

        <ol className="grid grid-cols-1 md:grid-cols-3 divide-y md:divide-y-0 md:divide-x divide-border">
          {steps.map((s) => (
            <li
              key={s.step}
              className="flex flex-col gap-3 md:px-8 md:first:pl-0 md:last:pr-0 py-8 md:py-0"
            >
              <span
                aria-hidden
                className="font-mono text-sm font-bold tabular-nums text-brand-accent-ink"
              >
                {s.step}
              </span>
              <h3 className="text-base font-semibold text-foreground text-balance">
                {s.title}
              </h3>
              <p className="text-xs sm:text-sm text-muted-foreground leading-relaxed text-pretty">
                {s.body}
              </p>
            </li>
          ))}
        </ol>
      </div>
    </section>
  );
}

/** Section 5: Payment & fulfilment transparency. Two adjacent panels side by
 * side, then a flat fit & fabric mini-strip below. No card chrome — borders
 * and tonal layers do the grouping. */
function PaymentAndFulfilment() {
  const fabricSpecs = [
    {
      icon: Layers,
      label: "Fabric",
      value: "240 GSM combed cotton",
      detail: "Heavyweight and structured, preshrunk for a clean drape after every wash.",
    },
    {
      icon: Ruler,
      label: "Fit",
      value: "Regular and streetwear oversized",
      detail: "Two silhouettes across the catalogue. Each product page lists its exact fit profile and size chart.",
    },
    {
      icon: PackageCheck,
      label: "Quality",
      value: "Preshrunk, ribbed collar",
      detail: "Tight neck ribbing that won't stretch out, and prints that hold up under regular washing.",
    },
  ];

  return (
    <section
      id="payment"
      className="py-16 md:py-24 border-b border-border scroll-mt-16"
    >
      <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
        <div className="mb-12 max-w-2xl">
          <h2 className="text-2xl sm:text-3xl font-bold tracking-tight text-foreground text-balance">
            Payment and delivery, before you commit
          </h2>
          <p className="mt-2 text-muted-foreground text-xs sm:text-sm max-w-lg text-pretty">
            Your order should never feel risky. Here is how payment, verification, and delivery work — visible on the homepage, not buried at checkout.
          </p>
        </div>

        {/* Two-panel grid */}
        <div className="grid grid-cols-1 lg:grid-cols-2 gap-px bg-border rounded-xl overflow-hidden border border-border">
          {/* Payment panel */}
          <div className="bg-card p-6 sm:p-8 lg:p-10">
            <div className="flex items-center gap-2.5 text-brand-accent-ink">
              <CreditCard className="h-5 w-5" aria-hidden />
              <span className="text-[10px] font-semibold uppercase tracking-[0.16em] text-muted-foreground">
                Payment
              </span>
            </div>
            <h3 className="mt-4 text-base font-semibold text-foreground">
              bKash, Nagad, and cash on delivery
            </h3>
            <p className="mt-3 text-xs sm:text-sm text-muted-foreground leading-relaxed text-pretty">
              Pay the way that works for you. Mobile payments and COD are both first-class — neither is treated as a workaround.
            </p>

            <ul className="mt-6 space-y-4">
              <li className="flex gap-3">
                <Banknote className="mt-0.5 h-4 w-4 shrink-0 text-foreground" aria-hidden />
                <div>
                  <p className="text-xs font-semibold text-foreground">Cash on delivery</p>
                  <p className="text-xs text-muted-foreground mt-0.5 leading-relaxed text-pretty">
                    Available nationwide. Inspect and pay the courier on arrival.
                  </p>
                </div>
              </li>
              <li className="flex gap-3">
                <CreditCard className="mt-0.5 h-4 w-4 shrink-0 text-foreground" aria-hidden />
                <div>
                  <p className="text-xs font-semibold text-foreground">bKash and Nagad</p>
                  <p className="text-xs text-muted-foreground mt-0.5 leading-relaxed text-pretty">
                    Send your payment to the listed merchant number, then upload or paste the transaction ID at checkout.
                  </p>
                </div>
              </li>
              <li className="flex gap-3">
                <Clock className="mt-0.5 h-4 w-4 shrink-0 text-foreground" aria-hidden />
                <div>
                  <p className="text-xs font-semibold text-foreground">Manual verification</p>
                  <p className="text-xs text-muted-foreground mt-0.5 leading-relaxed text-pretty">
                    We verify every mobile payment during business hours, typically within a few hours. You get a confirmation email the moment your payment clears.
                  </p>
                </div>
              </li>
            </ul>
          </div>

          {/* Delivery panel */}
          <div className="bg-card p-6 sm:p-8 lg:p-10">
            <div className="flex items-center gap-2.5 text-brand-accent-ink">
              <Truck className="h-5 w-5" aria-hidden />
              <span className="text-[10px] font-semibold uppercase tracking-[0.16em] text-muted-foreground">
                Delivery
              </span>
            </div>
            <h3 className="mt-4 text-base font-semibold text-foreground">
              Bangladesh-wide courier with tracking IDs
            </h3>
            <p className="mt-3 text-xs sm:text-sm text-muted-foreground leading-relaxed text-pretty">
              Every order ships with a courier tracking number — sent to you by email the moment your parcel leaves our counter.
            </p>

            <ul className="mt-6 space-y-4">
              <li className="flex gap-3">
                <Ship className="mt-0.5 h-4 w-4 shrink-0 text-foreground" aria-hidden />
                <div>
                  <p className="text-xs font-semibold text-foreground">Ready stock — 24 hour dispatch</p>
                  <p className="text-xs text-muted-foreground mt-0.5 leading-relaxed text-pretty">
                    In-stock orders are handed to the courier within one business day. Most customers receive their tee in 2–4 days depending on district.
                  </p>
                </div>
              </li>
              <li className="flex gap-3">
                <ShieldCheck className="mt-0.5 h-4 w-4 shrink-0 text-foreground" aria-hidden />
                <div>
                  <p className="text-xs font-semibold text-foreground">Preorder drops — 10 to 14 days</p>
                  <p className="text-xs text-muted-foreground mt-0.5 leading-relaxed text-pretty">
                    Production starts when the drop closes. From there: print, pack, courier, and your tracking ID — within 14 days for most districts.
                  </p>
                </div>
              </li>
              <li className="flex gap-3">
                <PackageCheck className="mt-0.5 h-4 w-4 shrink-0 text-foreground" aria-hidden />
                <div>
                  <p className="text-xs font-semibold text-foreground">Regional reach</p>
                  <p className="text-xs text-muted-foreground mt-0.5 leading-relaxed text-pretty">
                    Dhaka, Chattogram, Sylhet, Rajshahi, Khulna, Barishal, Rangpur and Mymensingh divisions are all serviced. Remote unions may take an extra day.
                  </p>
                </div>
              </li>
            </ul>
          </div>
        </div>

        {/* Fit & fabric mini-strip */}
        <div className="mt-10">
          <div className="grid grid-cols-1 md:grid-cols-3 divide-y md:divide-y-0 md:divide-x divide-border">
            {fabricSpecs.map((spec) => (
              <div
                key={spec.label}
                className="flex flex-col gap-2 md:px-8 md:first:pl-0 md:last:pr-0 py-6 md:py-0"
              >
                <div className="flex items-center gap-2.5 text-brand-accent-ink">
                  <spec.icon className="h-5 w-5" aria-hidden />
                  <span className="text-[10px] font-semibold uppercase tracking-[0.16em] text-muted-foreground">
                    {spec.label}
                  </span>
                </div>
                <h3 className="text-sm font-semibold text-foreground text-balance">
                  {spec.value}
                </h3>
                <p className="text-xs text-muted-foreground leading-relaxed text-pretty">
                  {spec.detail}
                </p>
              </div>
            ))}
          </div>
        </div>
      </div>
    </section>
  );
}