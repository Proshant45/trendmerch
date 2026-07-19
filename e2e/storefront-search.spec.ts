import { expect, test } from "@playwright/test"

test("navbar search offers keyboard-accessible product suggestions", async ({ page }) => {
  await page.goto("/")
  await page.getByRole("button", { name: "Search", exact: true }).click()
  const search = page.getByRole("combobox", { name: "Search the catalogue" })
  await expect(search).toBeFocused()
  await search.fill("lifecycle")
  await expect(page.getByText("Lifecycle Ready Tee", { exact: true })).toBeVisible()
  await page.keyboard.press("ArrowDown")
  await page.keyboard.press("Enter")
  await expect(page).toHaveURL(/\/products\/lifecycle-ready-tee$/)
})

test("shop search remains visible on a mobile viewport", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 })
  await page.goto("/shop")
  const search = page.getByRole("combobox", { name: "Search the catalogue" })
  await expect(search).toBeVisible()
  await search.fill("lifecycle")
  await page.getByRole("button", { name: "Submit search" }).click()
  await expect(page).toHaveURL(/\/shop\?q=lifecycle/)
  await expect(page.getByRole("heading", { name: "Results for “lifecycle”" })).toBeVisible()
})

test("shop search submits a one-character query", async ({ page }) => {
  await page.goto("/shop")
  const search = page.getByRole("combobox", { name: "Search the catalogue" })
  await search.fill("a")
  await page.getByRole("button", { name: "Submit search" }).click()
  await expect(page).toHaveURL(/\/shop\?q=a$/)
})

test("shop search records the matching result count when submitted immediately", async ({ page }) => {
  await page.goto("/shop")
  const eventRequest = page.waitForRequest((request) => request.url().includes("/search/events") && request.method() === "POST")
  await page.getByRole("combobox", { name: "Search the catalogue" }).fill("lifecycle")
  await page.getByRole("button", { name: "Submit search" }).click()
  await expect((await eventRequest).postDataJSON()).toMatchObject({
    event_type: "submitted",
    query: "lifecycle",
    result_count: 1,
  })
})
