import { fireEvent, render, screen, waitFor } from "@testing-library/react"
import { expect, it, vi } from "vitest"
import { customerAmountDueNow } from "@/lib/domain/orders"
import { CustomerOrderActions } from "@/features/documents/components/customer-order-actions"
import { cancelCustomerOrderAction } from "@/features/documents/actions/customer-order-actions"
import type { CustomerOrderDetail, CustomerPaymentAttempt } from "@/lib/api/customer"

const api = vi.hoisted(() => ({ getMyOrder: vi.fn(), submitPaymentAttempt: vi.fn(), cancelMyOrder: vi.fn() }))
vi.mock("@/lib/api/customer", () => api)
vi.mock("@/lib/auth/customer-session", () => ({ requireCustomerToken: async () => "customer" }))
vi.mock("next/cache", () => ({ revalidatePath: vi.fn() }))

const order = {
  id: crypto.randomUUID(), order_type: "preorder", order_status: "pending_confirmation",
  payment_plan: "advance_then_cod", advance_required: 25000, amount_due: 63000, payment_status: "rejected",
} as CustomerOrderDetail

it("submits the rejected attempt ID and the advance during the correction window", async () => {
  api.getMyOrder.mockResolvedValue(order)
  const attempt = { id: crypto.randomUUID(), status: "rejected", correction_deadline: new Date(Date.now() + 60000).toISOString() } as CustomerPaymentAttempt
  render(<CustomerOrderActions order={order} paymentAttempts={[attempt]} />)
  fireEvent.change(screen.getByLabelText("Sender number"), { target: { value: "01712345678" } })
  fireEvent.change(screen.getByLabelText("Transaction ID"), { target: { value: "REFERENCE" } })
  fireEvent.click(screen.getByText("Submit payment for verification"))
  await waitFor(() => expect(api.submitPaymentAttempt).toHaveBeenCalledWith("customer", order.id,
    expect.objectContaining({ amount: 25000, replaces_attempt_id: attempt.id }), expect.any(String)))
})

it("does not ask for another transfer while verification is pending", () => {
  expect(customerAmountDueNow(order)).toBe(25000)
  expect(customerAmountDueNow({ ...order, payment_status: "pending_verification" })).toBe(0)
  expect(customerAmountDueNow({ ...order, order_status: "cancelled" })).toBe(0)
})

it("distinguishes deferred and completed cancellation and hides repeat requests", async () => {
  const pending = { ...order, cancellation_pending: true }
  api.cancelMyOrder.mockResolvedValueOnce(pending).mockResolvedValueOnce({ order_status: "cancelled" })
  const result = await cancelCustomerOrderAction(order.id)
  expect(result.message).toMatch(/Awaiting payment verification/)
  render(<CustomerOrderActions order={pending} />)
  expect(screen.getByRole("status").textContent).toBe(result.message)
  expect(screen.queryByRole("button")).toBeNull()
  expect((await cancelCustomerOrderAction(order.id)).message).toBe("Order cancelled.")
})
