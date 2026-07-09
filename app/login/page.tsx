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
        className={`${spaceGrotesk.variable} dark bg-[#09090b] text-white min-h-screen flex flex-col font-sans antialiased`}
      >
        <Navbar />

        <main className="flex-1 flex items-center justify-center py-12 px-4 sm:px-6 lg:px-8 relative overflow-hidden">
          {/* Cyberpunk Grid Background */}
          <div className="absolute inset-0 -z-20 cyber-grid opacity-30 [mask-image:radial-gradient(ellipse_at_center,transparent_20%,black_80%)] pointer-events-none" />

          {/* Ambient Glows */}
          <div className="absolute right-[-10%] top-[20%] -z-10 h-[300px] w-[300px] rounded-full bg-[#8aff00]/5 blur-[100px] pointer-events-none" />
          <div className="absolute left-[-10%] bottom-[20%] -z-10 h-[250px] w-[250px] rounded-full bg-purple-500/5 blur-[80px] pointer-events-none" />

          <div className="w-full max-w-md space-y-6 rounded-2xl border border-white/10 bg-zinc-900/40 p-8 shadow-2xl backdrop-blur-md">
            <div className="text-center space-y-2">
              <span className="text-[10px] font-black uppercase tracking-widest text-[#8aff00] block">
                ● Customer Authentication
              </span>
              <h1 className="font-[family-name:var(--font-space-grotesk)] text-2xl sm:text-3xl font-black uppercase text-white tracking-tight">
                Customer Login
              </h1>
              <p className="text-zinc-500 text-xs font-medium">
                Enter your Bangladeshi mobile number to receive a one-time verification code (OTP).
              </p>
            </div>

            <CustomerLoginForm />

            <div className="text-center text-[10px] text-zinc-500 font-medium pt-2">
              By logging in, you agree to our{" "}
              <Link href="/terms" className="hover:text-white underline">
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
