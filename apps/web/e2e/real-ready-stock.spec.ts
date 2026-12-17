import { expect, test, type APIRequestContext } from "@playwright/test"

const apiBase = process.env.REAL_E2E_API_BASE_URL?.replace(/\/+$/, "")
const customerToken = process.env.REAL_E2E_CUSTOMER_TOKEN
const adminToken = process.env.REAL_E2E_ADMIN_TOKEN
const productSlug = process.env.REAL_E2E_PRODUCT_SLUG
const variantId = process.env.REAL_E2E_VARIANT_ID
const adminHeaders = () => ({ Authorization: `Bearer ${adminToken}`, "Idempotency-Key": crypto.randomUUID() })
const customerHeaders = () => ({ Authorization: `Bearer ${customerToken}`, "Idempotency-Key": crypto.randomUUID() })

test.beforeAll(() => {
  const missing = Object.entries({ REAL_E2E_API_BASE_URL: apiBase, REAL_E2E_CUSTOMER_TOKEN: customerToken, REAL_E2E_ADMIN_TOKEN: adminToken, REAL_E2E_PRODUCT_SLUG: productSlug, REAL_E2E_VARIANT_ID: variantId }).filter(([, value]) => !value).map(([key]) => key)
  if (missing.length) throw new Error(`Missing real E2E configuration: ${missing.join(", ")}`)
})

async function inventory(request: APIRequestContext) {
  const response = await request.get(`${apiBase}/v1/admin/inventory/variants?search=E2E-TEE`, { headers: adminHeaders() })
  expect(response.ok(), await response.text()).toBeTruthy()
  const body = await response.json()
  return body.data.find((row: { variant_id: string }) => row.variant_id === variantId)
}

async function reconcile(request: APIRequestContext) {
  const response = await request.get(`${apiBase}/v1/admin/inventory/reconciliation`, { headers: adminHeaders() })
  expect(response.ok(), await response.text()).toBeTruthy()
  expect((await response.json()).discrepancies).toEqual([])
}

async function createOrder(request: APIRequestContext) {
  const response = await request.post(`${apiBase}/v1/checkout/ready-stock`, {
    headers: customerHeaders(),
    data: { customer_name: "E2E Customer", customer_phone_raw: "01700000000", customer_email: "e2e-customer@example.test", billing_name: "E2E Customer", billing_address: "E2E Test Address", delivery_address: "E2E Test Address", district: "Dhaka", area: "Dhanmondi", delivery_zone: "inside_dhaka", source_platform: "e2e", items: [{ variant_id: variantId, quantity: 1 }] },
  })
  expect(response.status(), await response.text()).toBe(201)
  return (await response.json()).order_id as string
}

async function command(request: APIRequestContext, orderId: string, action: "confirm" | "cancel" | "dispatch", key = crypto.randomUUID()) {
  return request.post(`${apiBase}/v1/admin/orders/${orderId}/${action}`, { headers: { Authorization: `Bearer ${adminToken}`, "Idempotency-Key": key }, data: action === "cancel" ? { reason: "E2E lifecycle proof" } : undefined })
}

test("browser checkout, quote, COD submission and confirmation reserve real stock twice", async ({ page, request }) => {
  await page.context().addCookies([{ name: "trendmerch_customer_token", value: customerToken!, domain: "127.0.0.1", path: "/", httpOnly: true, sameSite: "Lax" }])
  for (let attempt = 0; attempt < 2; attempt++) {
    const before = await inventory(request)
    await page.goto(`/products/${encodeURIComponent(productSlug!)}`)
    await expect(page.getByRole("button", { name: "Add to cart" })).toBeEnabled()
    await page.getByRole("button", { name: "Add to cart" }).click()
    await page.goto("/checkout")
    await expect(page.getByRole("heading", { name: "Order Summary" })).toBeVisible()
    const savedName = `E2E Updated Customer ${attempt}`
    const savedAddress = `E2E Updated Address ${attempt}`
    await page.locator("#name").fill(savedName)
    await page.locator("#address").fill(savedAddress)
    await page.getByRole("button", { name: /place cash order/i }).click()
    await expect(page).toHaveURL(/\/checkout\/success\?order=/, { timeout: 20000 })
    await expect(page.getByRole("heading", { name: "Order Placed Successfully!" })).toBeVisible()
    const orderId = new URL(page.url()).searchParams.get("order")!
    await expect.poll(async () => {
      const profile = await request.get(`${apiBase}/v1/customer/me`, { headers: customerHeaders() })
      expect(profile.ok()).toBeTruthy()
      const body = await profile.json()
      return { name: body.name, address: body.default_address, email: body.email }
    }).toEqual({ name: savedName, address: savedAddress, email: "e2e-customer@example.test" })
    expect((await command(request, orderId, "confirm")).ok()).toBeTruthy()
    const reserved = await inventory(request)
    expect(reserved.on_hand_quantity).toBe(before.on_hand_quantity)
    expect(reserved.reserved_quantity).toBe(before.reserved_quantity + 1)
    expect((await command(request, orderId, "cancel")).ok()).toBeTruthy()
    expect((await inventory(request)).reserved_quantity).toBe(before.reserved_quantity)
    await reconcile(request)
  }
})

test("guest confirmation uses an HTTP-only order credential and survives reload", async ({ page, request }) => {
  await page.goto(`/products/${encodeURIComponent(productSlug!)}`)
  await page.getByRole("button", { name: "Add to cart" }).click()
  await page.goto("/checkout")
  await page.locator("#name").fill("Guest Shopper")
  await page.locator("#phone").fill("01711223344")
  await page.locator("#address").fill("Guest Test Address")
  await page.getByRole("button", { name: /place cash order/i }).click()
  await expect(page).toHaveURL(/\/checkout\/success\?order=/, { timeout: 20000 })
  await expect(page.getByRole("heading", { name: "Order Placed Successfully!" })).toBeVisible()
  const url = new URL(page.url())
  expect([...url.searchParams.keys()]).toEqual(["order"])
  const id = url.searchParams.get("order")
  const cookie = (await page.context().cookies()).find((item) => item.name === `tm_guest_${id}`)
  expect(cookie?.httpOnly).toBe(true)
  expect((await request.get(`${apiBase}/v1/orders/view/${id}`)).status()).toBe(404)
  await page.reload()
  await expect(page.getByText("E2E Ready Stock Tee", { exact: true }).first()).toBeVisible()
  await expect(page.getByText("Guest Test Address")).toHaveCount(0)
})

test("manual order picker formats poisha and keeps the admin session server-side", async ({ page }) => {
  await page.context().addCookies([{ name: "trendmerch_admin_token", value: adminToken!, domain: "127.0.0.1", path: "/", httpOnly: true }])
  const response = await page.goto("/admin/orders/new")
  expect((await response!.text()).includes(adminToken!)).toBe(false)
  await page.getByRole("button", { name: /Add Item/ }).click()
  const product = page.locator("select").filter({ has: page.locator("option", { hasText: "Select Product" }) })
  await product.selectOption({ label: "E2E Ready Stock Tee (৳10)" })
  await expect(product.locator("option:checked")).toHaveText("E2E Ready Stock Tee (৳10)")
  const row = product.locator("xpath=ancestor::tr")
  await row.locator("select").nth(1).selectOption(variantId!)
  await expect(row.getByRole("cell", { name: "৳10", exact: true })).toHaveCount(2)
})

test("last unit cannot be oversold across five concurrent real HTTP races", async ({ request }) => {
  const current = await inventory(request)
  const delta = 1 - current.on_hand_quantity
  if (delta !== 0) {
    const adjustment = await request.post(`${apiBase}/v1/admin/inventory/adjustments`, { headers: adminHeaders(), data: { variant_id: variantId, quantity_delta: delta, reason: "correction_decrease", note: "E2E last-unit setup" } })
    expect(adjustment.ok(), await adjustment.text()).toBeTruthy()
  }
  for (let run = 0; run < 5; run++) {
    const [first, second] = await Promise.all([createOrder(request), createOrder(request)])
    const results = await Promise.all([command(request, first, "confirm", `race-${run}-a`), command(request, second, "confirm", `race-${run}-b`)])
    const winner = results[0].status() === 200 ? first : results[1].status() === 200 ? second : undefined
    try {
      expect(results.map((r) => r.status()).sort()).toEqual([200, 409])
      expect(await results.find((r) => r.status() === 409)!.text()).toMatch(/insufficient(?: available)? stock/i)
      expect(await inventory(request)).toMatchObject({ on_hand_quantity: 1, reserved_quantity: 1, available_quantity: 0 })
    } finally {
      if (winner) {
        const cleanup = await command(request, winner, "cancel")
        if (!cleanup.ok()) throw new Error(`failed to cancel concurrency winner: HTTP ${cleanup.status()}`)
      }
    }
    await reconcile(request)
  }
})

test("cancellation, dispatch and resumed return inspection change inventory exactly once", async ({ request, page }) => {
  const cancelled = await createOrder(request)
  expect((await command(request, cancelled, "confirm")).ok()).toBeTruthy()
  const beforeCancel = await inventory(request)
  expect((await command(request, cancelled, "cancel")).ok()).toBeTruthy()
  expect(await inventory(request)).toMatchObject({ on_hand_quantity: beforeCancel.on_hand_quantity, reserved_quantity: beforeCancel.reserved_quantity - 1 })
  await reconcile(request)

  const dispatched = await createOrder(request)
  expect((await command(request, dispatched, "confirm")).ok()).toBeTruthy()
  const beforeDispatch = await inventory(request)
  const key = crypto.randomUUID()
  expect((await command(request, dispatched, "dispatch", key)).ok()).toBeTruthy()
  const afterDispatch = await inventory(request)
  expect(afterDispatch).toMatchObject({ on_hand_quantity: beforeDispatch.on_hand_quantity - 1, reserved_quantity: beforeDispatch.reserved_quantity - 1 })
  expect((await command(request, dispatched, "dispatch", key)).ok()).toBeTruthy()
  expect(await inventory(request)).toMatchObject({ on_hand_quantity: afterDispatch.on_hand_quantity, reserved_quantity: afterDispatch.reserved_quantity })
  await page.context().addCookies([{ name: "trendmerch_admin_token", value: adminToken!, domain: "127.0.0.1", path: "/", httpOnly: true }])
  await page.goto(`/admin/orders/${dispatched}`)
  await expect(page.getByRole("button", { name: "Cancel order" })).toHaveCount(0)
  await page.getByRole("spinbutton", { name: /Return qty/i }).fill("1")
  await page.getByLabel("Return reason").fill("Incorrect size")
  await page.getByRole("button", { name: "Create return request" }).click()
  const inspect = page.getByRole("button", { name: "Complete inspection" })
  await expect(inspect).toBeVisible()
  await page.reload()
  await inspect.click()
  await expect(page.getByText(/Return .* is inspected/)).toBeVisible()
  await page.reload()
  await expect(inspect).toHaveCount(0)
  expect((await inventory(request)).on_hand_quantity).toBe(beforeDispatch.on_hand_quantity)
  await reconcile(request)
})

test("account profile updates preserve the immutable account email", async ({ page, request }) => {
  await page.context().addCookies([{ name: "trendmerch_customer_token", value: customerToken!, domain: "127.0.0.1", path: "/", httpOnly: true, sameSite: "Lax" }])
  await page.goto("/account")
  await expect(page.getByLabel("Email address", { exact: true })).toHaveAttribute("readonly", "")
  await expect(page.getByLabel("Email address", { exact: true })).toHaveValue("e2e-customer@example.test")
  await page.locator("#name").fill("Updated through account")
  await page.getByRole("button", { name: "Save profile details" }).click()
  await expect.poll(async () => {
    const response = await request.get(`${apiBase}/v1/customer/me`, { headers: customerHeaders() })
    expect(response.ok()).toBeTruthy()
    const body = await response.json()
    return { name: body.name, email: body.email }
  }).toEqual({ name: "Updated through account", email: "e2e-customer@example.test" })
})

test("staff settle a production-ready preorder, dispatch it, retry and complete delivery", async ({ page }) => {
  await page.context().addCookies([{ name: "trendmerch_admin_token", value: adminToken!, domain: "127.0.0.1", path: "/", httpOnly: true }])
  await page.goto("/admin/orders/03000000-0000-0000-0000-000000000009")
  const button = (name: string) => page.getByRole("button", { name, exact: true })
  await expect(button("Dispatch all")).toBeDisabled()
  await page.getByLabel("Transaction reference").fill("PREORDER123")
  await button("Record verified payment").click()
  await expect(button("Dispatch all")).toBeEnabled()
  await page.reload()
  await button("Dispatch all").click()
  await page.getByLabel("Delivery failure reason").fill("Recipient unavailable")
  await button("Record failed delivery").click()
  await button("Retry delivery").click()
  await button("Mark delivered").click()
  await expect(page.getByText("Completed", { exact: true }).first()).toBeVisible()
  await page.reload()
  await expect(button("Mark delivered")).toBeDisabled()
})
