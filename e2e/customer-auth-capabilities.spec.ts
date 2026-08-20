import { expect, test } from "@playwright/test"

test("shows email login form directly when SMS OTP is disabled", async ({ page }) => {
  await page.goto("/login?returnTo=%2Fshop")
  await expect(page.getByRole("link", { name: "Continue with phone" })).toHaveCount(0)
  await expect(page.getByRole("link", { name: "Continue with email" })).toHaveCount(0)
  await expect(page.getByLabel("Email address", { exact: true })).toBeVisible()
  await expect(page.getByLabel("Password", { exact: true })).toBeVisible()
  await expect(page.getByRole("button", { name: "Sign in" })).toBeVisible()

  await page.goto("/login/phone?returnTo=%2Fshop")
  await expect(page).toHaveURL(/\/login\/email\?returnTo=%2Fshop/)
})
