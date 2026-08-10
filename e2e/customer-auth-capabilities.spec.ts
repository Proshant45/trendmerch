import { expect, test } from "@playwright/test"

test("hides and blocks phone login when SMS OTP is disabled", async ({ page }) => {
  await page.goto("/login?returnTo=%2Fshop")
  await expect(page.getByRole("link", { name: "Continue with phone" })).toHaveCount(0)
  await expect(page.getByRole("link", { name: "Continue with email" })).toBeVisible()

  await page.goto("/login/phone?returnTo=%2Fshop")
  await expect(page).toHaveURL(/\/login\/email\?returnTo=%2Fshop/)
})
