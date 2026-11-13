import { PageHeader } from "@/components/admin/page-header"
import { PaymentAttemptQueue } from "@/features/orders/components/payment-attempt-queue"
import { listPendingPaymentAttempts } from "@/lib/api/orders"
import { requireAdminToken } from "@/lib/auth/session"

export default async function AdminPaymentsPage() {
  const token = await requireAdminToken()
  const attempts = await listPendingPaymentAttempts(token).catch(() => [])

  return (
    <div className="space-y-6">
      <PageHeader title="Payments" description="Verify manual bKash and Nagad payment attempts before confirming stock orders." />
      <PaymentAttemptQueue attempts={attempts} />
    </div>
  )
}
