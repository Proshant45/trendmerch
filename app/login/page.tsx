import { Metadata } from "next"
import Link from "next/link"

import Navbar from "@/components/storefront/navbar"
import Footer from "@/components/storefront/footer"
import CartDrawer from "@/components/storefront/cart-drawer"
import { CartProvider } from "@/components/storefront/cart-context"
import { CustomerLoginForm } from "@/features/auth/components/customer-login-form"

export const metadata: Metadata = {
  title: "Login - TrendMerch",
  description: "Sign in to your TrendMerch customer account using OTP.",
  robots: { index: false, follow: false, nocache: true },
}

export default function CustomerLoginPage() {
  return (
    <CartProvider>
      <div className="bg-background text-foreground min-h-screen flex flex-col font-sans antialiased">
        <Navbar />

        <main className="flex-1 flex items-center justify-center py-12 px-4 sm:px-6 lg:px-8">
          <div className="w-full max-w-md space-y-6 rounded-xl border border-border bg-card p-8">
            <div className="text-center space-y-2">
              <h1 className="text-2xl font-bold tracking-[-0.025em] text-foreground sm:text-3xl">
                Log in
              </h1>
              <p className="text-sm text-muted-foreground">
                Enter your Bangladeshi mobile number to receive a one-time verification code (OTP).
              </p>
            </div>

            <CustomerLoginForm />

            <div className="text-center text-xs text-muted-foreground pt-2">
              By logging in, you agree to our{" "}
              <Link href="/terms" className="font-medium text-brand-accent-ink hover:underline">
                Terms of Service
              </Link>
              .
            </div>
          </div>
        </main>

        <Footer />
        <CartDrawer />
      </div>
    </CartProvider>
  )
}
