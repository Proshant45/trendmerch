const errors = []

for (const name of ["NEXT_PUBLIC_API_BASE_URL", "NEXT_PUBLIC_SITE_URL", "API_BASE_URL"]) {
  const value = process.env[name]
  if (!value && name === "API_BASE_URL") continue
  if (!value) {
    errors.push(`${name} must be set in the Vercel environment before building.`)
    continue
  }
  try {
    const url = new URL(value)
    const paths = name === "NEXT_PUBLIC_SITE_URL" ? ["/"] : ["/", "/v1", "/v1/"]
    if (
      url.protocol !== "https:" || url.username || url.password ||
      url.search || url.hash || !paths.includes(url.pathname) ||
      url.hostname === "localhost" || url.hostname.endsWith(".invalid")
    ) {
      throw new Error("invalid deployment URL")
    }
  } catch {
    errors.push(`${name} must be a public HTTPS origin${name === "NEXT_PUBLIC_SITE_URL" ? "" : " (optionally ending in /v1)"}, without credentials, query or fragment.`)
  }
}

if (errors.length) {
  console.error(errors.join("\n"))
  process.exit(1)
}

console.log("Deployment URLs validated.")
