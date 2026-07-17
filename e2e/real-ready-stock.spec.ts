import { expect, test } from "@playwright/test"

const apiBase = process.env.REAL_E2E_API_BASE_URL?.replace(/\/+$/, "")
const customerToken = process.env.REAL_E2E_CUSTOMER_TOKEN
const adminToken = process.env.REAL_E2E_ADMIN_TOKEN
const productSlug = process.env.REAL_E2E_PRODUCT_SLUG
const variantId = process.env.REAL_E2E_VARIANT_ID

test.beforeAll(() => {
  const missing = Object.entries({
    REAL_E2E_API_BASE_URL: apiBase,
    REAL_E2E_CUSTOMER_TOKEN: customerToken,
    REAL_E2E_ADMIN_TOKEN: adminToken,
    REAL_E2E_PRODUCT_SLUG: productSlug,
    REAL_E2E_VARIANT_ID: variantId,
  }).filter(([, value]) => !value).map(([key]) => key)
  if (missing.length) throw new Error(`Missing real E2E configuration: ${missing.join(", ")}`)
})

test("real ready-stock checkout confirms and reserves inventory", async ({ page, request }) => {
  await page.context().addCookies([{
    name: "trendmerch_customer_token",
    value: customerToken!,
    domain: "127.0.0.1",
    path: "/",
    httpOnly: true,
    sameSite: "Lax",
  }])

  const inventoryBefore = await request.get(`${apiBase}/v1/admin/inventory/variants?search=${encodeURIComponent(variantId!)}`, {
    headers: { Authorization: `Bearer ${adminToken}` },
  })
  expect(inventoryBefore.ok()).toBeTruthy()
  const beforeBody = await inventoryBefore.json()
  const before = beforeBody.data.find((row: { variant_id: string }) => row.variant_id === variantId)
  expect(before).toBeTruthy()
  expect(before.available_quantity).toBeGreaterThan(0)

  await page.goto(`/products/${encodeURIComponent(productSlug!)}`)
  await expect(page.getByRole("button", { name: "Add to cart" })).toBeEnabled()
  await page.getByRole("button", { name: "Add to cart" }).click()
  await page.goto("/checkout")
  await expect(page.getByRole("heading", { name: "Order Summary" })).toBeVisible()

  await page.getByRole("button", { name: /place cash order/i }).click()
  await expect(page).toHaveURL(/\/checkout\/success\?order=/)
  const orderId = new URL(page.url()).searchParams.get("order")
  expect(orderId).toBeTruthy()

  const confirmation = await request.post(`${apiBase}/v1/admin/orders/${orderId}/confirm`, {
    headers: {
      Authorization: `Bearer ${adminToken}`,
      "Idempotency-Key": crypto.randomUUID(),
    },
  })
  expect(confirmation.ok(), await confirmation.text()).toBeTruthy()
  expect((await confirmation.json()).order_status).toBe("confirmed")

  const inventoryAfter = await request.get(`${apiBase}/v1/admin/inventory/variants?search=${encodeURIComponent(variantId!)}`, {
    headers: { Authorization: `Bearer ${adminToken}` },
  })
  expect(inventoryAfter.ok()).toBeTruthy()
  const afterBody = await inventoryAfter.json()
  const after = afterBody.data.find((row: { variant_id: string }) => row.variant_id === variantId)
  expect(after.on_hand_quantity).toBe(before.on_hand_quantity)
  expect(after.reserved_quantity).toBe(before.reserved_quantity + 1)
  expect(after.available_quantity).toBe(before.available_quantity - 1)
})
