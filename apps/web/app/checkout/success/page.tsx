import Link from "next/link"
import { notFound, redirect } from "next/navigation"
import {
  CheckCircle2Icon,
  Clock3Icon,
  FileTextIcon,
  MapPinIcon,
  PackageIcon,
  CreditCardIcon,
  ArrowRightIcon,
  ShoppingBagIcon,
} from "lucide-react"

import { CartProvider } from "@/components/storefront/cart-context"
import CartDrawer from "@/components/storefront/cart-drawer"
import Footer from "@/components/storefront/footer"
import Navbar from "@/components/storefront/navbar"
import { DocumentList } from "@/features/documents/components/document-list"
import { ApiError } from "@/lib/api/client"
import { getMyOrder, getGuestOrderDetails, type CustomerOrderDetail } from "@/lib/api/customer"
import { listCustomerOrderDocuments } from "@/lib/api/documents"
import { getCustomerToken, getAuthFlowCookie } from "@/lib/auth/customer-session"
import { customerAmountDueNow } from "@/lib/domain/orders"
import { formatBDT } from "@/lib/format/money"

type CheckoutSuccessProps = {
  searchParams: Promise<{ order?: string | string[] }>
}

function getPaymentMethodLabel(method?: string, plan?: string) {
  if (method === "cod" || plan === "cod_only") return "Cash on Delivery (COD)"
  if (method === "bkash") return "bKash Manual Payment"
  if (method === "nagad") return "Nagad Manual Payment"
  if (method === "rocket") return "Rocket Manual Payment"
  if (method === "bank_transfer") return "Bank Transfer"
  if (plan === "full_prepaid") return "Full Prepayment"
  if (plan === "split_deposit") return "Split Advance Deposit"
  return method ? method.toUpperCase() : "Standard Payment"
}

function getDeliveryZoneLabel(zone?: string) {
  if (zone === "inside_dhaka") return "Inside Dhaka"
  if (zone === "outside_dhaka") return "Outside Dhaka"
  return zone || "Standard Delivery"
}

export default async function CheckoutSuccessPage({
  searchParams,
}: CheckoutSuccessProps) {
  const query = await searchParams
  const orderID = Array.isArray(query.order) ? query.order[0] : query.order
  if (!orderID) redirect("/shop")
  if (!/^[a-zA-Z0-9-]+$/.test(orderID)) notFound()

  const customerToken = await getCustomerToken()
  const viewToken = customerToken ? null : await getAuthFlowCookie(`tm_guest_${orderID}`)
  let order: CustomerOrderDetail | null = null
  let missing = !customerToken && !viewToken
  try {
    if (customerToken) order = await getMyOrder(customerToken, orderID)
    else if (viewToken) order = await getGuestOrderDetails(orderID, viewToken)
  } catch (error) {
    missing = error instanceof ApiError && [401, 403, 404].includes(error.status)
  }
  if (!order) {
    return (
      <main className="mx-auto max-w-lg space-y-4 px-5 py-20">
        <h1 className="text-2xl font-semibold">
          {missing ? "Order details unavailable" : "We couldn’t load your order"}
        </h1>
        <p>{missing
          ? "Check your order reference or sign in to the account used at checkout."
          : "Retry loading this confirmation or use order tracking. You don’t need to place another order."}</p>
        <div className="flex gap-5 underline">
          {!missing && <a href={`/checkout/success?order=${orderID}`}>Try again</a>}
          <Link href="/track-order">Track an order</Link>
          <Link href="/account">My account</Link>
        </div>
      </main>
    )
  }
  const documents = customerToken
    ? await listCustomerOrderDocuments(customerToken, orderID).catch(() => [])
    : []

  const isPreorder = order.order_type === "preorder"
  const cancelled = order.order_status === "cancelled"
  const verificationPending = !cancelled && order.payment_status === "pending_verification"
  const isGuest = !customerToken
  const pending = order.order_status === "pending_confirmation"
  const cod = order.payment_plan === "cod_only"
  const needsPayment = pending && ["unpaid", "rejected"].includes(order.payment_status) && !cod
  const payable = customerAmountDueNow(order)

  return (
    <CartProvider>
      <div className="flex min-h-screen flex-col bg-slate-50/50 text-foreground dark:bg-background">
        <Navbar />
        <CartDrawer />
        
        <main className="mx-auto w-full max-w-4xl flex-1 px-4 py-8 sm:px-6 sm:py-12">
          {/* Header Banner */}
          <div className="rounded-2xl border border-border/80 bg-background p-6 shadow-xs sm:p-8">
            <div className="flex flex-col items-start gap-4 sm:flex-row sm:items-center sm:justify-between">
              <div className="flex items-center gap-3.5">
                <div className="flex size-12 shrink-0 items-center justify-center rounded-xl bg-emerald-500/10 text-emerald-600 dark:bg-emerald-500/20 dark:text-emerald-400">
                  <CheckCircle2Icon className="size-7" aria-hidden />
                </div>
                <div>
                  <span className="inline-flex items-center gap-1.5 rounded-md bg-muted px-2.5 py-0.5 font-mono text-xs font-medium text-muted-foreground">
                    Order #{order.order_number}
                  </span>
                  <h1 className="mt-1 text-2xl font-bold tracking-tight sm:text-3xl">
                    {pending ? (isPreorder ? "Preorder Received" : "Order Placed Successfully!") : "Order details"}
                  </h1>
                </div>
              </div>
              
              <div className="inline-flex items-center gap-2 rounded-full border border-amber-500/20 bg-amber-500/10 px-3.5 py-1 text-xs font-semibold text-amber-700 dark:text-amber-300">
                <Clock3Icon className="size-3.5" aria-hidden />
                {verificationPending ? "Payment Verification Pending" : order.order_status.replaceAll("_", " ")}
              </div>
            </div>

            <p className="mt-4 text-sm leading-relaxed text-muted-foreground sm:text-base">
              {verificationPending ? "Your payment details are awaiting verification."
                : cancelled ? "This order was cancelled. No payment is due."
                : !pending ? `Payment status — ${order.payment_status.replaceAll("_", " ")}.`
                : needsPayment ? "Please check the payment instructions for this order."
                : cod ? "We will confirm stock before dispatch. Pay the courier upon delivery."
                : "Your payment has been recorded. Your order is awaiting confirmation."}
            </p>

            {/* Quick Metrics Bar */}
            <div className="mt-6 grid grid-cols-2 gap-3 border-t border-border/60 pt-6 sm:grid-cols-4 sm:gap-4">
              <div className="rounded-lg bg-muted/40 p-3.5">
                <p className="text-xs font-medium text-muted-foreground">Grand Total</p>
                <p className="mt-1 text-base font-bold text-foreground tabular-nums sm:text-lg">
                  {formatBDT(order.total)}
                </p>
              </div>
              <div className="rounded-lg bg-muted/40 p-3.5">
                <p className="text-xs font-medium text-muted-foreground">
                  {isPreorder && needsPayment ? "Advance Required" : "Amount Due"}
                </p>
                <p className="mt-1 text-base font-bold text-foreground tabular-nums sm:text-lg">
                  {formatBDT(payable)}
                </p>
              </div>
              <div className="rounded-lg bg-muted/40 p-3.5">
                <p className="text-xs font-medium text-muted-foreground">Payment Method</p>
                <p className="mt-1 truncate text-xs font-semibold text-foreground sm:text-sm">
                  {getPaymentMethodLabel(order.primary_payment_method, order.payment_plan)}
                </p>
              </div>
              <div className="rounded-lg bg-muted/40 p-3.5">
                <p className="text-xs font-medium text-muted-foreground">Delivery Zone</p>
                <p className="mt-1 truncate text-xs font-semibold text-foreground sm:text-sm">
                  {order.district ? `${order.district} (${order.delivery_zone === 'inside_dhaka' ? 'Inside' : 'Outside'})` : getDeliveryZoneLabel(order.delivery_zone)}
                </p>
              </div>
            </div>
          </div>

          {/* Guest Account Creation Card */}
          {isGuest && (
            <section className="my-6 overflow-hidden rounded-2xl border border-primary/20 bg-gradient-to-br from-primary/5 via-primary/10 to-primary/5 p-6 shadow-xs sm:p-7">
              <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
                <div className="space-y-1.5 max-w-xl">
                  <h2 className="text-sm font-semibold text-foreground">
                    Create an account to track this order seamlessly
                  </h2>
                  <p className="text-xs leading-relaxed text-muted-foreground">
                    Save your delivery address for one-click checkout next time, track live Pathao courier status, and download invoices anytime. Any guest orders placed with your phone number will be linked automatically.
                  </p>
                </div>
                <div className="flex shrink-0 items-center gap-2.5 pt-1 sm:pt-0">
                  <Link
                    href="/register"
                    className="inline-flex h-9 items-center justify-center rounded-lg bg-primary px-4 text-xs font-semibold text-primary-foreground shadow-xs hover:bg-primary/90 transition-all"
                  >
                    Create Free Account
                  </Link>
                  <Link
                    href={`/track-order?order=${encodeURIComponent(order.order_number)}`}
                    className="inline-flex h-9 items-center justify-center rounded-lg border border-border bg-background px-3.5 text-xs font-medium text-foreground hover:bg-muted transition-all"
                  >
                    Track Progress &rarr;
                  </Link>
                </div>
              </div>
            </section>
          )}

          {/* Order Details Grid: Items & Shipping Summary */}
          <div className="mt-6 grid gap-6 lg:grid-cols-3">
            {/* Ordered Items List (2 cols) */}
            <div className="space-y-4 lg:col-span-2">
              <div className="rounded-2xl border border-border/80 bg-background p-6 shadow-xs">
                <div className="flex items-center gap-2 border-b border-border/60 pb-4">
                  <ShoppingBagIcon className="size-4 text-muted-foreground" aria-hidden />
                  <h2 className="text-base font-semibold">
                    Ordered Items ({order.items?.length || 0})
                  </h2>
                </div>

                <div className="divide-y divide-border/60">
                  {order.items && order.items.length > 0 ? (
                    order.items.map((item, index) => (
                      <div key={index} className="flex items-start justify-between gap-4 py-4 first:pt-4 last:pb-0">
                        <div className="flex items-start gap-3.5">
                          <div className="flex size-10 shrink-0 items-center justify-center rounded-lg bg-muted text-muted-foreground">
                            <PackageIcon className="size-5" />
                          </div>
                          <div>
                            <p className="text-sm font-semibold text-foreground leading-snug">
                              {item.product_name}
                            </p>
                            <div className="mt-1 flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
                              {item.variant_label && (
                                <span className="inline-flex items-center rounded-md bg-muted px-2 py-0.5 font-medium">
                                  {item.variant_label}
                                </span>
                              )}
                              {item.size && !item.variant_label?.includes(item.size) && (
                                <span className="inline-flex items-center rounded-md bg-muted px-2 py-0.5 font-medium">
                                  Size: {item.size}
                                </span>
                              )}
                              <span>Qty: {item.quantity}</span>
                              <span>&times; {formatBDT(item.unit_price)}</span>
                            </div>
                          </div>
                        </div>

                        <p className="text-sm font-semibold text-foreground tabular-nums">
                          {formatBDT(item.line_total)}
                        </p>
                      </div>
                    ))
                  ) : (
                    <p className="py-6 text-center text-xs text-muted-foreground">
                      No items available in order receipt snapshot.
                    </p>
                  )}
                </div>
              </div>

              {/* Delivery & Contact Information */}
              <div className="rounded-2xl border border-border/80 bg-background p-6 shadow-xs">
                <div className="flex items-center gap-2 border-b border-border/60 pb-4">
                  <MapPinIcon className="size-4 text-muted-foreground" aria-hidden />
                  <h2 className="text-base font-semibold">Delivery Information</h2>
                </div>

                <div className="mt-4 grid gap-4 sm:grid-cols-2 text-xs">
                  {!isGuest && <div>
                    <span className="font-medium text-muted-foreground">Delivery Address:</span>
                    <p className="mt-1 font-medium text-foreground text-sm leading-relaxed">
                      {order.delivery_address || "Address provided at checkout"}
                    </p>
                  </div>}
                  <div>
                    <span className="font-medium text-muted-foreground">District / Zone:</span>
                    <p className="mt-1 font-medium text-foreground text-sm">
                      {order.district ? `${order.district} • ` : ""}{getDeliveryZoneLabel(order.delivery_zone)}
                    </p>
                  </div>
                </div>
              </div>
            </div>

            {/* Financial Summary & Actions (1 col) */}
            <div className="space-y-6">
              <div className="rounded-2xl border border-border/80 bg-background p-6 shadow-xs">
                <div className="flex items-center gap-2 border-b border-border/60 pb-4">
                  <CreditCardIcon className="size-4 text-muted-foreground" aria-hidden />
                  <h2 className="text-base font-semibold">Price Breakdown</h2>
                </div>

                <div className="mt-4 space-y-2.5 text-xs">
                  <div className="flex justify-between text-muted-foreground">
                    <span>Subtotal</span>
                    <span className="font-medium text-foreground tabular-nums">{formatBDT(order.subtotal)}</span>
                  </div>
                  <div className="flex justify-between text-muted-foreground">
                    <span>Delivery Charge</span>
                    <span className="font-medium text-foreground tabular-nums">{formatBDT(order.delivery_charge)}</span>
                  </div>
                  {order.discount > 0 && (
                    <div className="flex justify-between text-emerald-600 dark:text-emerald-400">
                      <span>Discount</span>
                      <span className="font-medium tabular-nums">-{formatBDT(order.discount)}</span>
                    </div>
                  )}
                  {order.coupon_discount > 0 && (
                    <div className="flex justify-between text-emerald-600 dark:text-emerald-400">
                      <span>Coupon ({order.coupon_code || 'Promo'})</span>
                      <span className="font-medium tabular-nums">-{formatBDT(order.coupon_discount)}</span>
                    </div>
                  )}

                  {order.coupon_shipping_discount > 0 && (
                    <div className="flex justify-between text-success">
                      <span>Shipping discount</span><span>−{formatBDT(order.coupon_shipping_discount)}</span>
                    </div>
                  )}
                  {order.rounding_adjustment !== 0 && (
                    <div className="flex justify-between">
                      <span>Rounding</span><span>৳{(order.rounding_adjustment / 100).toFixed(2)}</span>
                    </div>
                  )}
                  <div className="border-t border-border/60 pt-3 flex justify-between text-sm font-bold text-foreground">
                    <span>Total Amount</span>
                    <span className="tabular-nums">{formatBDT(order.total)}</span>
                  </div>

                  <div className="rounded-lg bg-muted/50 p-3 mt-3">
                    <div className="flex justify-between text-xs font-semibold text-foreground">
                      <span>{isPreorder && needsPayment ? "Advance Required" : "Amount to Pay"}</span>
                      <span className="tabular-nums font-bold text-primary">
                        {formatBDT(payable)}
                      </span>
                    </div>
                    <p className="mt-1 text-xs text-muted-foreground">
                      {cod && payable > 0
                        ? "Payable in cash when the delivery courier arrives."
                        : order.payment_status.replaceAll("_", " ")}
                    </p>
                  </div>
                </div>
              </div>

              {/* Financial Documents Section (only shown when documents exist) */}
              {documents && documents.length > 0 && (
                <div className="rounded-2xl border border-border/80 bg-background p-6 shadow-xs">
                  <div className="flex items-center gap-2 border-b border-border/60 pb-3">
                    <FileTextIcon className="size-4 text-muted-foreground" aria-hidden />
                    <h3 className="text-sm font-semibold">Official Documents</h3>
                  </div>
                  <p className="mt-2 text-xs leading-relaxed text-muted-foreground">
                    {isPreorder
                      ? "Invoices state the full preorder value. Official receipts are issued once payments are verified."
                      : "Official tax invoices become available after TrendMerch accepts and confirms the order."}
                  </p>
                  <div className="mt-3">
                    <DocumentList documents={documents} scope="customer" />
                  </div>
                </div>
              )}

              {/* Action Buttons */}
              <div className="flex flex-col gap-2.5">
                {customerToken ? (
                  <Link
                    href={`/account/orders/${order.id}`}
                    className="inline-flex h-10 w-full items-center justify-center gap-2 rounded-xl bg-primary px-4 text-xs font-semibold text-primary-foreground shadow-xs hover:bg-primary/90 transition-colors"
                  >
                    <span>View In Account Dashboard</span>
                    <ArrowRightIcon className="size-3.5" />
                  </Link>
                ) : (
                  <Link
                    href={`/track-order?order=${encodeURIComponent(order.order_number)}`}
                    className="inline-flex h-10 w-full items-center justify-center gap-2 rounded-xl bg-primary px-4 text-xs font-semibold text-primary-foreground shadow-xs hover:bg-primary/90 transition-colors"
                  >
                    <span>Track Order Live</span>
                    <ArrowRightIcon className="size-3.5" />
                  </Link>
                )}
                <Link
                  href="/shop"
                  className="inline-flex h-10 w-full items-center justify-center rounded-xl border border-border bg-background px-4 text-xs font-semibold text-foreground hover:bg-muted transition-colors"
                >
                  Continue Shopping
                </Link>
              </div>
            </div>
          </div>
        </main>
        <Footer />
      </div>
    </CartProvider>
  )
}
