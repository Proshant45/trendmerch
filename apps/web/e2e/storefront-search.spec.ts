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
  await expect(page.getByRole("heading", { name: "Results for “lifecycle”", exact: true })).toBeVisible()
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true)
})

test("mobile navigation traps focus, dismisses with Escape, and restores its trigger", async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 800 })
  await page.goto("/")
  const menu = page.getByRole("button", { name: "Open navigation" })
  await menu.click()
  await expect(page.getByRole("dialog", { name: "Navigation" })).toBeVisible()
  await expect(page.getByRole("button", { name: "Close navigation" })).toBeFocused()
  await page.keyboard.press("Escape")
  await expect(page.getByRole("dialog", { name: "Navigation" })).toBeHidden()
  await expect(menu).toBeFocused()
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true)
})

test("shop search submits a one-character query", async ({ page }) => {
  await page.goto("/shop")
  const search = page.getByRole("combobox", { name: "Search the catalogue" })
  await search.fill("a")
  await page.getByRole("button", { name: "Submit search" }).click()
  await expect(page).toHaveURL(/\/shop\?q=a$/)
})

test("catalogue suggestions can be dismissed and reopen after the query changes", async ({ page }) => {
  await page.goto("/shop")
  const search = page.getByRole("combobox", { name: "Search the catalogue" })
  await search.fill("life")
  await expect(page.getByText("Suggestions", { exact: true })).toBeVisible()
  await page.keyboard.press("Escape")
  await expect(page.getByText("Suggestions", { exact: true })).toBeHidden()
  await search.click()
  await expect(page.getByText("Suggestions", { exact: true })).toBeVisible()
  await page.keyboard.press("Escape")
  await search.fill("lifec")
  await expect(page.getByText("Suggestions", { exact: true })).toBeVisible()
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
