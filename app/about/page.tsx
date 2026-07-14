import Image from "next/image"
import Link from "next/link"
import { ArrowRight, CheckCircle2 } from "lucide-react"

import CartDrawer from "@/components/storefront/cart-drawer"
import { CartProvider } from "@/components/storefront/cart-context"
import Footer from "@/components/storefront/footer"
import Navbar from "@/components/storefront/navbar"

export default function About() {
  return (
    <CartProvider>
      <div className="flex min-h-screen flex-col bg-background text-foreground">
        <Navbar />
        <main className="flex-1">
          <section className="border-b border-border">
            <div className="mx-auto grid min-h-[640px] max-w-7xl lg:grid-cols-12">
              <div className="flex flex-col justify-center px-4 py-16 sm:px-6 lg:col-span-6 lg:px-10 lg:py-24">
                <p className="text-sm font-semibold text-brand-accent-ink">Born in Dhaka. Tuned into everywhere.</p>
                <h1 className="mt-4 max-w-2xl text-balance text-5xl font-bold leading-[1.02] tracking-[-0.04em] sm:text-6xl">
                  We turn the moments people share into things they can keep.
                </h1>
                <p className="mt-6 max-w-xl text-pretty text-base leading-7 text-muted-foreground">
                  TrendMerch follows the cultural conversation—from Bangla typography and street art to memes, entertainment, fandom, and creator-led ideas—then gives approved concepts a physical form.
                </p>
              </div>
              <div className="relative min-h-[420px] bg-muted lg:col-span-6 lg:min-h-full">
                <Image
                  src="/images/chaos_dhaka_tee.jpg"
                  alt="Chaos Dhaka typography artwork applied to TrendMerch merchandise"
                  fill
                  priority
                  sizes="(min-width: 1024px) 50vw, 100vw"
                  className="object-cover"
                />
              </div>
            </div>
          </section>

          <section className="border-b border-border py-16 sm:py-20 lg:py-24">
            <div className="mx-auto grid max-w-7xl gap-12 px-4 sm:px-6 lg:grid-cols-12 lg:items-center lg:px-8">
              <div className="relative min-h-[420px] overflow-hidden rounded-xl bg-muted lg:col-span-5">
                <Image
                  src="/images/neon_rickshaw_back.jpg"
                  alt="Neon rickshaw artwork inspired by Bangladesh street culture"
                  fill
                  sizes="(min-width: 1024px) 42vw, 100vw"
                  className="object-cover"
                />
              </div>
              <div className="lg:col-span-6 lg:col-start-7">
                <h2 className="text-balance text-4xl font-bold tracking-[-0.03em]">The idea comes first. The format follows.</h2>
                <div className="mt-6 space-y-4 text-pretty text-base leading-7 text-muted-foreground">
                  <p>
                    A strong concept should not be trapped on one kind of product. The same approved artwork might become a heavyweight T-shirt, an embroidered cap, a tote, a hoodie, or a limited object—each treated as its own physical product.
                  </p>
                  <p>
                    That is why we separate cultural inspiration, merchandise type, and fulfilment. It keeps the storytelling expressive and the ordering details honest.
                  </p>
                </div>
              </div>
            </div>
          </section>

          <section className="bg-muted/35 py-16 sm:py-20 lg:py-24">
            <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
              <h2 className="max-w-2xl text-balance text-4xl font-bold tracking-[-0.03em]">How a trend becomes merchandise</h2>
              <div className="mt-10 grid border-y border-border md:grid-cols-3">
                <Principle
                  title="Read the moment"
                  body="We look for ideas with real cultural energy—not simply whatever is producing the loudest numbers today."
                />
                <Principle
                  title="Review before release"
                  body="Relevance does not equal permission. Concepts are reviewed for rights, sensitivity, context, and production risk before publication."
                />
                <Principle
                  title="Make the right object"
                  body="We choose materials, dimensions, decoration methods, and fulfilment around the physical product instead of forcing every idea onto a T-shirt."
                />
              </div>
            </div>
          </section>

          <section className="border-y border-border bg-primary text-primary-foreground">
            <div className="mx-auto flex max-w-7xl flex-col justify-between gap-8 px-4 py-14 sm:px-6 md:flex-row md:items-center lg:px-8">
              <div>
                <h2 className="text-balance text-3xl font-bold tracking-[-0.025em]">Have an idea that should exist?</h2>
                <p className="mt-2 max-w-xl text-sm leading-6 text-primary-foreground/75">Tell us the product, artwork, quantity, deadline, and delivery location. Custom and bulk work starts with a feasibility review and quote.</p>
              </div>
              <Link href="/contact" className="inline-flex min-h-11 shrink-0 items-center self-start rounded-lg bg-brand-accent px-5 text-sm font-semibold text-white md:self-auto">
                Start a request <ArrowRight className="ml-2 size-4" aria-hidden />
              </Link>
            </div>
          </section>
        </main>
        <Footer />
        <CartDrawer />
      </div>
    </CartProvider>
  )
}

function Principle({ title, body }: { title: string; body: string }) {
  return (
    <div className="border-b border-border py-7 md:border-b-0 md:border-r md:px-7 md:first:pl-0 md:last:border-r-0 md:last:pr-0">
      <CheckCircle2 className="size-5 text-brand-accent-ink" aria-hidden />
      <h3 className="mt-4 text-xl font-semibold">{title}</h3>
      <p className="mt-2 text-pretty text-sm leading-6 text-muted-foreground">{body}</p>
    </div>
  )
}
