import { fireEvent, render, screen, waitFor } from "@testing-library/react"
import { expect, it, vi } from "vitest"
import { FulfillmentOperations } from "@/features/orders/components/fulfillment-operations"
import { fulfillmentCapabilities, type Order } from "@/lib/domain/orders"
import type { ReturnRecord } from "@/lib/api/orders"

const actions = vi.hoisted(() => ({
  inspectReturnAction: vi.fn(),
  runOrderCommandAction: vi.fn(),
}))
vi.mock("@/features/orders/actions/orders-actions", () => actions)

const preorder = {
  id: "order", order_type: "preorder", order_status: "ready_to_ship", payment_plan: "advance_then_manual",
  payment_status: "advance_paid", amount_due: 30000, delivery_status: "ready_for_shipment",
} as Order

it("requires the remaining manual balance before preorder dispatch and offers delivery and retry", async () => {
  const view = render(<FulfillmentOperations order={preorder} />)
  expect(screen.queryByText("Confirm & reserve")).toBeNull()
  expect(screen.getByText("Record verified payment")).toBeDefined()
  expect(screen.getByText("Dispatch all").hasAttribute("disabled")).toBe(true)
  const paid = { ...preorder, amount_due: 0, payment_status: "paid" } as Order
  view.rerender(<FulfillmentOperations order={paid} />)
  actions.runOrderCommandAction.mockResolvedValue({ ok: true, message: "Dispatched" })
  fireEvent.click(screen.getByText("Dispatch all"))
  await waitFor(() => expect(actions.runOrderCommandAction).toHaveBeenCalledWith("order", "dispatch", ""))
  view.rerender(<FulfillmentOperations order={{ ...paid, order_status: "shipped", delivery_status: "shipped" }} />)
  expect(screen.getByText("Mark delivered").hasAttribute("disabled")).toBe(false)
  expect(screen.getByText("Record failed delivery")).toBeDefined()
  view.rerender(<FulfillmentOperations order={{ ...paid, order_status: "shipped", delivery_status: "delivery_failed" }} />)
  expect(screen.getByText("Retry delivery")).toBeDefined()
})

it("allows advance plus COD preorders to dispatch, collect and settle", () => {
  const cod = { ...preorder, payment_plan: "advance_then_cod" } as Order
  const view = render(<FulfillmentOperations order={cod} />)
  expect(screen.getByText("Dispatch all").hasAttribute("disabled")).toBe(false)
  expect(screen.queryByText("Record verified payment")).toBeNull()
  const delivered = { ...cod, order_status: "shipped", delivery_status: "delivered", payment_status: "cod_pending" } as Order
  view.rerender(<FulfillmentOperations order={delivered} />)
  expect(screen.getByText("Record COD collection")).toBeDefined()
  view.rerender(<FulfillmentOperations order={{ ...delivered, amount_due: 0, payment_status: "cod_payout_pending" }} />)
  expect(screen.getByText("Record courier payout")).toBeDefined()
})

const stock = { ...preorder, order_type: "ready_stock", order_status: "confirmed", delivery_status: "delivered", payment_plan: "cod_only" } as Order

it("only offers ready-stock cancellation before dispatch", () => {
  for (const delivery_status of ["shipped", "delivery_failed", "delivered", "returned"] as const) {
    expect(fulfillmentCapabilities({ ...stock, delivery_status }).canCancel).toBe(false)
  }
  expect(fulfillmentCapabilities({ ...stock, delivery_status: "delivery_failed" }).canReturn).toBe(true)
  expect(fulfillmentCapabilities({ ...stock, delivery_status: "ready_for_shipment" }).canCancel).toBe(true)
})

it("resumes the persisted return after reload and submits the visible disposition once", async () => {
  const record: ReturnRecord = {
    id: "request", order_id: "order", status: "requested",
    items: [{ id: "returned", order_item_id: "item", quantity: 1 }],
  }
  const inspected = { ...record, status: "inspected" }
  actions.inspectReturnAction.mockResolvedValue({ ok: true, result: inspected })
  const view = render(<FulfillmentOperations order={stock} returns={[record]} />)
  fireEvent.click(screen.getByText("Complete inspection"))
  await waitFor(() => expect(actions.inspectReturnAction).toHaveBeenCalledWith("request", {
    items: [{ return_item_id: "returned", disposition: "sellable" }],
  }))
  view.rerender(<FulfillmentOperations order={stock} returns={[inspected]} />)
  expect(screen.queryByText("Complete inspection")).toBeNull()
  expect(screen.getByLabelText("Replacement order ID")).toBeDefined()
  expect(actions.inspectReturnAction).toHaveBeenCalledTimes(1)
})
