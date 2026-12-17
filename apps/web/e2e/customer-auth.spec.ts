import { expect, test } from "@playwright/test"

test("email login returns to a validated internal destination", async ({ page }) => {
  await page.goto("/login?returnTo=%2Fshop")
  await expect(page.getByRole("heading", { name: "Welcome Back" })).toBeVisible()
  await expect(page.getByRole("navigation", { name: "Primary navigation" })).toBeVisible()
  await expect(page.getByRole("contentinfo")).toBeVisible()
  const emailLink = page.getByRole("link", { name: /continue with email/i })
  if (await emailLink.count() > 0) {
    await emailLink.click()
  }
  await page.getByLabel("Email address", { exact: true }).fill("customer@example.com")
  await page.getByLabel("Password", { exact: true }).fill("password123")
  await page.getByRole("button", { name: "Sign in" }).click()
  await expect(page).toHaveURL(/\/shop$/)
  const session = (await page.context().cookies()).find((cookie) => cookie.name === "trendmerch_customer_token")
  expect(session?.httpOnly).toBe(true)
  expect(session?.expires).toBe(-1)
})

test("remember me creates a persistent customer cookie", async ({ page }) => {
  await page.goto("/login/email?returnTo=%2Fshop")
  await page.getByLabel("Email address", { exact: true }).fill("customer@example.com")
  await page.getByLabel("Password", { exact: true }).fill("password123")
  await page.getByLabel("Keep me signed in").check()
  await page.getByRole("button", { name: "Sign in" }).click()
  await expect(page).toHaveURL(/\/shop$/)
  const session = (await page.context().cookies()).find((cookie) => cookie.name === "trendmerch_customer_token")
  expect(session?.expires ?? 0).toBeGreaterThan(Date.now() / 1000 + 29 * 86400)
})

test("registration validates confirmation and verifies email", async ({ page }) => {
  await page.goto("/register?returnTo=%2Fshop")
  await expect(page.getByText("Use 8–72 bytes.")).toHaveCount(0)
  await page.getByLabel("Full name").fill("New Customer")
  await page.getByLabel("Email address", { exact: true }).fill("new@example.com")
  await page.getByLabel("Mobile number").fill("01712345678")
  await expect(page.getByLabel("Mobile number")).toHaveValue("1712345678")
  await page.getByLabel("Password", { exact: true }).fill("password123")
  await page.getByLabel("Confirm password", { exact: true }).fill("different123")
  await page.getByRole("button", { name: "Create account" }).click()
  await expect(page.getByText("Passwords do not match.")).toBeVisible()
  await page.getByLabel("Password", { exact: true }).fill("password123")
  await page.getByLabel("Confirm password", { exact: true }).fill("password123")
  await page.getByRole("button", { name: "Create account" }).click()
  await expect(page).toHaveURL(/\/register\/verify/)
  await page.getByLabel("Verification code").fill("000000")
  await page.getByRole("button", { name: "Verify and continue" }).click()
  await expect(page.getByLabel("Verification code")).toHaveValue("")
  await page.getByLabel("Verification code").fill("000000")
  await page.getByRole("button", { name: "Verify and continue" }).click()
  await expect(page.getByLabel("Verification code")).toHaveValue("")
  await page.getByLabel("Verification code").fill("123456")
  await page.getByRole("button", { name: "Verify and continue" }).click()
  await expect(page).toHaveURL(/\/shop$/)
})

test("phone login and recovery complete their sequential flows", async ({ page }) => {
  await page.goto("/login/phone?returnTo=%2Fshop")
  await page.getByLabel("Mobile number").fill("1712345678")
  await page.getByRole("button", { name: "Send verification code" }).click()
  await expect(page).toHaveURL(/step=verify/)
  await page.getByLabel("Verification code").fill("123456")
  await page.getByRole("button", { name: "Verify and continue" }).click()
  await expect(page).toHaveURL(/\/shop$/)

  await page.context().clearCookies()
  await page.goto("/forgot-password?returnTo=%2Fshop")
  await page.getByLabel("Email address", { exact: true }).fill("customer@example.com")
  await page.getByRole("button", { name: "Email me a reset code" }).click()
  await page.getByLabel("Verification code").fill("123456")
  await page.getByRole("button", { name: "Continue" }).click()
  await expect(page).toHaveURL(/\/forgot-password\/new-password/)
  await page.getByLabel("New password", { exact: true }).fill("new-password123")
  await page.getByLabel("Confirm new password", { exact: true }).fill("new-password123")
  await page.getByRole("button", { name: "Reset password and sign in" }).click()
  await expect(page).toHaveURL(/\/shop$/)
})

test("unsafe return paths fall back to account and mobile keyboard focus remains visible", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 })
  await page.goto("/login?returnTo=%2F%2Fevil.example")
  const emailLink = page.getByRole("link", { name: /continue with email/i })
  if (await emailLink.count() > 0) {
    await expect(emailLink).toHaveAttribute("href", /returnTo=%2Faccount/)
  } else {
    await expect(page.locator("input[name='returnTo']")).toHaveValue("/account")
  }
  await page.keyboard.press("Tab")
  await expect(page.getByRole("link", { name: "TrendMerch", exact: true }).first()).toBeFocused()
  await expect(page.locator("main")).toHaveCSS("overflow-x", "hidden")
})

test("guest checkout distinguishes empty bags, ready stock and preorders", async ({ page }) => {
  await page.goto("/checkout")
  await expect(page.getByText("Your shopping bag is empty")).toBeVisible()
  for (const type of ["ready_stock", "preorder"]) {
    await page.evaluate((type) => localStorage.setItem("trendmerch_cart", JSON.stringify([{
      id: "tee", productId: "tee", variantId: "default", dropId: "drop", type,
      quantity: 1, price: 550, image: "/icon.svg", name: "Test tee",
    }])), type)
    await page.reload()
    await expect(page.getByText("Guest Checkout", { exact: true })).toBeVisible()
    await expect(page.getByText(/an account is required before placing/)).toHaveCount(type === "preorder" ? 1 : 0)
  }
})
