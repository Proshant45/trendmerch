"use client"

import * as React from "react"
import { useRouter } from "next/navigation"
import { toast } from "sonner"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import {
  type OrderStatus,
  orderStatusLabels,
  type PaymentStatus,
  paymentStatusLabels,
  allowedOrderTransitions,
  allowedPaymentTransitions,
} from "@/lib/domain/orders"
import {
  updateOrderStatusAction,
  updateOrderPaymentStatusAction,
} from "../actions/orders-actions"
import { OrderStatusBadge, PaymentStatusBadge } from "@/components/admin/status-badge"

interface OrderStatusCardProps {
  orderId: string
  currentStatus: OrderStatus
}

export function OrderStatusCard({ orderId, currentStatus }: OrderStatusCardProps) {
  const router = useRouter()
  const [isPending, startTransition] = React.useTransition()
  const [selectedStatus, setSelectedStatus] = React.useState<OrderStatus | "">("")

  const allowed = allowedOrderTransitions[currentStatus] || []



  const handleUpdate = () => {
    if (!selectedStatus) return

    startTransition(async () => {
      const res = await updateOrderStatusAction(orderId, selectedStatus)
      if (res.ok) {
        toast.success(res.message)
        router.refresh()
      } else {
        toast.error(res.message)
      }
    })
  }

  return (
    <Card>
      <CardHeader className="pb-3">
        <CardTitle className="text-sm font-medium text-muted-foreground">
          Fulfillment Status
        </CardTitle>
      </CardHeader>
      <CardContent>
        <div className="flex flex-col gap-4">
          <div className="flex items-center justify-between">
            <span className="text-sm font-semibold">Current State:</span>
            <OrderStatusBadge status={currentStatus} />
          </div>

          {allowed.length > 0 ? (
            <div className="flex flex-col gap-2">
              <label htmlFor="next-order-status" className="text-xs font-semibold text-muted-foreground">
                Transition to:
              </label>
              <div className="flex gap-2">
                <select
                  id="next-order-status"
                  value={selectedStatus}
                  onChange={(e) => setSelectedStatus(e.target.value as OrderStatus)}
                  disabled={isPending}
                  className="flex h-9 w-full rounded-md border border-input bg-transparent px-3 py-1 text-sm shadow-sm transition-colors file:border-0 file:bg-transparent file:text-sm file:font-medium placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring disabled:cursor-not-allowed disabled:opacity-50"
                >
                  <option value="">Select status...</option>
                  {allowed.map((status) => (
                    <option key={status} value={status}>
                      {orderStatusLabels[status]}
                    </option>
                  ))}
                </select>
                <Button
                  onClick={handleUpdate}
                  disabled={!selectedStatus || isPending}
                  size="sm"
                >
                  {isPending ? "Updating..." : "Transition"}
                </Button>
              </div>
            </div>
          ) : (
            <p className="text-xs text-muted-foreground italic text-center">
              Fulfillment lifecycle is completed or cancelled. No further transitions allowed.
            </p>
          )}
        </div>
      </CardContent>
    </Card>
  )
}

interface OrderPaymentStatusCardProps {
  orderId: string
  currentStatus: PaymentStatus
}

export function OrderPaymentStatusCard({ orderId, currentStatus }: OrderPaymentStatusCardProps) {
  const router = useRouter()
  const [isPending, startTransition] = React.useTransition()
  const [selectedStatus, setSelectedStatus] = React.useState<PaymentStatus | "">("")

  const allowed = allowedPaymentTransitions[currentStatus] || []



  const handleUpdate = () => {
    if (!selectedStatus) return

    startTransition(async () => {
      const res = await updateOrderPaymentStatusAction(orderId, selectedStatus)
      if (res.ok) {
        toast.success(res.message)
        router.refresh()
      } else {
        toast.error(res.message)
      }
    })
  }

  return (
    <Card>
      <CardHeader className="pb-3">
        <CardTitle className="text-sm font-medium text-muted-foreground">
          Payment Status
        </CardTitle>
      </CardHeader>
      <CardContent>
        <div className="flex flex-col gap-4">
          <div className="flex items-center justify-between">
            <span className="text-sm font-semibold">Current State:</span>
            <PaymentStatusBadge status={currentStatus} />
          </div>

          {allowed.length > 0 ? (
            <div className="flex flex-col gap-2">
              <label htmlFor="next-payment-status" className="text-xs font-semibold text-muted-foreground">
                Transition to:
              </label>
              <div className="flex gap-2">
                <select
                  id="next-payment-status"
                  value={selectedStatus}
                  onChange={(e) => setSelectedStatus(e.target.value as PaymentStatus)}
                  disabled={isPending}
                  className="flex h-9 w-full rounded-md border border-input bg-transparent px-3 py-1 text-sm shadow-sm transition-colors file:border-0 file:bg-transparent file:text-sm file:font-medium placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring disabled:cursor-not-allowed disabled:opacity-50"
                >
                  <option value="">Select status...</option>
                  {allowed.map((status) => (
                    <option key={status} value={status}>
                      {paymentStatusLabels[status]}
                    </option>
                  ))}
                </select>
                <Button
                  onClick={handleUpdate}
                  disabled={!selectedStatus || isPending}
                  size="sm"
                >
                  {isPending ? "Updating..." : "Transition"}
                </Button>
              </div>
            </div>
          ) : (
            <p className="text-xs text-muted-foreground italic text-center">
              Payment lifecycle is finalized. No further transitions allowed.
            </p>
          )}
        </div>
      </CardContent>
    </Card>
  )
}
