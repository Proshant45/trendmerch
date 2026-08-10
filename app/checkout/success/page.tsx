import Link from "next/link"
import { notFound, redirect } from "next/navigation"
import { CheckCircle2Icon, Clock3Icon, FileTextIcon } from "lucide-react"

import { CartProvider } from "@/components/storefront/cart-context"
import CartDrawer from "@/components/storefront/cart-drawer"
import Footer from "@/components/storefront/footer"
import Navbar from "@/components/storefront/navbar"
import { DocumentList } from "@/features/documents/components/document-list"
import { ApiError } from "@/lib/api/client"
import { getMyOrder } from "@/lib/api/customer"
import { listCustomerOrderDocuments } from "@/lib/api/documents"
import { requireCustomerToken } from "@/lib/auth/customer-session"
import { formatBDT } from "@/lib/format/money"

type CheckoutSuccessProps = {
  searchParams: Promise<{ order?: string | string[] }>
}

export default async function CheckoutSuccessPage({
  searchParams,
}: CheckoutSuccessProps) {
  const query = await searchParams
  const orderID = Array.isArray(query.order) ? query.order[0] : query.order
  if (!orderID) redirect("/account")

  const token = await requireCustomerToken("/checkout")
  let data
  try {
    data = await Promise.all([
      getMyOrder(token, orderID),
      listCustomerOrderDocuments(token, orderID),
    ])
  } catch (error) {
    if (error instanceof ApiError && error.status === 404) notFound()
    throw error
  }
  const [order, documents] = data
  const isPreorder = order.order_type === "preorder"
  const verificationPending = order.payment_status === "pending_verification"

  return (
      <CartProvider>
        <div className="flex min-h-screen flex-col bg-background text-foreground">
          <Navbar />
          <CartDrawer />
          <main className="mx-auto w-full max-w-3xl flex-1 px-4 py-10 sm:px-6 sm:py-16">
            <header className="border-b pb-8">
              <div className="flex size-12 items-center justify-center rounded-full bg-success/10 text-success">
                <CheckCircle2Icon className="size-6" aria-hidden />
              </div>
              <p className="mt-6 font-mono text-xs text-muted-foreground">
                {order.order_number}
              </p>
              <h1 className="mt-2 text-3xl font-bold tracking-[-0.03em] text-balance sm:text-5xl">
                {isPreorder ? "Preorder received" : "Order received"}
              </h1>
              <p className="mt-4 max-w-2xl text-base leading-relaxed text-muted-foreground">
                {isPreorder
                  ? verificationPending
                    ? "Your payment details are awaiting verification. The preorder is not confirmed until the payment is verified."
                    : "Your required advance is due. The preorder is not confirmed until payment is verified."
                  : verificationPending
                    ? "Your payment details are awaiting verification. TrendMerch will also confirm stock before reserving your items."
                    : "TrendMerch will confirm stock and accept the order before reserving your items. No stock is reserved yet."}
              </p>
            </header>

            <section className="grid gap-4 border-b py-6 sm:grid-cols-3">
              <div>
                <p className="text-xs font-medium text-muted-foreground">Order total</p>
                <p className="mt-1 text-lg font-semibold tabular-nums">{formatBDT(order.total)}</p>
              </div>
              <div>
                <p className="text-xs font-medium text-muted-foreground">
                  {isPreorder ? "Advance due" : "Amount due"}
                </p>
                <p className="mt-1 text-lg font-semibold tabular-nums">
                  {formatBDT(isPreorder ? order.advance_required : order.amount_due)}
                </p>
              </div>
              <div>
                <p className="text-xs font-medium text-muted-foreground">Current state</p>
                <p className="mt-1 flex items-center gap-2 text-sm font-semibold">
                  <Clock3Icon className="size-4 text-muted-foreground" aria-hidden />
                  {verificationPending ? "Verification pending" : "Confirmation pending"}
                </p>
              </div>
            </section>

            <section aria-labelledby="checkout-documents" className="py-7">
              <div className="flex items-center gap-2">
                <FileTextIcon className="size-5 text-muted-foreground" aria-hidden />
                <h2 id="checkout-documents" className="text-lg font-semibold">
                  Financial documents
                </h2>
              </div>
              <p className="mt-2 max-w-2xl text-sm text-muted-foreground">
                {isPreorder
                  ? "Your invoice states the full preorder value and advance schedule. A receipt appears after payment verification."
                  : "Your invoice will appear after TrendMerch confirms this ready-stock order."}
              </p>
              <div className="mt-5">
                <DocumentList documents={documents} scope="customer" />
              </div>
            </section>

            <div className="flex flex-wrap gap-3 border-t pt-6">
              <Link
                href={`/account/orders/${order.id}`}
                className="inline-flex h-10 items-center rounded-md bg-primary px-4 text-sm font-semibold text-primary-foreground hover:bg-primary/90"
              >
                View order details
              </Link>
              <Link
                href="/shop"
                className="inline-flex h-10 items-center rounded-md border border-border px-4 text-sm font-semibold hover:bg-muted"
              >
                Continue shopping
              </Link>
            </div>
          </main>
          <Footer />
        </div>
      </CartProvider>
  )
}
