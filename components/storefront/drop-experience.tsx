"use client"

import { useState } from "react"
import Image from "next/image"
import Link from "next/link"
import {
  ArrowRight,
  Banknote,
  ChevronDown,
  Clock3,
  Layers,
  PackageCheck,
  Truck,
} from "lucide-react"

import { CartProvider } from "@/components/storefront/cart-context"
import CartDrawer from "@/components/storefront/cart-drawer"
import CountdownTimer from "@/components/storefront/countdown-timer"
import Footer from "@/components/storefront/footer"
import Navbar from "@/components/storefront/navbar"
import ProductCard from "@/components/storefront/product-card"
import type { StorefrontDrop } from "@/lib/api/public-drops"
import { dropStatusLabels } from "@/lib/domain/drops"
import { campaignPurchasability } from "@/lib/domain/campaign-window"

export function DropExperience({ drop }: { drop: StorefrontDrop | null }) {
  const [windowOpen, setWindowOpen] = useState(false)

  if (!drop) {
    return <DropUnavailable />
  }

  const eligibility = campaignPurchasability({ status: drop.status, startsAt: drop.starts_at, closesAt: drop.closes_at })
  const acceptsOrders = eligibility.purchasable
  const purchasable = acceptsOrders && windowOpen
  const heroProduct = drop.products[0]
  const heroImage = heroProduct?.image ?? "/images/neon_rickshaw_tee.jpg"
  const startingPrice = drop.products.reduce<number | null>(
    (minimum, product) =>
      minimum === null ? product.price : Math.min(minimum, product.price),
    null,
  )
  const deliveryWindow = formatDateRange(
    drop.estimated_delivery_start,
    drop.estimated_delivery_end,
  )
  const unavailableLabel =
    drop.status === "scheduled" ? "Not open yet" : "Drop closed"

  return (
    <CartProvider>
      <div className="min-h-screen bg-background text-foreground">
        <Navbar />
        <main>
          <section className="overflow-hidden bg-primary text-primary-foreground">
            <div className="mx-auto grid min-h-[calc(100svh-96px)] max-w-[1440px] lg:grid-cols-12">
              <div className="relative min-h-[58svh] overflow-hidden lg:order-2 lg:col-span-7 lg:min-h-full">
                <Image
                  src={heroImage}
                  alt={heroProduct ? `${heroProduct.name} from ${drop.name}` : drop.name}
                  fill
                  priority
                  sizes="(min-width: 1024px) 58vw, 100vw"
                  className="object-cover"
                />
                <div
                  className="absolute inset-0 bg-gradient-to-t from-black/65 via-transparent to-black/10"
                  aria-hidden
                />
                <div className="absolute inset-x-0 bottom-0 flex items-end justify-between gap-4 p-5 text-white sm:p-8">
                  <span className="max-w-sm text-sm font-medium leading-6 text-white/85">
                    {heroProduct?.name ?? drop.name}
                  </span>
                  <span className="text-sm text-white/75">Campaign image</span>
                </div>
              </div>

              <div className="flex flex-col justify-between px-4 py-10 sm:px-8 sm:py-14 lg:col-span-5 lg:px-12 lg:py-14 xl:px-16">
                <div className="flex items-center justify-between gap-4 text-sm font-semibold">
                  <p className="text-primary-foreground/70">{drop.code}</p>
                  <p className="inline-flex items-center gap-2"><span className="size-2 rounded-full bg-brand-accent" aria-hidden />{dropStatusLabels[drop.status]}</p>
                </div>
                <div className="py-12 lg:py-16">
                <h1 className="max-w-2xl text-balance text-5xl font-bold leading-[0.98] tracking-[-0.035em] sm:text-6xl lg:text-7xl">
                  {drop.name}
                </h1>
                {drop.description && (
                  <p className="mt-5 max-w-xl text-pretty text-base leading-7 text-primary-foreground/80">
                    {drop.description}
                  </p>
                )}

                <div className="mt-9">
                  {acceptsOrders && drop.closes_at ? (
                    <>
                      <p className="mb-3 text-sm font-semibold text-primary-foreground/70">
                        Preorder closes in
                      </p>
                      <CountdownTimer
                        inverse
                        target={drop.closes_at}
                        onOpenChange={setWindowOpen}
                      />
                    </>
                  ) : (
                    <CampaignTiming drop={drop} />
                  )}
                </div>

                <div className="mt-9 flex flex-wrap gap-3">
                  <Link
                    href="#drop-products"
                    className="inline-flex min-h-12 items-center justify-center rounded-lg bg-brand-accent px-6 text-sm font-semibold text-white transition-[background-color,transform] hover:bg-brand-accent-hover active:translate-y-px"
                  >
                    {purchasable ? "Choose your piece" : "View the assortment"}
                    <ArrowRight className="ml-2 size-4" aria-hidden />
                  </Link>
                  <Link
                    href="#how-it-works"
                    className="inline-flex min-h-12 items-center justify-center rounded-lg border border-primary-foreground/25 px-6 text-sm font-semibold text-primary-foreground transition-colors hover:bg-primary-foreground/10"
                  >
                    How preorder works
                  </Link>
                </div>

                </div>
                <dl className="grid grid-cols-2 gap-5 border-t border-primary-foreground/15 pt-5 text-sm">
                  <div>
                    <dt className="text-primary-foreground/65">Payment</dt>
                    <dd className="mt-1 font-semibold">{paymentLabel(drop.payment_rule)}</dd>
                  </div>
                  <div>
                    <dt className="text-primary-foreground/65">Estimated delivery</dt>
                    <dd className="mt-1 font-semibold">{deliveryWindow}</dd>
                  </div>
                </dl>
              </div>
            </div>
          </section>

          <section id="drop-products" className="scroll-mt-24 py-16 sm:py-20 lg:py-28">
            <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
              <div className="mb-10 grid gap-5 border-b border-border pb-8 lg:grid-cols-12 lg:items-end">
                <h2 className="text-balance text-3xl font-bold tracking-[-0.025em] sm:text-4xl lg:col-span-7">
                  Made for this run
                </h2>
                <p className="max-w-xl text-pretty text-base leading-7 text-muted-foreground lg:col-span-5">
                  Prices and available options come directly from this campaign. Choose only
                  from the variants committed to the production run.
                </p>
              </div>
              {drop.products.length > 0 ? (
                <div className="grid grid-cols-2 gap-x-3 gap-y-10 sm:gap-x-6 lg:grid-cols-3 lg:gap-x-8">
                  {drop.products.map((product) => (
                    <ProductCard
                      key={product.id}
                      {...product}
                      purchasable={purchasable}
                      unavailableLabel={unavailableLabel}
                      href={`/products/${product.id}?drop=${encodeURIComponent(drop.slug)}`}
                      showMerchandiseType
                    />
                  ))}
                </div>
              ) : (
                <div className="border-y border-border py-16 text-center">
                  <h3 className="text-lg font-semibold">Assortment is being prepared</h3>
                  <p className="mt-2 text-sm text-muted-foreground">
                    Products will appear here when the campaign assortment is ready.
                  </p>
                </div>
              )}
            </div>
          </section>

          <HowItWorks status={drop.status} />

          <section className="bg-brand-accent text-white">
            <div className="mx-auto flex max-w-7xl flex-col gap-5 px-4 py-9 sm:flex-row sm:items-center sm:justify-between sm:px-6 lg:px-8">
              <div className="flex items-start gap-4">
                <Clock3 className="mt-0.5 size-5 shrink-0" aria-hidden />
                <div>
                  <h2 className="font-semibold">One window. One production run.</h2>
                  <p className="mt-1 max-w-2xl text-sm leading-6 text-white/80">Orders are collected before production begins, so the close date and delivery estimate stay visible from selection through checkout.</p>
                </div>
              </div>
              {startingPrice !== null ? <p className="shrink-0 text-lg font-bold tabular-nums">From {startingPrice.toLocaleString("en-BD")} BDT</p> : null}
            </div>
          </section>

          <section className="border-b border-border">
            <div className="mx-auto grid max-w-7xl divide-y divide-border md:grid-cols-3 md:divide-x md:divide-y-0">
              <Promise
                icon={Banknote}
                title="Payment verified"
                body="A submitted transaction is checked before it counts toward production."
              />
              <Promise
                icon={Layers}
                title="Made as one run"
                body="Paid and approved quantities move into production after the drop closes."
              />
              <Promise
                icon={Truck}
                title="Delivery window visible"
                body={`The current customer promise is ${deliveryWindow}.`}
              />
            </div>
          </section>

          <DropFaqs drop={drop} />

          <section className="border-y border-border bg-muted/35 py-10">
            <div className="mx-auto flex max-w-7xl flex-col justify-between gap-5 px-4 sm:flex-row sm:items-center sm:px-6 lg:px-8">
              <div>
                <h2 className="text-xl font-semibold">Need something that ships sooner?</h2>
                <p className="mt-1 text-sm text-muted-foreground">
                  Browse ready-stock merchandise dispatched after confirmation.
                </p>
              </div>
              <Link
                href="/shop"
                className="inline-flex min-h-11 items-center self-start text-sm font-semibold text-brand-accent-ink sm:self-auto"
              >
                Shop ready stock <ArrowRight className="ml-2 size-4" aria-hidden />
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

function DropUnavailable() {
  return (
    <CartProvider>
      <div className="min-h-screen bg-background text-foreground">
        <Navbar />
        <main className="mx-auto grid min-h-[65svh] max-w-3xl place-items-center px-4 py-20 text-center">
          <div>
            <PackageCheck className="mx-auto size-7 text-brand-accent-ink" aria-hidden />
            <h1 className="mt-5 text-balance text-4xl font-bold tracking-[-0.03em]">
              No public drop is available right now
            </h1>
            <p className="mx-auto mt-4 max-w-xl text-pretty text-base leading-7 text-muted-foreground">
              The next campaign may still be in preparation, or live campaign data is
              temporarily unavailable. Ready-stock products remain available.
            </p>
            <Link
              href="/shop"
              className="mt-7 inline-flex min-h-11 items-center rounded-lg bg-primary px-5 text-sm font-semibold text-primary-foreground"
            >
              Shop ready stock <ArrowRight className="ml-2 size-4" aria-hidden />
            </Link>
          </div>
        </main>
        <Footer />
        <CartDrawer />
      </div>
    </CartProvider>
  )
}

function CampaignTiming({ drop }: { drop: StorefrontDrop }) {
  if (drop.status === "scheduled" && drop.starts_at) {
    return (
      <div className="inline-flex min-h-11 items-center rounded-lg bg-primary-foreground/10 px-4 text-sm font-semibold">
        Preorders open {formatDateTime(drop.starts_at)}
      </div>
    )
  }
  return (
    <div className="inline-flex min-h-11 items-center rounded-lg bg-primary-foreground/10 px-4 text-sm font-semibold">
      {dropStatusLabels[drop.status]}
    </div>
  )
}

function HowItWorks({ status }: { status: StorefrontDrop["status"] }) {
  const productionActive = status === "production_pending" || status === "in_production"
  const fulfilled = status === "production_complete" || status === "archived"
  return (
    <section id="how-it-works" className="scroll-mt-24 border-y border-border bg-muted/35">
      <div className="mx-auto max-w-7xl px-4 py-16 sm:px-6 sm:py-20 lg:px-8">
        <div className="grid gap-10 lg:grid-cols-12 lg:gap-16">
          <div className="lg:col-span-4">
            <h2 className="text-balance text-3xl font-bold tracking-[-0.025em]">
              From reservation to your door.
            </h2>
            <p className="mt-3 text-pretty text-sm leading-6 text-muted-foreground">
              The complete run moves together after the preorder window closes.
            </p>
          </div>
          <ol className="grid gap-px overflow-hidden rounded-xl border border-border bg-border sm:grid-cols-3 lg:col-span-8">
            <TimelineItem number="1" title="Reserve" body="Choose a committed variant and submit the required payment." active={!productionActive && !fulfilled} />
            <TimelineItem number="2" title="We make it" body="The paid run moves through production and quality control." active={productionActive} />
            <TimelineItem number="3" title="We deliver" body="Completed pieces are prepared for customer delivery." active={fulfilled} />
          </ol>
        </div>
      </div>
    </section>
  )
}

function DropFaqs({ drop }: { drop: StorefrontDrop }) {
  const faqs = [
    [
      "What makes this a preorder?",
      "Only variants selected for this campaign can be ordered. Paid and approved quantities move into production together after the window closes.",
    ],
    [
      "When will my order arrive?",
      `The current estimated delivery window is ${formatDateRange(drop.estimated_delivery_start, drop.estimated_delivery_end)}.`,
    ],
    [
      "How do I pay?",
      `${paymentLabel(drop.payment_rule)}. A transaction submission is not counted as paid until staff verification is complete.`,
    ],
  ]
  return (
    <section className="py-16 sm:py-20">
      <div className="mx-auto grid max-w-7xl gap-10 px-4 sm:px-6 lg:grid-cols-12 lg:px-8">
        <div className="lg:col-span-4">
          <PackageCheck className="size-5 text-brand-accent-ink" aria-hidden />
          <h2 className="mt-4 text-balance text-3xl font-bold tracking-[-0.025em]">
            Before you preorder
          </h2>
          <p className="mt-3 max-w-sm text-sm leading-6 text-muted-foreground">
            Campaign timing, payment, and delivery information from the live drop.
          </p>
        </div>
        <div className="border-t border-border lg:col-span-8">
          {faqs.map(([question, answer]) => (
            <Faq key={question} question={question} answer={answer} />
          ))}
        </div>
      </div>
    </section>
  )
}

function TimelineItem({ number, title, body, active = false }: { number: string; title: string; body: string; active?: boolean }) {
  return <li className="bg-background p-6"><span className={`flex size-8 items-center justify-center rounded-full font-mono text-sm font-bold ${active ? "bg-brand-accent text-white" : "bg-muted text-muted-foreground"}`}>{number}</span><h3 className="mt-5 font-semibold">{title}</h3><p className="mt-2 text-sm leading-6 text-muted-foreground">{body}</p></li>
}

function Promise({ icon: Icon, title, body }: { icon: typeof Truck; title: string; body: string }) {
  return <div className="p-7 sm:p-8"><Icon className="size-5 text-brand-accent-ink" aria-hidden /><h3 className="mt-4 font-semibold">{title}</h3><p className="mt-2 max-w-sm text-sm leading-6 text-muted-foreground">{body}</p></div>
}

function Faq({ question, answer }: { question: string; answer: string }) {
  const [open, setOpen] = useState(false)
  return <div className="border-b border-border"><button type="button" onClick={() => setOpen((value) => !value)} aria-expanded={open} className="flex min-h-14 w-full items-center justify-between gap-4 py-4 text-left focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink"><span className="font-semibold">{question}</span><ChevronDown className={`size-5 shrink-0 text-muted-foreground transition-transform ${open ? "rotate-180" : ""}`} aria-hidden /></button>{open && <p className="max-w-2xl pb-5 text-sm leading-6 text-muted-foreground">{answer}</p>}</div>
}

function paymentLabel(rule: StorefrontDrop["payment_rule"]) {
  if (rule === "full_payment") return "Full payment required"
  if (rule === "cod_remaining_allowed") return "Advance, then remaining by COD"
  return "Advance payment required"
}

function formatDateTime(value: string) {
  return new Intl.DateTimeFormat("en-BD", {
    dateStyle: "medium",
    timeStyle: "short",
    timeZone: "Asia/Dhaka",
  }).format(new Date(value))
}

function formatDateRange(start?: string | null, end?: string | null) {
  if (!start || !end) return "To be confirmed"
  const formatter = new Intl.DateTimeFormat("en-BD", {
    day: "numeric",
    month: "short",
    year: "numeric",
    timeZone: "Asia/Dhaka",
  })
  return `${formatter.format(new Date(start))}–${formatter.format(new Date(end))}`
}
