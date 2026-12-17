import { expect, test } from "@playwright/test"

test("login choices follow the SMS OTP capability", async ({ page }) => {
  await page.goto("/login?returnTo=%2Fshop")
  if (process.env.MOCK_SMS_OTP_ENABLED !== "false") {
    await expect(page.getByRole("link", { name: "Continue with phone" })).toBeVisible()
    await expect(page.getByRole("link", { name: "Continue with email" })).toBeVisible()
    return
  }
  await expect(page.getByRole("link", { name: "Continue with phone" })).toHaveCount(0)
  await expect(page.getByRole("link", { name: "Continue with email" })).toHaveCount(0)
  await expect(page.getByLabel("Email address", { exact: true })).toBeVisible()
  await expect(page.getByLabel("Password", { exact: true })).toBeVisible()
  await expect(page.getByRole("button", { name: "Sign in" })).toBeVisible()

  await page.goto("/login/phone?returnTo=%2Fshop")
  await expect(page).toHaveURL(/\/login\/email\?returnTo=%2Fshop/)
})
