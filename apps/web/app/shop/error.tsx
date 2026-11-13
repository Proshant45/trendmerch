"use client"

import Link from "next/link"
import CartDrawer from "@/components/storefront/cart-drawer"
import { CartProvider } from "@/components/storefront/cart-context"
import Footer from "@/components/storefront/footer"
import Navbar from "@/components/storefront/navbar"

export default function ShopError({ reset }: { error: Error & { digest?: string }; reset: () => void }) {
  return (
    <CartProvider>
      <div className="flex min-h-screen flex-col bg-background text-foreground">
        <Navbar />
        <main className="grid min-h-[60svh] flex-1 place-items-center px-4 py-16 text-center">
      <div className="max-w-lg">
        <p className="text-xs font-bold uppercase tracking-[0.12em] text-brand-accent-ink">Catalogue unavailable</p>
        <h1 className="mt-3 text-balance text-3xl font-bold tracking-[-0.03em]">The stock room needs another moment</h1>
        <p className="mt-4 text-pretty text-sm leading-6 text-muted-foreground">We could not load current products and availability. Try again before making a purchase decision.</p>
        <div className="mt-7 flex flex-wrap justify-center gap-3">
          <button type="button" onClick={reset} className="min-h-11 rounded-lg bg-primary px-5 text-sm font-semibold text-primary-foreground transition-colors hover:bg-primary/90">Try again</button>
          <Link href="/" className="inline-flex min-h-11 items-center rounded-lg border border-border px-5 text-sm font-semibold transition-colors hover:bg-secondary">Return home</Link>
        </div>
      </div>
        </main>
        <Footer />
        <CartDrawer />
      </div>
    </CartProvider>
  )
}
