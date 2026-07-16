import { expect, test, type Page } from "@playwright/test"

async function authenticate(page: Page) {
  await page.context().addCookies([{ name: "trendmerch_customer_token", value: "fixture-token", domain: "127.0.0.1", path: "/" }])
}

test("ready stock product completes manual-payment checkout", async ({ page }) => {
  await authenticate(page)
  await page.goto("/products/lifecycle-ready-tee")
  await expect(page.getByRole("heading", { name: "Lifecycle Ready Tee" })).toBeVisible()
  await page.getByRole("button", { name: "Add to cart" }).click()
  const quoteResponse = page.waitForResponse((response) => response.url().endsWith("/v1/checkout/ready-stock/quote") && response.ok())
  await page.goto("/checkout")
  await quoteResponse
  await expect(page.getByRole("heading", { name: "Order Summary" })).toBeVisible()
  await page.getByText("bKash / Nagad", { exact: true }).click()
  await page.getByLabel(/sender/i).fill("01712345678")
  await page.getByRole("textbox", { name: "Transaction ID (txID)" }).fill("READY12345")
  const checkoutRequest = page.waitForRequest((request) => request.url().endsWith("/v1/checkout/ready-stock"))
  await page.getByRole("button", { name: /place cash order/i }).click()
  await checkoutRequest
  await expect(page).toHaveURL(/\/checkout\/success\?order=order-ready/)
})

test("live drop product completes preorder payment submission", async ({ page }) => {
  await authenticate(page)
  await page.goto("/products/lifecycle-drop-tee?drop=lifecycle-drop")
  await expect(page.getByText(/Preorder open/)).toBeVisible()
  await page.getByRole("button", { name: "Add to cart" }).click()
  await page.goto("/checkout")
  await expect(page.getByText("Preorder Drop", { exact: true })).toBeVisible()
  await page.getByLabel(/sender/i).fill("01712345678")
  await page.getByRole("textbox", { name: "Transaction ID (txID)" }).fill("TXN123456")
  await page.getByRole("button", { name: /lock in preorder slot/i }).click()
  await expect(page).toHaveURL(/\/checkout\/success\?order=order-preorder/)
})

test("closed drop remains visible but cannot be purchased", async ({ page }) => {
  await page.goto("/products/lifecycle-drop-tee?drop=closed-drop")
  await expect(page.getByText(/drop is closed/i)).toBeVisible()
  await expect(page.getByRole("button", { name: "Add to cart" })).toBeDisabled()
})

test("sold-out ready stock cannot be added to cart", async ({ page }) => {
  await page.goto("/products/sold-out-tee")
  await expect(page.getByText(/option is currently unavailable/i)).toBeVisible()
  await expect(page.getByRole("button", { name: "Add to cart" })).toBeDisabled()
})

test("stale preorder cart is blocked before checkout", async ({ page }) => {
  await authenticate(page)
  await page.addInitScript(() => localStorage.setItem("trendmerch_cart", JSON.stringify([{ id: "lifecycle-drop-tee", name: "Old Drop Tee", price: 550, image: "/icon.svg", type: "preorder", quantity: 1 }])))
  await page.goto("/checkout")
  await expect(page.getByText(/cart is outdated/i)).toBeVisible()
  await expect(page.getByRole("button", { name: /lock in preorder slot/i })).toBeDisabled()
})

test("expired preorder quote is invalidated and requoted", async ({ page }) => {
  await authenticate(page)
  await page.addInitScript(() => localStorage.setItem("trendmerch_cart", JSON.stringify([{
    id: "lifecycle-drop-tee", productId: "product-drop", variantId: "variant-drop", dropId: "drop-live", dropSlug: "lifecycle-drop",
    name: "Lifecycle Drop Tee", price: 550, image: "/icon.svg", type: "preorder", paymentRule: "advance_required", requiredAdvance: 250, quantity: 1,
  }])))
  let quotes = 0
  await page.route("**/v1/checkout/preorder/quote", async (route) => {
    quotes += 1
    if (quotes > 1) {
      await route.fulfill({ status: 409, contentType: "application/json", body: JSON.stringify({ error: "The drop closed while your quote was open." }) })
      return
    }
    await route.fulfill({ status: 200, contentType: "application/json", body: JSON.stringify({
      items: [], subtotal: 55000, delivery_charge: 8000, discount: 0, coupon_discount: 0, coupon_shipping_discount: 0,
      rounding_adjustment: 0, total: 63000, required_advance: 25000, amount_due_now: 25000, payment_rule: "advance_required",
      drop_id: "drop-live", drop_code: "LIFE-001", drop_name: "Lifecycle Drop", drop_slug: "lifecycle-drop",
      closes_at: new Date(Date.now() + 60_000).toISOString(), expires_at: new Date(Date.now() + 250).toISOString(),
    }) })
  })
  await page.goto("/checkout")
  await expect(page.getByText(/drop closed while your quote/i)).toBeVisible()
  expect(quotes).toBeGreaterThan(1)
  await expect(page.getByRole("button", { name: /lock in preorder slot/i })).toBeDisabled()
})
