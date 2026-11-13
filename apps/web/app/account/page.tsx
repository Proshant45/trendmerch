"use client"

import React, { useState, useEffect } from "react"
import Link from "next/link"
import { useRouter } from "next/navigation"
import { Loader2 as Loader2Icon, LogOut, Package, User } from "lucide-react"
import { toast } from "sonner"

import Navbar from "@/components/storefront/navbar"
import Footer from "@/components/storefront/footer"
import CartDrawer from "@/components/storefront/cart-drawer"
import { CartProvider } from "@/components/storefront/cart-context"
import { Button } from "@/components/ui/button"
import { checkCustomerAuth, logoutCustomerAction } from "@/features/auth/actions/customer-session"
import { cancelMyOrderAction, getMyOrdersAction, submitPaymentAttemptAction, updateCustomerProfileAction } from "@/features/customer/actions/customer-api"
import type { CustomerUser } from "@/lib/auth/customer-session"
import type { Order } from "@/lib/domain/orders"
import { orderStatusLabels, paymentStatusLabels, deliveryStatusLabels } from "@/lib/domain/orders"
import { poishaToTaka } from "@/lib/format/money"

const labelClass =
  "text-xs font-semibold uppercase tracking-[0.02em] text-muted-foreground"
const inputClass =
  "min-h-11 w-full rounded-md border border-border bg-background px-3 text-sm text-foreground placeholder:text-muted-foreground focus:border-brand-accent-ink focus:outline-none focus:ring-1 focus:ring-brand-accent-ink transition-colors"

function CustomerOrderActions({ order }: { order: Order }) {
  const router = useRouter()
  const [method, setMethod] = useState<"bkash_manual" | "nagad_manual">("bkash_manual")
  const [senderPhone, setSenderPhone] = useState("")
  const [reference, setReference] = useState("")
  const [busy, setBusy] = useState(false)

  const canCancel = order.order_status === "pending_confirmation" && ["unpaid", "pending_verification", "rejected"].includes(order.payment_status)
  const canResubmit = order.order_status === "pending_confirmation" && order.payment_status === "rejected"

  if (!canCancel && !canResubmit) return null

  async function resubmitPayment() {
    if (!senderPhone.trim() || !reference.trim()) {
      toast.error("Enter sender number and transaction ID.")
      return
    }
    setBusy(true)
    try {
      await submitPaymentAttemptAction(order.id, { method, amount: order.amount_due, sender_phone: senderPhone, external_reference: reference }, crypto.randomUUID())
      toast.success("Payment submitted for verification.")
      setSenderPhone("")
      setReference("")
      router.refresh()
    } catch (error) {
      toast.error(error instanceof Error ? error.message : "Could not submit payment.")
    } finally {
      setBusy(false)
    }
  }

  async function cancelOrder() {
    setBusy(true)
    try {
      await cancelMyOrderAction(order.id, "customer_request", crypto.randomUUID())
      toast.success("Order cancelled.")
      router.refresh()
    } catch (error) {
      toast.error(error instanceof Error ? error.message : "Could not cancel order.")
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="border-t border-border pt-3 space-y-2">
      {canResubmit && (
        <div className="grid grid-cols-1 sm:grid-cols-3 gap-2">
          <select value={method} onChange={(event) => setMethod(event.target.value as typeof method)} className="rounded-md border border-border bg-background px-2 py-2 text-xs">
            <option value="bkash_manual">bKash</option>
            <option value="nagad_manual">Nagad</option>
          </select>
          <input value={senderPhone} onChange={(event) => setSenderPhone(event.target.value)} placeholder="Sender number" className="rounded-md border border-border bg-background px-2 py-2 text-xs" />
          <input value={reference} onChange={(event) => setReference(event.target.value)} placeholder="Transaction ID" className="rounded-md border border-border bg-background px-2 py-2 text-xs" />
          <Button type="button" size="sm" disabled={busy} onClick={resubmitPayment} className="sm:col-span-3">Resubmit payment</Button>
        </div>
      )}
      {canCancel && <Button type="button" variant="outline" size="sm" disabled={busy} onClick={cancelOrder}>Cancel pending order</Button>}
    </div>
  )
}

function AccountDashboard() {
  const router = useRouter()
  const [customer, setCustomer] = useState<CustomerUser | null>(null)
  const [orders, setOrders] = useState<Order[]>([])
  const [isLoading, setIsLoading] = useState(true)

  // Profile Edit fields state
  const [profileForm, setProfileForm] = useState({
    name: "",
    default_district: "",
    default_area: "",
    default_address: "",
  })
  const [isUpdating, setIsUpdating] = useState(false)

  useEffect(() => {
    async function initDashboard() {
      try {
        const auth = await checkCustomerAuth()
        if (auth.authenticated && auth.user) {
          setCustomer(auth.user)
          setProfileForm({
            name: auth.user.name || "",
            default_district: auth.user.default_district || "",
            default_area: auth.user.default_area || "",
            default_address: auth.user.default_address || "",
          })

          // Fetch past orders
          const ordersRes = await getMyOrdersAction(1, 50)
          setOrders(ordersRes.data || [])
        } else {
          router.push("/login?returnTo=%2Faccount")
        }
      } catch {
        router.push("/login?returnTo=%2Faccount")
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
    setIsUpdating(true)
    try {
      const updated = await updateCustomerProfileAction(profileForm)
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
        <Loader2Icon className="animate-spin text-muted-foreground h-10 w-10 mx-auto" />
        <p className="text-muted-foreground text-sm mt-4">
          Loading your account…
        </p>
      </div>
    )
  }

  return (
    <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8 py-10 flex-1 space-y-10">
      {/* Header Panel */}
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between border-b border-border pb-6 gap-4">
        <div>
          <h1 className="text-3xl font-bold tracking-[-0.025em] text-foreground">
            Your account
          </h1>
          <p className="text-muted-foreground text-sm mt-2">
            Manage your default shipping address, phone verification, and order history.
          </p>
        </div>

        <button
          onClick={handleLogout}
          className="inline-flex items-center space-x-2 self-start rounded-md border border-destructive/20 bg-destructive/5 px-4 py-2.5 text-sm font-semibold text-destructive transition-colors hover:bg-destructive/10 cursor-pointer"
        >
          <LogOut className="h-4 w-4" />
          <span>Log out</span>
        </button>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-12 gap-8 items-start">
        {/* Left Side: Profile Editing */}
        <form onSubmit={handleProfileSubmit} className="lg:col-span-5 space-y-6">
          <div className="p-6 rounded-xl border border-border bg-card space-y-4">
            <div className="flex items-center space-x-2 border-b border-border pb-3">
              <User className="h-5 w-5 text-muted-foreground" aria-hidden />
              <h2 className="text-base font-semibold text-foreground">
                Buyer profile
              </h2>
            </div>

            {/* Phone (Immutable) */}
            <div className="flex flex-col space-y-1.5">
              <label className={labelClass}>
                Verified phone number
              </label>
              <input
                type="text"
                disabled
                value={customer?.phone_normalized || ""}
                className="min-h-11 w-full rounded-md border border-border bg-muted px-3 font-mono text-sm text-muted-foreground cursor-not-allowed"
              />
            </div>

            {/* Name */}
            <div className="flex flex-col space-y-1.5">
              <label htmlFor="name" className={labelClass}>
                Full name
              </label>
              <input
                type="text"
                id="name"
                name="name"
                value={profileForm.name}
                onChange={handleInputChange}
                placeholder="Your name"
                className={inputClass}
              />
            </div>

            {/* Email */}
            <div className="flex flex-col space-y-1.5">
              <label htmlFor="email" className={labelClass}>
                Email address
              </label>
              <input
                type="email"
                id="email"
                name="email"
                value={customer?.email ?? ""}
                readOnly
                aria-describedby="account-email-help"
                className={inputClass}
              />
              <p id="account-email-help" className="text-xs text-muted-foreground">
                Account email cannot be changed here.
              </p>
            </div>

            {/* District & Area */}
            <div className="grid grid-cols-2 gap-3">
              <div className="flex flex-col space-y-1.5">
                <label htmlFor="default_district" className={labelClass}>
                  District
                </label>
                <input
                  type="text"
                  id="default_district"
                  name="default_district"
                  value={profileForm.default_district}
                  onChange={handleInputChange}
                  placeholder="Dhaka"
                  className={inputClass}
                />
              </div>

              <div className="flex flex-col space-y-1.5">
                <label htmlFor="default_area" className={labelClass}>
                  Area / Thana
                </label>
                <input
                  type="text"
                  id="default_area"
                  name="default_area"
                  value={profileForm.default_area}
                  onChange={handleInputChange}
                  placeholder="Mirpur"
                  className={inputClass}
                />
              </div>
            </div>

            {/* Address */}
            <div className="flex flex-col space-y-1.5">
              <label htmlFor="default_address" className={labelClass}>
                Default shipping address
              </label>
              <textarea
                id="default_address"
                name="default_address"
                rows={3}
                value={profileForm.default_address}
                onChange={handleInputChange}
                placeholder="Detailed shipping address"
                className={`${inputClass} resize-none py-2.5`}
              />
            </div>

            <Button
              type="submit"
              disabled={isUpdating}
              className="w-full bg-primary hover:bg-primary/90 text-primary-foreground font-semibold text-sm cursor-pointer mt-2"
            >
              {isUpdating && <Loader2Icon className="animate-spin" />}
              Save profile details
            </Button>
          </div>
        </form>

        {/* Right Side: Order History */}
        <div className="lg:col-span-7 space-y-6">
          <div className="p-6 rounded-xl border border-border bg-card space-y-4">
            <div className="flex items-center space-x-2 border-b border-border pb-3">
              <Package className="h-5 w-5 text-muted-foreground" aria-hidden />
              <h2 className="text-base font-semibold text-foreground">
                Purchase history
              </h2>
            </div>

            {orders.length === 0 ? (
              <div className="py-12 text-center space-y-4">
                <p className="text-sm text-muted-foreground">
                  No purchase history recorded yet.
                </p>
                <Link
                  href="/shop"
                  className="inline-flex min-h-11 items-center rounded-lg bg-primary px-5 text-sm font-semibold text-primary-foreground transition-colors hover:bg-primary/90"
                >
                  Start shopping ready stock
                </Link>
              </div>
            ) : (
              <div className="space-y-4 max-h-[500px] overflow-y-auto pr-1">
                {orders.map((order) => (
                  <div
                    key={order.id}
                    className="p-4 rounded-xl border border-border hover:border-foreground/20 transition-colors text-xs space-y-3"
                  >
                    <div className="flex justify-between items-center">
                      <div>
                        <span className="block text-xs font-semibold uppercase tracking-[0.02em] text-muted-foreground">
                          Order number
                        </span>
                        <span className="font-semibold text-foreground font-mono">{order.order_number}</span>
                      </div>
                      <span className="font-mono text-foreground font-bold text-sm">
                        {poishaToTaka(order.total).toLocaleString()} BDT
                      </span>
                    </div>

                    <div className="grid grid-cols-3 gap-2 border-t border-b border-border py-2 text-xs">
                      <div>
                        <span className="text-muted-foreground block mb-0.5">Order</span>
                        <span className="font-semibold text-foreground">
                          {orderStatusLabels[order.order_status] || order.order_status}
                        </span>
                      </div>
                      <div>
                        <span className="text-muted-foreground block mb-0.5">Payment</span>
                        <span className="font-semibold text-foreground">
                          {paymentStatusLabels[order.payment_status] || order.payment_status}
                        </span>
                      </div>
                      <div>
                        <span className="text-muted-foreground block mb-0.5">Delivery</span>
                        <span className="font-semibold text-foreground">
                          {deliveryStatusLabels[order.delivery_status] || order.delivery_status}
                        </span>
                      </div>
                    </div>

                    <div className="flex justify-between items-center text-xs text-muted-foreground">
                      <span>Placed on: {new Date(order.created_at).toLocaleDateString()}</span>
                      <span>
                        Type: {order.order_type === "ready_stock" ? "Ready Stock" : "Preorder"}
                      </span>
                    </div>
                    <Link
                      href={`/account/orders/${order.id}`}
                      className="inline-flex h-8 items-center rounded-md bg-primary px-3 text-xs font-semibold text-primary-foreground hover:bg-primary/90"
                    >
                      View order and documents
                    </Link>
                    <CustomerOrderActions order={order} />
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
      <div className="bg-background text-foreground min-h-screen flex flex-col font-sans antialiased">
        <Navbar />
        <AccountDashboard />
        <Footer />
        <CartDrawer />
      </div>
    </CartProvider>
  )
}
