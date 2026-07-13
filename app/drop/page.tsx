"use client";

import { useState } from "react";
import Image from "next/image";
import Link from "next/link";
import { ArrowRight, Banknote, ChevronDown, Layers, PackageCheck, Truck } from "lucide-react";

import { CartProvider } from "@/components/storefront/cart-context";
import CartDrawer from "@/components/storefront/cart-drawer";
import CountdownTimer from "@/components/storefront/countdown-timer";
import Footer from "@/components/storefront/footer";
import Navbar from "@/components/storefront/navbar";
import ProductCard from "@/components/storefront/product-card";
import { preorders } from "@/lib/mock-data";

const faqs = [
  ["What makes this a preorder?", "We produce the exact quantities ordered during the open window. Your size is reserved after payment is verified, then the complete run moves into production together."],
  ["When will my order arrive?", "Production begins when the window closes and usually takes 7–10 days. After quality inspection, delivery across Bangladesh generally takes another 2–4 days."],
  ["How does the oversized fit run?", "Drop 01 uses 240 GSM preshrunk combed cotton with a wider chest and shoulder. Check the size guide on each product page before choosing."],
  ["How do I pay?", "Choose bKash or Nagad at checkout and submit the transaction ID. We verify payment during business hours and confirm your place in the production run."],
];

export default function DropPage() {
  const [dropOpen, setDropOpen] = useState(false);
  return (
    <CartProvider>
      <div className="min-h-screen bg-background text-foreground">
        <Navbar />
        <main>
          <section className="bg-primary text-primary-foreground">
            <div className="mx-auto grid min-h-[calc(100svh-96px)] max-w-7xl lg:grid-cols-12">
              <div className="relative min-h-[420px] overflow-hidden lg:col-span-6 lg:min-h-full">
                <Image src="/images/neon_rickshaw_tee.jpg" alt="Neon Rickshaw oversized T-shirt from Drop 01" fill priority sizes="(min-width: 1024px) 50vw, 100vw" className="object-cover" />
                <div className="absolute inset-0 bg-gradient-to-t from-black/65 via-transparent to-black/10" aria-hidden />
                <div className="absolute inset-x-0 bottom-0 flex items-end justify-between gap-4 p-5 text-white sm:p-8">
                  <p className="max-w-xs text-sm leading-6 text-white/80">Artwork drawn from the lights, lettering, and moving colour of Dhaka after dark.</p>
                  <span className="shrink-0 font-mono text-lg font-bold">1,200 BDT</span>
                </div>
              </div>

              <div className="flex flex-col justify-center px-4 py-12 sm:px-8 sm:py-16 lg:col-span-6 lg:px-14 lg:py-20">
                <p className="text-sm font-semibold text-primary-foreground/65">Drop 01 · preorder open</p>
                <h1 className="mt-4 max-w-2xl text-balance text-4xl font-bold leading-[1.03] tracking-[-0.035em] sm:text-5xl lg:text-6xl">Dhaka Cyberpunk, made for the people who claim it.</h1>
                <p className="mt-5 max-w-xl text-pretty text-base leading-7 text-primary-foreground/75">Two heavyweight pieces. One limited production run. Reserve your size now; once this window closes, we make only what was ordered.</p>

                <div className="mt-8">
                  <p className="mb-3 text-sm font-semibold text-primary-foreground/65">Preorder closes in</p>
                  <CountdownTimer inverse onOpenChange={setDropOpen} />
                </div>

                <div className="mt-8 flex flex-wrap gap-3">
                  <Link href="#drop-products" className="inline-flex min-h-11 items-center justify-center rounded-lg bg-brand-accent px-6 text-sm font-semibold text-white transition-colors hover:bg-brand-accent-hover">Choose your piece <ArrowRight className="ml-2 size-4" aria-hidden /></Link>
                  <Link href="#how-it-works" className="inline-flex min-h-11 items-center justify-center rounded-lg border border-primary-foreground/25 px-6 text-sm font-semibold text-primary-foreground transition-colors hover:bg-primary-foreground/10">How preorder works</Link>
                </div>

                <dl className="mt-9 grid grid-cols-3 gap-4 border-t border-primary-foreground/15 pt-5 text-sm">
                  <div><dt className="text-primary-foreground/60">Fabric</dt><dd className="mt-1 font-semibold">240 GSM</dd></div>
                  <div><dt className="text-primary-foreground/60">Fit</dt><dd className="mt-1 font-semibold">Oversized</dd></div>
                  <div><dt className="text-primary-foreground/60">Delivery</dt><dd className="mt-1 font-semibold">10–14 days</dd></div>
                </dl>
              </div>
            </div>
          </section>

          <section id="drop-products" className="scroll-mt-24 py-16 sm:py-20 lg:py-24">
            <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
              <div className="mb-9 max-w-2xl">
                <h2 className="text-balance text-3xl font-bold tracking-[-0.025em] sm:text-4xl">Choose your piece from Drop 01</h2>
                <p className="mt-3 text-pretty text-base leading-7 text-muted-foreground">Both designs share the same heavyweight cotton and structured oversized fit. Pick your size before the production list closes.</p>
              </div>
              <div className="grid gap-6 sm:grid-cols-2 lg:max-w-5xl">{preorders.map((product) => <ProductCard key={product.id} {...product} purchasable={dropOpen} unavailableLabel="Drop closed" />)}</div>
            </div>
          </section>

          <section id="how-it-works" className="scroll-mt-24 border-y border-border bg-muted/35">
            <div className="mx-auto max-w-7xl px-4 py-16 sm:px-6 sm:py-20 lg:px-8">
              <div className="grid gap-10 lg:grid-cols-12 lg:gap-16">
                <div className="lg:col-span-4"><h2 className="text-balance text-3xl font-bold tracking-[-0.025em]">From reservation to your door.</h2><p className="mt-3 text-pretty text-sm leading-6 text-muted-foreground">A preorder takes longer than ready stock because your garment does not exist until the run closes. Here is the complete promise.</p></div>
                <ol className="grid gap-px overflow-hidden rounded-xl border border-border bg-border sm:grid-cols-3 lg:col-span-8">
                  <TimelineItem number="1" title="Reserve" body="Choose your size, pay with bKash or Nagad, and receive verification." active />
                  <TimelineItem number="2" title="We make it" body="The run moves through cutting, printing, finishing, and quality control." />
                  <TimelineItem number="3" title="We deliver" body="Your tracking ID is sent when the parcel is handed to the courier." />
                </ol>
              </div>
            </div>
          </section>

          <section className="border-b border-border">
            <div className="mx-auto grid max-w-7xl divide-y divide-border md:grid-cols-3 md:divide-x md:divide-y-0">
              <Promise icon={Banknote} title="Payment verified" body="Your transaction is checked during business hours before production." />
              <Promise icon={Layers} title="Made as one run" body="Every confirmed piece is cut and printed after the window closes." />
              <Promise icon={Truck} title="Tracked nationwide" body="Delivery across Bangladesh with a courier tracking ID." />
            </div>
          </section>

          <section className="py-16 sm:py-20">
            <div className="mx-auto grid max-w-7xl gap-10 px-4 sm:px-6 lg:grid-cols-12 lg:px-8">
              <div className="lg:col-span-4"><PackageCheck className="size-5 text-brand-accent-ink" aria-hidden /><h2 className="mt-4 text-balance text-3xl font-bold tracking-[-0.025em]">Before you preorder</h2><p className="mt-3 max-w-sm text-sm leading-6 text-muted-foreground">Everything that changes when you choose a made-to-order piece instead of ready stock.</p></div>
              <div className="border-t border-border lg:col-span-8">{faqs.map(([question, answer]) => <Faq key={question} question={question} answer={answer} />)}</div>
            </div>
          </section>

          <section className="border-y border-border bg-muted/35 py-10">
            <div className="mx-auto flex max-w-7xl flex-col justify-between gap-5 px-4 sm:flex-row sm:items-center sm:px-6 lg:px-8"><div><h2 className="text-xl font-semibold">Need something that ships sooner?</h2><p className="mt-1 text-sm text-muted-foreground">Browse ready-stock shirts dispatched within one business day.</p></div><Link href="/shop" className="inline-flex min-h-11 items-center self-start text-sm font-semibold text-brand-accent-ink sm:self-auto">Shop ready stock <ArrowRight className="ml-2 size-4" aria-hidden /></Link></div>
          </section>
        </main>
        <Footer />
        <CartDrawer />
      </div>
    </CartProvider>
  );
}

function TimelineItem({ number, title, body, active = false }: { number: string; title: string; body: string; active?: boolean }) { return <li className="bg-background p-6"><span className={`flex size-8 items-center justify-center rounded-full font-mono text-sm font-bold ${active ? "bg-brand-accent text-white" : "bg-muted text-muted-foreground"}`}>{number}</span><h3 className="mt-5 font-semibold">{title}</h3><p className="mt-2 text-sm leading-6 text-muted-foreground">{body}</p></li>; }
function Promise({ icon: Icon, title, body }: { icon: typeof Truck; title: string; body: string }) { return <div className="p-7 sm:p-8"><Icon className="size-5 text-brand-accent-ink" aria-hidden /><h3 className="mt-4 font-semibold">{title}</h3><p className="mt-2 max-w-sm text-sm leading-6 text-muted-foreground">{body}</p></div>; }
function Faq({ question, answer }: { question: string; answer: string }) { const [open, setOpen] = useState(false); return <div className="border-b border-border"><button type="button" onClick={() => setOpen((value) => !value)} aria-expanded={open} className="flex min-h-14 w-full items-center justify-between gap-4 py-4 text-left focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink"><span className="font-semibold">{question}</span><ChevronDown className={`size-5 shrink-0 text-muted-foreground transition-transform ${open ? "rotate-180" : ""}`} aria-hidden /></button>{open && <p className="max-w-2xl pb-5 text-sm leading-6 text-muted-foreground">{answer}</p>}</div>; }
