import Link from "next/link"
import { ArrowLeftIcon } from "lucide-react"

import { CartProvider } from "@/components/storefront/cart-context"
import CartDrawer from "@/components/storefront/cart-drawer"
import Footer from "@/components/storefront/footer"
import Navbar from "@/components/storefront/navbar"

export function AuthShell({
  title,
  description,
  backHref,
  backLabel = "Back to sign-in options",
  children,
  footer,
}: {
  title: string
  description?: string
  backHref?: string
  backLabel?: string
  children: React.ReactNode
  footer?: React.ReactNode
}) {
  return (
    <CartProvider>
      <div className="flex min-h-screen flex-col bg-background text-foreground">
        <Navbar />
        <main className="flex flex-1 items-center justify-center overflow-x-hidden bg-secondary/30 px-4 py-10 sm:px-6 sm:py-16">
          <section className="w-full max-w-[29rem]">
            <div className="rounded-2xl bg-background px-5 py-6 ring-1 ring-border sm:px-8 sm:py-8">
              {backHref ? (
                <Link
                  href={backHref}
                  className="mb-6 inline-flex items-center gap-1.5 rounded-sm text-sm font-medium text-muted-foreground transition-colors hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink focus-visible:ring-offset-2"
                >
                  <ArrowLeftIcon className="size-4" aria-hidden />
                  {backLabel}
                </Link>
              ) : null}

              <header>
                <h1 className="text-2xl font-bold leading-tight tracking-[-0.03em] text-foreground sm:text-3xl">
                  {title}
                </h1>
                {description ? <p className="mt-2 max-w-[42ch] text-sm leading-6 text-muted-foreground">{description}</p> : null}
              </header>

              <div className="mt-7">{children}</div>

              {footer ? <div className="mt-7 border-t pt-5 text-center text-sm text-muted-foreground">{footer}</div> : null}
            </div>
          </section>
        </main>
        <Footer />
        <CartDrawer />
      </div>
    </CartProvider>
  )
}
