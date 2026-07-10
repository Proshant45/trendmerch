import { Metadata } from "next"
import Link from "next/link"
import { Space_Grotesk } from "next/font/google"

import Navbar from "@/components/storefront/navbar"
import Footer from "@/components/storefront/footer"
import CartDrawer from "@/components/storefront/cart-drawer"
import { CartProvider } from "@/components/storefront/cart-context"
import { CustomerLoginForm } from "@/features/auth/components/customer-login-form"

const spaceGrotesk = Space_Grotesk({
  subsets: ["latin"],
  variable: "--font-space-grotesk",
})

export const metadata: Metadata = {
  title: "Login - TrendMerch",
  description: "Sign in to your TrendMerch customer account using OTP.",
}

export default function CustomerLoginPage() {
  return (
    <CartProvider>
      <div
        className={`${spaceGrotesk.variable} bg-background text-foreground min-h-screen flex flex-col font-sans antialiased`}
      >
        <Navbar />

        <main className="flex-1 flex items-center justify-center py-12 px-4 sm:px-6 lg:px-8 relative overflow-hidden">
          <div className="w-full max-w-md space-y-6 rounded-2xl border border-border bg-card p-8 shadow-md">
            <div className="text-center space-y-2">
              <span className="text-[10px] font-black uppercase tracking-widest text-brand-green-text block">
                ● Customer Authentication
              </span>
              <h1 className="font-[family-name:var(--font-space-grotesk)] text-2xl sm:text-3xl font-black uppercase text-foreground tracking-tight">
                Customer Login
              </h1>
              <p className="text-muted-foreground text-xs font-medium">
                Enter your Bangladeshi mobile number to receive a one-time verification code (OTP).
              </p>
            </div>

            <CustomerLoginForm />

            <div className="text-center text-[10px] text-muted-foreground font-medium pt-2">
              By logging in, you agree to our{" "}
              <Link href="/terms" className="hover:text-foreground underline">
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
