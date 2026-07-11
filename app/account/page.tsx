"use client"

import React, { useState, useEffect } from "react"
import Link from "next/link"
import { useRouter } from "next/navigation"
import { Space_Grotesk } from "next/font/google"
import { Loader2 as Loader2Icon, LogOut, Package, User } from "lucide-react"
import { toast } from "sonner"

import Navbar from "@/components/storefront/navbar"
import Footer from "@/components/storefront/footer"
import CartDrawer from "@/components/storefront/cart-drawer"
import { CartProvider } from "@/components/storefront/cart-context"
import { Button } from "@/components/ui/button"
import { checkCustomerAuth, logoutCustomerAction } from "@/features/auth/actions/customer-session"
import { updateCustomerProfile, getMyOrders } from "@/lib/api/customer"
import type { CustomerUser } from "@/lib/auth/customer-session"
import type { Order } from "@/lib/domain/orders"
import { orderStatusLabels, paymentStatusLabels, deliveryStatusLabels } from "@/lib/domain/orders"
import { poishaToTaka } from "@/lib/format/money"

const spaceGrotesk = Space_Grotesk({
  subsets: ["latin"],
  variable: "--font-space-grotesk",
})

function AccountDashboard() {
  const router = useRouter()
  const [token, setToken] = useState<string | null>(null)
  const [customer, setCustomer] = useState<CustomerUser | null>(null)
  const [orders, setOrders] = useState<Order[]>([])
  const [isLoading, setIsLoading] = useState(true)

  // Profile Edit fields state
  const [profileForm, setProfileForm] = useState({
    name: "",
    email: "",
    default_district: "",
    default_area: "",
    default_address: "",
  })
  const [isUpdating, setIsUpdating] = useState(false)

  useEffect(() => {
    async function initDashboard() {
      try {
        const auth = await checkCustomerAuth()
        if (auth.authenticated && auth.token && auth.user) {
          setToken(auth.token)
          setCustomer(auth.user)
          setProfileForm({
            name: auth.user.name || "",
            email: auth.user.email || "",
            default_district: auth.user.default_district || "",
            default_area: auth.user.default_area || "",
            default_address: auth.user.default_address || "",
          })

          // Fetch past orders
          const ordersRes = await getMyOrders(auth.token, 1, 50)
          setOrders(ordersRes.data || [])
        } else {
          router.push("/login")
        }
      } catch {
        router.push("/login")
      } finally {
        setIsLoading(false)
      }
    }
    initDashboard()
  }, [router])

  const handleInputChange = (
    e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>
  ) => {
    const { name, value } = e.target
    setProfileForm((prev) => ({ ...prev, [name]: value }))
  }

  const handleProfileSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!token) return

    setIsUpdating(true)
    try {
      const updated = await updateCustomerProfile(token, profileForm)
      setCustomer(updated)
      toast.success("Profile updated successfully!")
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to update profile.")
    } finally {
      setIsUpdating(false)
    }
  }

  const handleLogout = async () => {
    try {
      await logoutCustomerAction()
    } catch {
      router.push("/")
    }
  }

  if (isLoading) {
    return (
      <div className="mx-auto max-w-xl text-center py-32 px-4 flex-1">
        <Loader2Icon className="animate-spin text-brand-green-text h-10 w-10 mx-auto" />
        <p className="text-muted-foreground text-xs font-bold uppercase tracking-widest mt-4">
          Loading Account Hub...
        </p>
      </div>
    )
  }

  return (
    <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8 py-10 flex-1 space-y-10">
      {/* Header Panel */}
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between border-b border-border pb-6 gap-4">
        <div>
          <span className="text-[10px] font-mono font-black text-brand-green-text uppercase tracking-widest block mb-1">
            ● Authorized Customer Account
          </span>
          <h1 className="font-[family-name:var(--font-space-grotesk)] text-2xl sm:text-3xl font-black uppercase text-foreground tracking-tight">
            Account Dashboard
          </h1>
          <p className="text-muted-foreground text-xs font-medium mt-1">
            Manage your default shipping addresses, phone verification, and lookup history.
          </p>
        </div>

        <button
          onClick={handleLogout}
          className="inline-flex items-center space-x-2 self-start py-2.5 px-4 rounded border border-red-500/20 bg-red-500/5 hover:bg-red-500/10 text-red-400 font-bold text-xs uppercase tracking-wider transition-all cursor-pointer"
        >
          <LogOut className="h-4 w-4" />
          <span>Log Out</span>
        </button>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-12 gap-8 items-start">
        {/* Left Side: Profile Editing */}
        <form onSubmit={handleProfileSubmit} className="lg:col-span-5 space-y-6">
          <div className="p-6 rounded-2xl border border-border bg-card shadow-md space-y-4">
            <div className="flex items-center space-x-2 border-b border-border pb-3">
              <User className="h-5 w-5 text-brand-green-text" />
              <h2 className="font-[family-name:var(--font-space-grotesk)] text-base font-black uppercase text-foreground">
                Buyer Profile
              </h2>
            </div>

            {/* Phone (Immutable) */}
            <div className="flex flex-col space-y-1.5">
              <label className="text-[9px] font-black uppercase tracking-wider text-muted-foreground">
                Verified Phone Number
              </label>
              <input
                type="text"
                disabled
                value={customer?.phone_normalized || ""}
                className="rounded bg-muted border border-border px-3 py-2.5 text-xs font-mono font-bold text-muted-foreground cursor-not-allowed"
              />
            </div>

            {/* Name */}
            <div className="flex flex-col space-y-1.5">
              <label htmlFor="name" className="text-[9px] font-black uppercase tracking-wider text-muted-foreground">
                Full Name
              </label>
              <input
                type="text"
                id="name"
                name="name"
                value={profileForm.name}
                onChange={handleInputChange}
                placeholder="YOUR NAME"
                className="rounded bg-muted border border-border px-3 py-2.5 text-xs font-bold uppercase tracking-wider text-foreground focus:outline-none focus:border-brand-green-text transition-all"
              />
            </div>

            {/* Email */}
            <div className="flex flex-col space-y-1.5">
              <label htmlFor="email" className="text-[9px] font-black uppercase tracking-wider text-muted-foreground">
                Email Address
              </label>
              <input
                type="email"
                id="email"
                name="email"
                value={profileForm.email}
                onChange={handleInputChange}
                placeholder="YOUR EMAIL"
                className="rounded bg-muted border border-border px-3 py-2.5 text-xs font-bold uppercase tracking-wider text-foreground focus:outline-none focus:border-brand-green-text transition-all"
              />
            </div>

            {/* District & Area */}
            <div className="grid grid-cols-2 gap-3">
              <div className="flex flex-col space-y-1.5">
                <label htmlFor="default_district" className="text-[9px] font-black uppercase tracking-wider text-muted-foreground">
                  District
                </label>
                <input
                  type="text"
                  id="default_district"
                  name="default_district"
                  value={profileForm.default_district}
                  onChange={handleInputChange}
                  placeholder="DHAKA"
                  className="rounded bg-muted border border-border px-3 py-2.5 text-xs font-bold uppercase tracking-wider text-foreground focus:outline-none focus:border-brand-green-text transition-all"
                />
              </div>

              <div className="flex flex-col space-y-1.5">
                <label htmlFor="default_area" className="text-[9px] font-black uppercase tracking-wider text-muted-foreground">
                  Area / Thana
                </label>
                <input
                  type="text"
                  id="default_area"
                  name="default_area"
                  value={profileForm.default_area}
                  onChange={handleInputChange}
                  placeholder="MIRPUR"
                  className="rounded bg-muted border border-border px-3 py-2.5 text-xs font-bold uppercase tracking-wider text-foreground focus:outline-none focus:border-brand-green-text transition-all"
                />
              </div>
            </div>

            {/* Address */}
            <div className="flex flex-col space-y-1.5">
              <label htmlFor="default_address" className="text-[9px] font-black uppercase tracking-wider text-muted-foreground">
                Default Shipping Address
              </label>
              <textarea
                id="default_address"
                name="default_address"
                rows={3}
                value={profileForm.default_address}
                onChange={handleInputChange}
                placeholder="DETAILED SHIPPING ADDRESS"
                className="rounded bg-muted border border-border px-3 py-2.5 text-xs font-bold uppercase tracking-wider text-foreground focus:outline-none focus:border-brand-green-text transition-all resize-none"
              />
            </div>

            <Button
              type="submit"
              disabled={isUpdating}
              className="w-full bg-primary hover:bg-primary/90 text-primary-foreground font-black text-xs uppercase tracking-widest cursor-pointer mt-2"
            >
              {isUpdating && <Loader2Icon className="animate-spin text-black" />}
              SAVE PROFILE DETAILS
            </Button>
          </div>
        </form>

        {/* Right Side: Order History */}
        <div className="lg:col-span-7 space-y-6">
          <div className="p-6 rounded-2xl border border-border bg-card shadow-md space-y-4">
            <div className="flex items-center space-x-2 border-b border-border pb-3">
              <Package className="h-5 w-5 text-brand-green-text" />
              <h2 className="font-[family-name:var(--font-space-grotesk)] text-base font-black uppercase text-foreground">
                Purchase History
              </h2>
            </div>

            {orders.length === 0 ? (
              <div className="py-12 text-center space-y-3">
                <p className="text-muted-foreground text-xs font-bold uppercase tracking-wider font-mono">
                  NO PURCHASE HISTORY RECORDED YET.
                </p>
                <Link
                  href="/shop"
                  className="inline-block py-2.5 px-5 bg-[#8aff00] hover:bg-[#a3ff33] text-black font-black text-[10px] uppercase tracking-widest rounded transition-all cursor-pointer"
                >
                  START SHOPPING Ready Stock
                </Link>
              </div>
            ) : (
              <div className="space-y-4 max-h-[500px] overflow-y-auto pr-1">
                {orders.map((order) => (
                  <div
                    key={order.id}
                    className="p-4 rounded-xl border border-border bg-muted/10 hover:border-brand-green-text/20 transition-all text-xs space-y-3"
                  >
                    <div className="flex justify-between items-center">
                      <div>
                        <span className="font-mono text-muted-foreground block text-[9px] uppercase">
                          ORDER NUMBER
                        </span>
                        <span className="font-bold text-foreground font-mono">{order.order_number}</span>
                      </div>
                      <span className="font-mono text-brand-green-text font-black text-sm">
                        {poishaToTaka(order.total).toLocaleString()} BDT
                      </span>
                    </div>

                    <div className="grid grid-cols-3 gap-2 border-t border-b border-border py-2 text-[10px]">
                      <div>
                        <span className="text-muted-foreground uppercase block mb-0.5">Order</span>
                        <span className="font-bold text-foreground uppercase">
                          {orderStatusLabels[order.order_status] || order.order_status}
                        </span>
                      </div>
                      <div>
                        <span className="text-muted-foreground uppercase block mb-0.5">Payment</span>
                        <span className="font-bold text-foreground uppercase">
                          {paymentStatusLabels[order.payment_status] || order.payment_status}
                        </span>
                      </div>
                      <div>
                        <span className="text-muted-foreground uppercase block mb-0.5">Delivery</span>
                        <span className="font-bold text-foreground uppercase">
                          {deliveryStatusLabels[order.delivery_status] || order.delivery_status}
                        </span>
                      </div>
                    </div>

                    <div className="flex justify-between items-center text-[10px] text-muted-foreground">
                      <span>Placed on: {new Date(order.created_at).toLocaleDateString()}</span>
                      <span className="uppercase">
                        Type: {order.order_type === "ready_stock" ? "Ready Stock" : "Preorder"}
                      </span>
                    </div>
                  </div>
                ))}
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  )
}

export default function AccountPage() {
  return (
    <CartProvider>
      <div
        className={`${spaceGrotesk.variable} bg-background text-foreground min-h-screen flex flex-col font-sans antialiased`}
      >
        <Navbar />
        <AccountDashboard />
        <Footer />
        <CartDrawer />
      </div>
    </CartProvider>
  )
}
