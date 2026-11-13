import Link from "next/link"
import { notFound } from "next/navigation"
import { ArrowLeftIcon, MapPinIcon } from "lucide-react"

import { CartProvider } from "@/components/storefront/cart-context"
import CartDrawer from "@/components/storefront/cart-drawer"
import Footer from "@/components/storefront/footer"
import Navbar from "@/components/storefront/navbar"
import { StatusBadge } from "@/components/admin/status-badge"
import { CustomerOrderActions } from "@/features/documents/components/customer-order-actions"
import { DocumentList } from "@/features/documents/components/document-list"
import { getMyOrder, listMyPaymentAttempts, listMyProductionSubstitutions } from "@/lib/api/customer"
import { listCustomerOrderDocuments } from "@/lib/api/documents"
import { ApiError } from "@/lib/api/client"
import { requireCustomerToken } from "@/lib/auth/customer-session"
import {
  deliveryStatusLabels,
  orderStatusLabels,
  orderTypeLabels,
  paymentStatusLabels,
} from "@/lib/domain/orders"
import { formatDateTime } from "@/lib/format/date"
import { formatBDT } from "@/lib/format/money"

type CustomerOrderPageProps = { params: Promise<{ id: string }> }

export default async function CustomerOrderPage({ params }: CustomerOrderPageProps) {
  const { id } = await params
  const token = await requireCustomerToken(`/account/orders/${id}`)
  let data
  try {
    data = await Promise.all([
      getMyOrder(token, id),
      listCustomerOrderDocuments(token, id),
      listMyPaymentAttempts(token, id),
      listMyProductionSubstitutions(token, id),
    ])
  } catch (error) {
    if (error instanceof ApiError && error.status === 404) notFound()
    throw error
  }
  const [order, documents, paymentAttempts, substitutions] = data
  const advanceStillDue = ["unpaid", "pending_verification", "rejected"].includes(
    order.payment_status,
  )
  const dueNow =
    order.order_type === "preorder" &&
    order.advance_required > 0 &&
    advanceStillDue
      ? order.advance_required
      : order.amount_due

  return (
      <CartProvider>
        <div className="flex min-h-screen flex-col bg-background text-foreground">
          <Navbar />
          <CartDrawer />
          <main className="mx-auto w-full max-w-5xl flex-1 px-4 py-8 sm:px-6 sm:py-12">
            <Link
              href="/account"
              className="inline-flex items-center gap-2 text-sm font-medium text-muted-foreground hover:text-foreground"
            >
              <ArrowLeftIcon className="size-4" aria-hidden />
              Back to account
            </Link>

            <header className="mt-6 border-b pb-6">
              <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
                <div>
                  <p className="font-mono text-xs text-muted-foreground">
                    {order.order_number}
                  </p>
                  <h1 className="mt-2 text-3xl font-bold tracking-[-0.03em] text-balance sm:text-4xl">
                    {orderTypeLabels[order.order_type]} order
                  </h1>
                  <p className="mt-2 text-sm text-muted-foreground">
                    Placed {formatDateTime(order.created_at)}
                  </p>
                </div>
                <p className="text-2xl font-semibold tabular-nums">
                  {formatBDT(order.total)}
                </p>
              </div>
            </header>

            <section aria-label="Order statuses" className="flex flex-wrap gap-2 py-5">
              <StatusBadge label={orderStatusLabels[order.order_status]} tone="gray" />
              <StatusBadge
                label={paymentStatusLabels[order.payment_status]}
                tone={order.amount_due === 0 ? "green" : "amber"}
              />
              <StatusBadge label={deliveryStatusLabels[order.delivery_status]} tone="gray" />
            </section>

            <div className="grid items-start gap-8 lg:grid-cols-[minmax(0,1fr)_19rem]">
              <div className="grid gap-8">
                <section aria-labelledby="items-heading">
                  <div className="flex items-end justify-between border-b pb-3">
                    <h2 id="items-heading" className="text-lg font-semibold">Items</h2>
                    <span className="text-sm text-muted-foreground">
                      {order.items.reduce((total, item) => total + item.quantity, 0)} units
                    </span>
                  </div>
                  <ul className="divide-y">
                    {order.items.map((item, index) => (
                      <li key={`${item.product_name}-${index}`} className="flex justify-between gap-5 py-4">
                        <div>
                          <p className="font-medium">{item.product_name}</p>
                          <p className="mt-1 text-sm text-muted-foreground">
                            {item.variant_label || "Standard"} · {item.quantity} × {formatBDT(item.unit_price)}
                          </p>
                        </div>
                        <p className="shrink-0 font-semibold tabular-nums">{formatBDT(item.line_total)}</p>
                      </li>
                    ))}
                  </ul>
                </section>

                <section aria-labelledby="documents-heading">
                  <div className="border-b pb-3">
                    <h2 id="documents-heading" className="text-lg font-semibold">Documents</h2>
                    <p className="mt-1 text-sm text-muted-foreground">
                      Invoices state what is due. Receipts appear only after payment verification.
                    </p>
                  </div>
                  <div className="pt-4">
                    <DocumentList documents={documents} scope="customer" />
                  </div>
                </section>

                <CustomerOrderActions order={order} paymentAttempts={paymentAttempts} substitutions={substitutions} />
              </div>

              <aside className="grid gap-5 lg:sticky lg:top-24">
                <section className="rounded-xl bg-muted/45 p-4">
                  <p className="text-xs font-semibold text-muted-foreground">Due now</p>
                  <p className="mt-1 text-2xl font-semibold tabular-nums">{formatBDT(dueNow)}</p>
                  {order.order_type === "preorder" ? (
                    <p className="mt-2 text-xs leading-relaxed text-muted-foreground">
                      The invoice shows the full commitment and payment schedule.
                    </p>
                  ) : null}
                </section>
                <section className="rounded-xl border border-border p-4">
                  <div className="flex items-center gap-2">
                    <MapPinIcon className="size-4 text-muted-foreground" aria-hidden />
                    <h2 className="font-semibold">Delivery address</h2>
                  </div>
                  <p className="mt-3 text-sm leading-relaxed text-muted-foreground">
                    {order.delivery_address}
                    {order.area ? `, ${order.area}` : ""}
                    {order.district ? `, ${order.district}` : ""}
                  </p>
                </section>
              </aside>
            </div>
          </main>
          <Footer />
        </div>
      </CartProvider>
  )
}
