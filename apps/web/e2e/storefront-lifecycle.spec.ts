import { expect, test, type Page } from "@playwright/test"

async function authenticate(page: Page) {
  await page.context().addCookies([{ name: "trendmerch_customer_token", value: "fixture-token", domain: "127.0.0.1", path: "/" }])
}

test("ready stock product completes manual-payment checkout", async ({ page }) => {
  await authenticate(page)
  await page.goto("/products/lifecycle-ready-tee")
  await expect(page.getByRole("heading", { name: "Lifecycle Ready Tee" })).toBeVisible()
  await page.getByRole("button", { name: "Add to cart" }).click()
  await page.goto("/checkout")
  await expect(page.getByRole("heading", { name: "Order Summary" })).toBeVisible()
  await expect(page.getByRole("heading", { name: "Checkout", level: 1 })).toBeVisible()
  await expect(page.getByRole("radio", { name: /Inside Dhaka/ })).toBeChecked()
  const manualPayment = page.getByRole("radio", { name: /bKash \/ Nagad/ })
  await manualPayment.focus()
  await page.keyboard.press("Space")
  await expect(manualPayment).toBeChecked()
  await page.getByLabel(/sender/i).fill("01712345678")
  await page.getByRole("textbox", { name: "Transaction ID (txID)" }).fill("READY12345")
  const submit = page.getByRole("button", { name: /submit payment for verification/i })
  await expect(submit).toBeEnabled()
  await submit.click()
  await expect(page).toHaveURL(/\/checkout\/success\?order=order-ready/, { timeout: 20000 })
  await expect(page.getByText("Payment Verification Pending", { exact: true })).toBeVisible()
})

test("cart drawer behaves as a modal and restores focus when dismissed", async ({ page }) => {
  await page.goto("/products/lifecycle-ready-tee")
  const cartButton = page.getByRole("button", { name: "Cart", exact: true })
  await cartButton.click()
  await expect(page.getByRole("dialog", { name: "Your cart" })).toBeVisible()
  await page.keyboard.press("Escape")
  await expect(page.getByRole("dialog", { name: "Your cart" })).toBeHidden()
  await expect(cartButton).toBeFocused()
})

test("checkout focuses inline errors for district and email validation", async ({ page }) => {
  await authenticate(page)
  await page.goto("/products/lifecycle-ready-tee")
  await page.getByRole("button", { name: "Add to cart" }).click()
  await page.goto("/checkout")

  const outsideDhaka = page.getByRole("radio", { name: /Outside Dhaka/ })
  await outsideDhaka.focus()
  await page.keyboard.press("Space")
  const submit = page.getByRole("button", { name: /place cash order/i })
  await submit.click()
  const error = page.locator('#checkout-form [role="alert"]')
  await expect(error).toHaveText(/destination district/i)
  await expect(error).toBeFocused()

  await page.getByLabel("District / City").fill("Gazipur")
  await page.getByLabel("Email Address (Optional)").fill("not-an-email")
  await submit.click()
  await expect(error).toHaveText(/valid email address/i)
  await expect(error).toBeFocused()
})

test("live drop product completes preorder payment submission", async ({ page }) => {
  await authenticate(page)
  await page.goto("/products/lifecycle-drop-tee?drop=lifecycle-drop")
  await expect(page.getByText(/Preorder open/)).toBeVisible()
  await page.getByRole("button", { name: "Add to cart" }).click()
  await page.goto("/checkout")
  await expect(page.getByText("Preorder Drop", { exact: true })).toBeVisible()
  await page.locator("#phone").fill("01812345678")
  await page.getByLabel(/sender/i).fill("01712345678")
  await page.getByRole("textbox", { name: "Transaction ID (txID)" }).fill("TXN123456")
  await page.getByRole("button", { name: /lock in preorder slot/i }).click()
  await expect(page).toHaveURL(/\/checkout\/success\?order=order-preorder/, { timeout: 20000 })
  await expect(page.getByText("Payment Verification Pending", { exact: true })).toBeVisible()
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
    id: "lifecycle-drop-tee", productId: "product-drop", variantId: "variant-drop", dropId: "drop-expiring", dropSlug: "lifecycle-drop",
    name: "Lifecycle Drop Tee", price: 550, image: "/icon.svg", type: "preorder", paymentRule: "advance_required", requiredAdvance: 250, quantity: 1,
  }])))
  await page.goto("/checkout")
  await expect(page.getByText(/drop closed while your quote/i)).toBeVisible()
  await expect(page.getByRole("button", { name: /lock in preorder slot/i })).toBeDisabled()
})

test("confirmation reports lookup errors, actual payment status, coupon and delivery rate", async ({ page }) => {
  for (const id of ["missing", "unavailable", "paid", "cancelled"]) {
    await page.context().addCookies([{ name: `tm_guest_${id}`, value: "guest-fixture", httpOnly: true, domain: "127.0.0.1", path: "/" }])
    await page.goto(`/checkout/success?order=${id}`)
    await expect(page.getByText("Order Placed Successfully!")).toHaveCount(0)
    if (id === "missing" || id === "unavailable") {
      await expect(page.getByRole("heading", { name: id === "missing" ? "Order details unavailable" : "We couldn’t load your order" })).toBeVisible()
      await expect(page.getByText("Grand Total")).toHaveCount(0)
      continue
    }
    await expect(page.getByText("Outside Dhaka", { exact: true }).first()).toBeVisible()
    await expect(page.getByText("৳130", { exact: true })).toBeVisible()
    await expect(page.getByText("Coupon (SAVE)")).toBeVisible()
    await expect(page.getByText("-৳100")).toHaveCount(1)
    await expect(page.getByText("৳580", { exact: true }).first()).toBeVisible()
    await expect(page.getByText(id === "paid" ? "Payment status — paid." : "cancelled", { exact: true })).toBeVisible()
    await expect(page.getByText("Amount to Pay").locator("..")).toContainText("৳0")
    await expect(page.getByText(/Payable in cash/)).toHaveCount(0)
  }
  await authenticate(page)
  await page.goto("/checkout/success?order=paid")
  await expect(page.getByText("Order details unavailable")).toBeVisible()
  await page.goto("/terms")
  await expect(page.getByText(/Outside Dhaka: 130 BDT/)).toBeVisible()
})
