import { expect, it, vi } from "vitest"
import { loadOrderDropProducts, updateOrderAction } from "@/features/orders/actions/orders-actions"

const api = vi.hoisted(() => ({
  listDropProducts: vi.fn(),
  updateOrder: vi.fn(),
  requireAdminToken: vi.fn(),
}))
vi.mock("@/lib/api/drops", () => api)
vi.mock("@/lib/api/orders", () => api)
vi.mock("@/lib/auth/session", () => api)
vi.mock("next/cache", () => ({ revalidatePath: vi.fn() }))

it("authorizes the drop lookup on the server and returns only the assortment", async () => {
  const id = crypto.randomUUID()
  const products = [{ product_id: "tee", variants: [] }]
  api.requireAdminToken.mockResolvedValueOnce("session").mockRejectedValueOnce(new Error("Sign in"))
  api.listDropProducts.mockResolvedValue(products)
  expect(await loadOrderDropProducts(id)).toEqual(products)
  expect(api.listDropProducts).toHaveBeenCalledWith("session", id)
  await expect(loadOrderDropProducts(id)).rejects.toThrow("Sign in")
  expect(api.listDropProducts).toHaveBeenCalledTimes(1)
})

it("keeps absent money fields out of a notes-only update", async () => {
  api.requireAdminToken.mockResolvedValue("session")
  const form = new FormData()
  form.set("notes_admin", "Call first")
  await updateOrderAction("order", {}, form)
  expect(api.updateOrder).toHaveBeenCalledOnce()
  const body = api.updateOrder.mock.calls[0][2]
  expect(JSON.parse(JSON.stringify(body))).toEqual({ notes_admin: "Call first" })
})
