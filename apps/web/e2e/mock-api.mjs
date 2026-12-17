import http from "node:http"

const now = Date.now()
const smsOTPEnabled = process.env.MOCK_SMS_OTP_ENABLED !== "false"
let expiringPreorderQuoteAttempts = 0
const product = (mode = "ready_stock") => ({
  name: mode === "ready_stock" ? "Lifecycle Ready Tee" : "Lifecycle Drop Tee",
  slug: mode === "ready_stock" ? "lifecycle-ready-tee" : "lifecycle-drop-tee",
  product_code: mode === "ready_stock" ? "LIFE-READY" : "LIFE-DROP",
  short_description: "Deterministic commerce lifecycle fixture.", base_price: 50000,
  is_featured: false, selling_mode: mode, merchandise_type: "T-shirt",
  category: { id: "category-tshirts", name: "T-shirts", slug: "t-shirts", ancestors: [] },
  availability: { available: true, available_stock_total: 5, variant_count: 1, available_variant_count: 1 },
  variants: [{ id: mode === "ready_stock" ? "variant-ready" : "variant-drop", sku: "LIFE-M", size: "M", resolved_price: 50000, available_stock: 5, offer: { price: 50000, on_sale: false, discount_amount: 0, discount_percentage: 0 } }],
  images: [{ url: "/icon.svg", alt_text: "Lifecycle T-shirt front view", image_type: "mockup", sort_order: 0, is_primary: true }],
})
const variantProduct = {
  ...product("ready_stock"),
  name: "Lifecycle Variant Tee",
  slug: "lifecycle-variant-tee",
  product_code: "LIFE-VARIANT",
  options: [{ id: "size", name: "Size", presentation_type: "text", sort_order: 0 }],
  availability: { available: true, available_stock_total: 5, variant_count: 2, available_variant_count: 1 },
  variants: [
    {
      id: "variant-small",
      sku: "LIFE-S",
      resolved_price: 50000,
      available_stock: 5,
      offer: { price: 50000, on_sale: false, discount_amount: 0, discount_percentage: 0 },
      option_values: [{ id: "size-small", product_option_id: "size", option_name: "Size", label: "S", sort_order: 0 }],
    },
    {
      id: "variant-large",
      sku: "LIFE-L",
      resolved_price: 55000,
      available_stock: 0,
      offer: { price: 55000, on_sale: false, discount_amount: 0, discount_percentage: 0 },
      option_values: [{ id: "size-large", product_option_id: "size", option_name: "Size", label: "L", sort_order: 0 }],
    },
  ],
}
const liveDrop = { id: "drop-live", code: "LIFE-001", name: "Lifecycle Drop", slug: "lifecycle-drop", status: "live", starts_at: new Date(now - 3600000).toISOString(), closes_at: new Date(now + 86400000).toISOString(), estimated_production_start: new Date(now + 172800000).toISOString(), estimated_delivery_start: new Date(now + 604800000).toISOString(), estimated_delivery_end: new Date(now + 864000000).toISOString(), payment_rule: "advance_required", products: [{ product_id: "product-drop", product_name: "Lifecycle Drop Tee", product_slug: "lifecycle-drop-tee", sort_order: 0, featured: true, variants: [{ variant_id: "variant-drop", preorder_price: 55000, required_advance: 25000 }] }] }
const closedDrop = { ...liveDrop, id: "drop-closed", slug: "closed-drop", status: "closed", closes_at: new Date(now - 1000).toISOString() }

function send(res, status, body, headers = {}) {
  res.writeHead(status, { "Content-Type": "application/json", "Access-Control-Allow-Origin": "http://127.0.0.1:3100", "Access-Control-Allow-Headers": "Authorization, Content-Type, Idempotency-Key", "Access-Control-Allow-Methods": "GET,POST,PUT,OPTIONS", ...headers })
  res.end(JSON.stringify(body))
}

async function requestJSON(req) {
  const chunks = []
  for await (const chunk of req) chunks.push(chunk)
  return JSON.parse(Buffer.concat(chunks).toString("utf8"))
}

http.createServer(async (req, res) => {
  if (req.method === "OPTIONS") return send(res, 204, {})
  const requestUrl = new URL(req.url, "http://127.0.0.1")
  const path = requestUrl.pathname.replace(/^\/v1/, "")
  if (path === "/health") return send(res, 200, { ok: true })
  const customerAuth = { token: "fixture-customer-token", expires_at: new Date(Date.now() + 86400000).toISOString(), customer: { id: "customer-1", name: "Lifecycle Customer", phone_normalized: "+8801712345678", email: "customer@example.com", default_district: "Dhaka", default_area: "", default_address: "Dhanmondi, Dhaka" } }
  if (path === "/auth/customer/capabilities" && req.method === "GET") return send(res, 200, { email_password_enabled: true, phone_otp_enabled: smsOTPEnabled })
  if (path === "/auth/customer/request-otp" && req.method === "POST") return send(res, 200, { message: "OTP sent successfully" })
  if (path === "/auth/customer/verify-otp" && req.method === "POST") return send(res, 200, customerAuth)
  if (path === "/auth/customer/login" && req.method === "POST") {
    const body = await requestJSON(req)
    if (body.email !== "customer@example.com" || body.password !== "password123") return send(res, 401, { error: "invalid credentials" })
    return send(res, 200, { ...customerAuth, expires_at: new Date(Date.now() + (body.remember_me ? 30 : 1) * 86400000).toISOString() })
  }
  if (path === "/auth/customer/register" && req.method === "POST") return send(res, 202, { challenge_id: "registration-challenge", expires_at: new Date(Date.now() + 300000).toISOString(), resend_available_at: new Date(Date.now() + 60000).toISOString() })
  if (path === "/auth/customer/register/resend" && req.method === "POST") return send(res, 202, { challenge_id: "registration-challenge-2", expires_at: new Date(Date.now() + 300000).toISOString(), resend_available_at: new Date(Date.now() + 60000).toISOString() })
  if (path === "/auth/customer/register/verify" && req.method === "POST") {
    const body = await requestJSON(req)
    if (body.otp !== "123456") return send(res, 401, { error: "invalid or expired verification code" })
    return send(res, 200, customerAuth)
  }
  if (path === "/auth/customer/password-reset/request" && req.method === "POST") return send(res, 202, { message: "If an account exists, a reset code has been sent", expires_at: new Date(Date.now() + 300000).toISOString(), resend_available_at: new Date(Date.now() + 60000).toISOString() }, { "Set-Cookie": "trendmerch_reset_challenge=reset-challenge; Path=/v1/auth/customer; HttpOnly; SameSite=Lax" })
  if (path === "/auth/customer/password-reset/verify" && req.method === "POST") return send(res, 200, { expires_at: new Date(Date.now() + 600000).toISOString() }, { "Set-Cookie": "trendmerch_reset_token=reset-token; Path=/v1/auth/customer; HttpOnly; SameSite=Lax" })
  if (path === "/auth/customer/password-reset/complete" && req.method === "POST") return send(res, 200, customerAuth)
  if (path === "/customer/me") return send(res, 200, { id: "customer-1", name: "Lifecycle Customer", phone_normalized: "01712345678", email: "customer@example.com", default_district: "Dhaka", default_area: "", default_address: "Dhanmondi, Dhaka" })
  if (path === "/manual-payment-methods") return send(res, 200, { data: [{ method: "bkash_manual", display_label: "bKash", destination: "01700000000", instructions: "Send Money" }] })
  if (path === "/seo/index") return send(res, 200, {
    generated_at: new Date(now).toISOString(),
    products: [{ slug: "lifecycle-ready-tee", last_modified: new Date(now).toISOString(), image_url: "http://127.0.0.1:3100/icon.svg" }],
    categories: [{ slug: "t-shirts", last_modified: new Date(now).toISOString() }],
    collections: [{ slug: "lifecycle-collection", last_modified: new Date(now).toISOString() }],
    drops: [{ slug: "lifecycle-drop", last_modified: new Date(now).toISOString() }],
  })
  if (path === "/categories") return send(res, 200, [{ id: "category-tshirts", name: "T-shirts", slug: "t-shirts", description: "Culture-led T-shirts.", sort_order: 0, status: "active", image_url: "/icon.svg" }])
  if (path === "/search/popular") return send(res, 200, { queries: ["T-shirts", "Bangla type"] })
  if (path === "/search/suggestions") return send(res, 200, { query: requestUrl.searchParams.get("q")?.toLowerCase() ?? "", total_results: 1, products: [{ type: "product", name: "Lifecycle Ready Tee", slug: "lifecycle-ready-tee", image_url: "/icon.svg", category_name: "T-shirts", starting_price: 50000 }], categories: [{ type: "category", name: "T-shirts", slug: "t-shirts", description: "Culture-led T-shirts." }], collections: [] })
  if (path === "/search/events" && req.method === "POST") return send(res, 204, {})
  if (path === "/homepage") return send(res, 200, { hero_slides: [], categories: [{ id: "category-tshirts", name: "T-shirts", slug: "t-shirts", description: "Culture-led T-shirts.", sort_order: 0, status: "active", image_url: "/icon.svg" }], sections: [] })
  if (path === "/hero-slides") return send(res, 200, [])
  if (path === "/collections/lifecycle-collection") return send(res, 200, { id: "collection-1", name: "Lifecycle Collection", slug: "lifecycle-collection", description: "A deterministic collection fixture.", products: [product("ready_stock")] })
  if (path === "/products/lifecycle-ready-tee") return send(res, 200, product("ready_stock"))
  if (path === "/products/lifecycle-variant-tee") return send(res, 200, variantProduct)
  if (path === "/products/lifecycle-drop-tee") return send(res, 200, product("preorder"))
  if (path === "/products/sold-out-tee") return send(res, 200, { ...product("ready_stock"), name: "Sold Out Tee", slug: "sold-out-tee", availability: { available: false, available_stock_total: 0, variant_count: 1, available_variant_count: 0 }, variants: product("ready_stock").variants.map((variant) => ({ ...variant, available_stock: 0 })) })
  if (path === "/products") return send(res, 200, { total: 1, page: 1, limit: 20, data: [product("ready_stock")] })
  if (path === "/drops/current" || path === "/drops/lifecycle-drop") return send(res, 200, liveDrop)
  if (path === "/drops/closed-drop") return send(res, 200, closedDrop)
  if (path === "/checkout/ready-stock/quote") return send(res, 200, { items: [], subtotal: 50000, delivery_charge: 8000, discount: 0, coupon_discount: 0, coupon_shipping_discount: 0, rounding_adjustment: 0, total: 58000, amount_due: 58000, expires_at: new Date(now + 600000).toISOString() })
  if (path === "/checkout/preorder/quote") {
    const body = await requestJSON(req)
    if (body.items?.some((item) => item.drop_id === "drop-expiring")) {
      expiringPreorderQuoteAttempts += 1
      if (expiringPreorderQuoteAttempts > 1) return send(res, 409, { error: "The drop closed while your quote was open." })
      return send(res, 200, { items: [], subtotal: 55000, delivery_charge: 8000, discount: 0, coupon_discount: 0, coupon_shipping_discount: 0, rounding_adjustment: 0, total: 63000, required_advance: 25000, amount_due_now: 25000, payment_rule: "advance_required", drop_id: "drop-expiring", drop_code: "LIFE-EXPIRE", drop_name: "Lifecycle Drop", drop_slug: "lifecycle-drop", closes_at: new Date(now + 86400000).toISOString(), expires_at: new Date(Date.now() + 250).toISOString() })
    }
    return send(res, 200, { items: [], subtotal: 55000, delivery_charge: 8000, discount: 0, coupon_discount: 0, coupon_shipping_discount: 0, rounding_adjustment: 0, total: 63000, required_advance: 25000, amount_due_now: 25000, payment_rule: "advance_required", drop_id: liveDrop.id, drop_code: liveDrop.code, drop_name: liveDrop.name, drop_slug: liveDrop.slug, closes_at: liveDrop.closes_at, estimated_production_start: liveDrop.estimated_production_start, estimated_delivery_start: liveDrop.estimated_delivery_start, estimated_delivery_end: liveDrop.estimated_delivery_end, expires_at: new Date(Date.now() + 600000).toISOString() })
  }
  if (path.startsWith("/orders/view/")) {
    if (req.headers.authorization !== "Bearer guest-fixture") return send(res, 404, {})
    if (path.endsWith("/unavailable")) return send(res, 503, {})
    if (!["/orders/view/paid", "/orders/view/cancelled"].includes(path)) return send(res, 404, {})
    const cancelled = path.endsWith("/cancelled")
    return send(res, 200, {
      id: cancelled ? "cancelled" : "paid", order_number: "TM-GUEST", order_type: "ready_stock",
      order_status: cancelled ? "cancelled" : "confirmed", payment_status: cancelled ? "unpaid" : "paid",
      payment_plan: cancelled ? "cod_only" : "full_prepaid", delivery_zone: "outside_dhaka",
      subtotal: 55000, delivery_charge: 13000, discount: 0, coupon_code: "SAVE", coupon_discount: 10000,
      coupon_shipping_discount: 0, rounding_adjustment: 0, total: 58000, amount_due: cancelled ? 58000 : 0, items: [],
    })
  }
  if (path === "/customer/me/orders/order-ready" || path === "/customer/me/orders/order-preorder") {
    const preorder = path.endsWith("preorder")
    return send(res, 200, { id: preorder ? "order-preorder" : "order-ready", order_number: preorder ? "TM-PRE" : "TM-READY",
      order_type: preorder ? "preorder" : "ready_stock", order_status: "pending_confirmation",
      payment_status: "pending_verification", delivery_zone: "inside_dhaka", subtotal: preorder ? 55000 : 50000,
      delivery_charge: 8000, total: preorder ? 63000 : 58000, amount_due: preorder ? 63000 : 58000, rounding_adjustment: 0, items: [] })
  }
  if (path === "/checkout/ready-stock") return send(res, 201, { order_id: "order-ready", order_number: "TM-READY", order_status: "pending_confirmation", payment_status: "unpaid", delivery_status: "not_ready", total: 58000, amount_due: 58000, items: [] })
  if (path === "/checkout/preorder") {
    const body = await requestJSON(req)
    if (body.customer_phone_raw !== "01812345678") return send(res, 400, { error: "Missing edited recipient phone" })
    return send(res, 201, { id: "order-preorder", order_number: "TM-PRE", order_type: "preorder", advance_required: 25000, amount_due: 63000, total: 63000, order_status: "pending_confirmation", payment_status: "unpaid" })
  }
  if (path.endsWith("/payment-attempts")) return send(res, 201, { id: "attempt-1", status: "pending_verification" })
  return send(res, 404, { error: `Unhandled fixture route: ${req.method} ${path}` })
}).listen(8181, "127.0.0.1")
