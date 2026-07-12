import { PageHeader } from "@/components/admin/page-header"
import { CouponManager } from "@/features/orders/components/coupon-manager"
import { listCoupons } from "@/lib/api/orders"
import { requireAdminToken } from "@/lib/auth/session"

export default async function AdminCouponsPage() {
  const token = await requireAdminToken()
  const coupons = await listCoupons(token).catch(() => [])
  return <div className="space-y-6"><PageHeader title="Coupons" description="Manage one-code-per-order percentage, fixed, and free-shipping promotions." /><CouponManager coupons={coupons} /></div>
}
