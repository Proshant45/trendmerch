"use client"

import React, { useState, useEffect, useTransition, Suspense } from "react"
import Link from "next/link"
import { useSearchParams } from "next/navigation"
import {
  Search,
  Package,
  Truck,
  CheckCircle2,
  Clock,
  MapPin,
  Phone,
  AlertCircle,
  ArrowRight,
  CreditCard,
  Loader2,
} from "lucide-react"

import { CartProvider } from "@/components/storefront/cart-context"
import CartDrawer from "@/components/storefront/cart-drawer"
import Footer from "@/components/storefront/footer"
import Navbar from "@/components/storefront/navbar"
import { trackOrderPublicAction } from "@/features/customer/actions/customer-api"
import type { PublicOrderTrackingResponse } from "@/lib/api/customer"
import { formatBDT } from "@/lib/format/money"
import { isValidBangladeshiPhone } from "@/lib/format/phone"

function TrackOrderContent() {
  const searchParams = useSearchParams()
  const initialOrder = searchParams.get("order") || ""
  const initialPhone = searchParams.get("phone") || ""

  const [orderNumber, setOrderNumber] = useState(initialOrder)
  const [phone, setPhone] = useState(initialPhone)
  const [error, setError] = useState("")
  const [trackingData, setTrackingData] = useState<PublicOrderTrackingResponse | null>(null)
  const [isPending, startTransition] = useTransition()

  const handleTrack = (e?: React.FormEvent) => {
    if (e) e.preventDefault()
    setError("")

    const cleanOrder = orderNumber.trim()
    const cleanPhone = phone.trim()

    if (!cleanOrder) {
      setError("Please enter your Order Number (e.g. TM-ORD-2026-0001).")
      return
    }

    if (!cleanPhone) {
      setError("Please enter the mobile number used when placing the order.")
      return
    }

    if (!isValidBangladeshiPhone(cleanPhone)) {
      setError("Enter a valid 11-digit Bangladeshi mobile number, such as 01712345678.")
      return
    }

    startTransition(async () => {
      try {
        const result = await trackOrderPublicAction(cleanOrder, cleanPhone)
        setTrackingData(result)
      } catch (err) {
        setTrackingData(null)
        setError(
          err instanceof Error
            ? err.message
            : "No order found matching these details. Please double-check your order number and phone number.",
        )
      }
    })
  }

  // Auto-search if both order and phone were present in URL query params
  useEffect(() => {
    if (initialOrder && initialPhone) {
      // eslint-disable-next-line react-hooks/set-state-in-effect
      handleTrack()
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  return (
    <main className="mx-auto w-full max-w-4xl flex-1 px-4 py-10 sm:px-6 sm:py-16">
      {/* Header */}
      <div className="text-center max-w-xl mx-auto space-y-3">
        <div className="inline-flex size-12 items-center justify-center rounded-full bg-primary/10 text-primary mb-2">
          <Truck className="size-6" aria-hidden />
        </div>
        <h1 className="text-3xl font-bold tracking-tight text-foreground sm:text-4xl">
          Track Your Order
        </h1>
        <p className="text-sm text-muted-foreground leading-relaxed">
          Enter your Order Number and Mobile Number to check real-time order status, payment verification, and delivery tracking.
        </p>
      </div>

      {/* Lookup Form */}
      <div className="mt-8 mx-auto max-w-xl">
        <form
          onSubmit={handleTrack}
          className="rounded-2xl border border-border bg-card p-6 shadow-xs space-y-4"
        >
          {error && (
            <div
              role="alert"
              className="flex items-start gap-2.5 rounded-lg border border-destructive/30 bg-destructive/5 p-3 text-xs font-medium text-destructive"
            >
              <AlertCircle className="size-4 shrink-0 mt-0.5" />
              <span>{error}</span>
            </div>
          )}

          <div className="space-y-1.5">
            <label
              htmlFor="track-order-number"
              className="text-xs font-semibold uppercase tracking-[0.02em] text-muted-foreground block"
            >
              Order Number
            </label>
            <div className="relative">
              <input
                id="track-order-number"
                type="text"
                required
                value={orderNumber}
                onChange={(e) => setOrderNumber(e.target.value)}
                placeholder="TM-ORD-2026-0001"
                className="min-h-11 w-full rounded-md border border-border bg-background px-3 text-sm text-foreground placeholder:text-muted-foreground focus:border-brand-accent-ink focus:outline-none focus:ring-1 focus:ring-brand-accent-ink transition-colors font-mono uppercase"
              />
            </div>
          </div>

          <div className="space-y-1.5">
            <label
              htmlFor="track-phone"
              className="text-xs font-semibold uppercase tracking-[0.02em] text-muted-foreground block"
            >
              Mobile Number
            </label>
            <div className="relative">
              <input
                id="track-phone"
                type="tel"
                required
                value={phone}
                onChange={(e) => setPhone(e.target.value)}
                placeholder="017XXXXXXXX"
                className="min-h-11 w-full rounded-md border border-border bg-background px-3 text-sm text-foreground placeholder:text-muted-foreground focus:border-brand-accent-ink focus:outline-none focus:ring-1 focus:ring-brand-accent-ink transition-colors"
              />
            </div>
          </div>

          <button
            type="submit"
            disabled={isPending}
            className="w-full min-h-11 rounded-lg bg-primary text-primary-foreground font-semibold text-sm hover:bg-primary/90 transition-colors flex items-center justify-center gap-2 cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed mt-2"
          >
            {isPending ? (
              <>
                <Loader2 className="size-4 animate-spin" />
                <span>Checking status…</span>
              </>
            ) : (
              <>
                <Search className="size-4" />
                <span>Track Order</span>
              </>
            )}
          </button>
        </form>
      </div>

      {/* Tracking Result Card */}
      {trackingData && (
        <div className="mt-10 space-y-6 animate-in fade-in duration-300">
          {/* Order Header Summary Card */}
          <div className="rounded-2xl border border-border bg-card p-6 shadow-xs space-y-6">
            <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 border-b border-border pb-5">
              <div>
                <span className="font-mono text-xs text-muted-foreground block">
                  Order Number
                </span>
                <span className="text-xl font-bold font-mono text-foreground mt-0.5 block">
                  {trackingData.order_number}
                </span>
                <span className="text-xs text-muted-foreground mt-1 block">
                  Placed on {new Date(trackingData.created_at).toLocaleDateString("en-US", { dateStyle: "medium" })}
                </span>
              </div>
              <div className="flex flex-wrap items-center gap-2">
                <span
                  className={`inline-flex items-center gap-1.5 px-3 py-1 rounded-full text-xs font-semibold capitalize ${
                    trackingData.order_status === "delivered" || trackingData.order_status === "completed"
                      ? "bg-success/10 text-success"
                      : trackingData.order_status === "cancelled"
                      ? "bg-destructive/10 text-destructive"
                      : "bg-primary/10 text-primary"
                  }`}
                >
                  <span className="size-1.5 rounded-full bg-current" />
                  {trackingData.order_status.replace(/_/g, " ")}
                </span>
                <span className="inline-flex items-center px-2.5 py-1 rounded-full text-xs font-medium border border-border bg-muted text-muted-foreground capitalize">
                  {trackingData.order_type.replace(/_/g, " ")}
                </span>
              </div>
            </div>

            {/* Timeline Progress */}
            {trackingData.timeline && trackingData.timeline.length > 0 ? (
              <div className="space-y-4">
                <h2 className="text-sm font-semibold text-foreground">
                  Order Timeline
                </h2>
                <div className="grid grid-cols-1 sm:grid-cols-4 gap-3">
                  {trackingData.timeline.map((step, idx) => (
                    <div
                      key={step.status || idx}
                      className={`relative rounded-xl border p-3.5 space-y-1.5 transition-colors ${
                        step.completed
                          ? "border-success/30 bg-success/5"
                          : step.current
                          ? "border-primary bg-primary/5 ring-1 ring-primary/20"
                          : "border-border bg-muted/40 opacity-70"
                      }`}
                    >
                      <div className="flex items-center gap-2">
                        {step.completed ? (
                          <CheckCircle2 className="size-4 text-success shrink-0" />
                        ) : step.current ? (
                          <Clock className="size-4 text-primary shrink-0 animate-pulse" />
                        ) : (
                          <div className="size-4 rounded-full border border-muted-foreground/40 shrink-0" />
                        )}
                        <span className="text-xs font-semibold text-foreground truncate">
                          {step.label}
                        </span>
                      </div>
                      <p className="text-xs text-muted-foreground leading-tight">
                        {step.description}
                      </p>
                      {step.timestamp && (
                        <span className="text-xs text-muted-foreground font-mono block pt-1">
                          {new Date(step.timestamp).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" })}
                        </span>
                      )}
                    </div>
                  ))}
                </div>
              </div>
            ) : null}

            {/* Details Grid */}
            <div className="grid grid-cols-1 md:grid-cols-2 gap-6 pt-2">
              {/* Delivery Info */}
              <div className="rounded-xl border border-border bg-muted/30 p-4 space-y-3">
                <div className="flex items-center gap-2 text-xs font-semibold uppercase tracking-wider text-muted-foreground">
                  <MapPin className="size-4 text-brand-accent-ink" />
                  <span>Delivery Destination</span>
                </div>
                <div className="text-xs space-y-1 text-foreground leading-relaxed">
                  {trackingData.customer_name && (
                    <p className="font-semibold">{trackingData.customer_name}</p>
                  )}
                  {trackingData.customer_phone_masked && (
                    <p className="font-mono text-muted-foreground flex items-center gap-1.5">
                      <Phone className="size-3" />
                      {trackingData.customer_phone_masked}
                    </p>
                  )}
                  <p className="text-muted-foreground">{trackingData.delivery_address}</p>
                  <p className="font-medium text-foreground">
                    {trackingData.district ? `${trackingData.district}, ` : ""}
                    {trackingData.delivery_zone === "inside_dhaka" ? "Inside Dhaka" : "Outside Dhaka"}
                  </p>
                </div>
              </div>

              {/* Payment & Financial Info */}
              <div className="rounded-xl border border-border bg-muted/30 p-4 space-y-3">
                <div className="flex items-center gap-2 text-xs font-semibold uppercase tracking-wider text-muted-foreground">
                  <CreditCard className="size-4 text-brand-accent-ink" />
                  <span>Payment Status</span>
                </div>
                <div className="text-xs space-y-2 text-foreground">
                  <div className="flex justify-between items-center">
                    <span className="text-muted-foreground">Payment Plan</span>
                    <span className="font-semibold capitalize">
                      {trackingData.payment_plan.replace(/_/g, " ")}
                    </span>
                  </div>
                  <div className="flex justify-between items-center">
                    <span className="text-muted-foreground">Payment Status</span>
                    <span
                      className={`font-semibold capitalize px-2 py-0.5 rounded text-xs ${
                        trackingData.payment_status === "paid" || trackingData.payment_status === "cod_received"
                          ? "bg-success/10 text-success"
                          : "bg-amber-500/10 text-amber-700 dark:text-amber-300"
                      }`}
                    >
                      {trackingData.payment_status.replace(/_/g, " ")}
                    </span>
                  </div>
                  <div className="flex justify-between items-center pt-1 border-t border-border">
                    <span className="text-muted-foreground">Order Total</span>
                    <span className="font-mono font-bold text-foreground">
                      {formatBDT(trackingData.total)}
                    </span>
                  </div>
                  {trackingData.amount_due > 0 && (
                    <div className="flex justify-between items-center text-amber-700 dark:text-amber-300">
                      <span>Amount Due</span>
                      <span className="font-mono font-bold">
                        {formatBDT(trackingData.amount_due)}
                      </span>
                    </div>
                  )}
                </div>
              </div>
            </div>

            {/* Items List */}
            {trackingData.items && trackingData.items.length > 0 && (
              <div className="space-y-3 pt-2">
                <div className="flex items-center gap-2 text-xs font-semibold uppercase tracking-wider text-muted-foreground">
                  <Package className="size-4 text-brand-accent-ink" />
                  <span>Purchased Items ({trackingData.items.length})</span>
                </div>
                <div className="divide-y divide-border border border-border rounded-xl bg-background overflow-hidden">
                  {trackingData.items.map((item, i) => (
                    <div key={i} className="p-3.5 flex items-center justify-between text-xs gap-3">
                      <div>
                        <p className="font-semibold text-foreground">{item.product_name}</p>
                        {item.variant_label && (
                          <p className="text-muted-foreground font-mono text-xs mt-0.5">
                            {item.variant_label} &times; {item.quantity}
                          </p>
                        )}
                      </div>
                      <span className="font-mono font-semibold text-foreground shrink-0">
                        {formatBDT(item.line_total)}
                      </span>
                    </div>
                  ))}
                </div>
              </div>
            )}
          </div>

          {/* Account conversion recommendation */}
          <div className="rounded-xl border border-primary/20 bg-primary/5 p-5 flex flex-col sm:flex-row sm:items-center justify-between gap-4">
            <div className="space-y-1">
              <h3 className="text-sm font-semibold text-foreground">
                Want automatic order tracking in one dashboard?
              </h3>
              <p className="text-xs text-muted-foreground leading-relaxed">
                Create a free customer account with your phone number to see all your orders and invoices in one place.
              </p>
            </div>
            <Link
              href="/register"
              className="inline-flex min-h-9 items-center justify-center rounded-md bg-primary px-4 text-xs font-semibold text-primary-foreground hover:bg-primary/90 transition-colors shrink-0"
            >
              Create Free Account &rarr;
            </Link>
          </div>
        </div>
      )}

      {/* Support / Contact note */}
      <div className="mt-12 text-center text-xs text-muted-foreground space-y-2">
        <p>
          Need to change your delivery address or have questions regarding your order?
        </p>
        <Link
          href="/contact"
          className="font-semibold text-brand-accent-ink hover:underline inline-flex items-center gap-1"
        >
          <span>Contact TrendMerch Customer Support</span>
          <ArrowRight className="size-3" />
        </Link>
      </div>
    </main>
  )
}

export default function TrackOrderPage() {
  return (
    <CartProvider>
      <div className="flex min-h-screen flex-col bg-background text-foreground">
        <Navbar />
        <CartDrawer />
        <Suspense
          fallback={
            <div className="mx-auto max-w-xl text-center py-20 px-4">
              <Loader2 className="animate-spin text-muted-foreground size-8 mx-auto" />
              <p className="text-muted-foreground text-sm mt-3">Loading order tracking…</p>
            </div>
          }
        >
          <TrackOrderContent />
        </Suspense>
        <Footer />
      </div>
    </CartProvider>
  )
}
