import { expect, test } from "@playwright/test"

test("homepage exposes one canonical H1", async ({ page }) => {
  const response = await page.goto("/")
  expect(response?.status()).toBe(200)
  await expect(page.locator("h1")).toHaveCount(1)
  await expect(page.locator("h1")).toContainText("Bangladesh-relevant culture, made tangible")
  await expect(page.locator('link[rel="canonical"]')).toHaveAttribute("href", "http://127.0.0.1:3100")
})

test("public product exposes canonical metadata and matching Product JSON-LD", async ({ page }) => {
  const response = await page.goto("/products/lifecycle-ready-tee")
  expect(response?.status()).toBe(200)
  await expect(page).toHaveTitle(/Lifecycle Ready Tee.*TrendMerch/)
  await expect(page.locator('link[rel="canonical"]')).toHaveAttribute("href", "http://127.0.0.1:3100/products/lifecycle-ready-tee")
  await expect(page.locator('meta[property="og:title"]')).toHaveAttribute("content", "Lifecycle Ready Tee")
  const scripts = await page.locator('script[type="application/ld+json"]').allTextContents()
  const product = scripts.map((value) => JSON.parse(value)).find((value) => value["@type"] === "Product")
  expect(product).toBeTruthy()
  expect(product.sku).toBe("LIFE-M")
  expect(product.offers[0]).toMatchObject({ priceCurrency: "BDT", price: "500.00", availability: "https://schema.org/InStock" })
  expect(product.offers[0].url).toBe("http://127.0.0.1:3100/products/lifecycle-ready-tee?variant=variant-ready")
  await expect(page.getByRole("img", { name: "Lifecycle T-shirt front view", exact: true }).first()).toBeVisible()
  await expect(page.getByRole("navigation", { name: "Breadcrumb" })).toContainText("T-shirts")
})

test("category pages expose category-led content and catalogue structured data", async ({ page }) => {
  const response = await page.goto("/shop/category/t-shirts")
  expect(response?.status()).toBe(200)
  await expect(page.locator("h1")).toHaveText("T-shirts")
  await expect(page.getByText("Culture-led T-shirts.", { exact: true })).toBeVisible()
  await expect(page.getByRole("navigation", { name: "Breadcrumb" })).toContainText("Home/Shop/T-shirts")

  const scripts = await page.locator('script[type="application/ld+json"]').allTextContents()
  const data = scripts.flatMap((value) => {
    const parsed = JSON.parse(value)
    return Array.isArray(parsed) ? parsed : [parsed]
  })
  const collection = data.find((value) => value["@type"] === "CollectionPage")
  expect(collection).toMatchObject({
    name: "T-shirts",
    mainEntity: {
      "@type": "ItemList",
      numberOfItems: 1,
    },
  })
  expect(collection.mainEntity.itemListElement[0]).toMatchObject({
    position: 1,
    name: "Lifecycle Ready Tee",
    url: "http://127.0.0.1:3100/products/lifecycle-ready-tee",
  })
})

test("multi-option products expose ProductGroup data and recover from unavailable variant links", async ({ page }) => {
  const response = await page.goto("/products/lifecycle-variant-tee")
  expect(response?.status()).toBe(200)
  const scripts = await page.locator('script[type="application/ld+json"]').allTextContents()
  const group = scripts.map((value) => JSON.parse(value)).find((value) => value["@type"] === "ProductGroup")

  expect(group).toMatchObject({
    name: "Lifecycle Variant Tee",
    productGroupID: "LIFE-VARIANT",
    variesBy: ["https://schema.org/size"],
  })
  expect(group.hasVariant).toHaveLength(2)
  expect(group.hasVariant[0]).toMatchObject({
    name: "Lifecycle Variant Tee — S",
    sku: "LIFE-S",
    size: "S",
    offers: {
      price: "500.00",
      availability: "https://schema.org/InStock",
      url: "http://127.0.0.1:3100/products/lifecycle-variant-tee?variant=variant-small",
    },
  })
  expect(group.hasVariant[1]).toMatchObject({
    sku: "LIFE-L",
    offers: { availability: "https://schema.org/OutOfStock" },
  })

  await page.goto("/products/lifecycle-variant-tee?variant=variant-large")
  await expect(page.getByRole("button", { name: "S", exact: true })).toHaveAttribute("aria-pressed", "true")
  await expect(page.getByRole("button", { name: "L", exact: true })).toBeDisabled()
  const purchasePanel = page.getByRole("heading", { name: "Lifecycle Variant Tee", level: 1 }).locator("..")
  await expect(purchasePanel.getByText("500 BDT", { exact: true })).toBeVisible()
})

test("private workflows emit noindex", async ({ page }) => {
  for (const path of ["/login", "/checkout", "/account", "/admin/login", "/unsubscribe/test-token"]) {
    await page.goto(path)
    const content = await page.locator('meta[name="robots"]').getAttribute("content")
    expect(content, path).toContain("noindex")
  }
})

test("robots and sitemap publish only intentional public routes", async ({ request }) => {
  const robots = await request.get("/robots.txt")
  expect(robots.ok()).toBeTruthy()
  const robotsText = await robots.text()
  expect(robotsText).toContain("Sitemap: http://127.0.0.1:3100/sitemap.xml")
  expect(robotsText).toContain("Disallow: /admin/")

  const sitemap = await request.get("/sitemap.xml")
  expect(sitemap.ok()).toBeTruthy()
  const xml = await sitemap.text()
  for (const path of ["/shop/category/t-shirts", "/products/lifecycle-ready-tee", "/collections/lifecycle-collection", "/drops/lifecycle-drop"]) {
    expect(xml).toContain(`http://127.0.0.1:3100${path}`)
  }
  for (const path of ["/admin", "/checkout", "/account", "/unsubscribe"]) expect(xml).not.toContain(path)
})

test("query variants follow the canonical policy", async ({ page }) => {
  await page.goto("/shop?q=tee&sort=price_asc")
  await expect(page.locator('meta[name="robots"]')).toHaveAttribute("content", /noindex/)
  await expect(page.locator('link[rel="canonical"]')).toHaveAttribute("href", "http://127.0.0.1:3100/shop")

  await page.goto("/products/lifecycle-drop-tee?drop=lifecycle-drop")
  await expect(page.locator('meta[name="robots"]')).toHaveAttribute("content", /noindex/)
  await expect(page.locator('link[rel="canonical"]')).toHaveAttribute("href", "http://127.0.0.1:3100/products/lifecycle-drop-tee")
})

test("missing commerce resources return 404", async ({ request }) => {
  expect((await request.get("/products/not-a-product")).status()).toBe(404)
  expect((await request.get("/drops/not-a-drop")).status()).toBe(404)
  expect((await request.get("/collections/not-a-collection")).status()).toBe(404)
  expect((await request.get("/shop/category/not-a-category")).status()).toBe(404)
})
