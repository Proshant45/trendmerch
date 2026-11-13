import { defineConfig, devices } from "@playwright/test"

const apiBaseURL = process.env.REAL_E2E_API_BASE_URL

if (!apiBaseURL) {
  throw new Error("REAL_E2E_API_BASE_URL is required for the real commerce lifecycle suite")
}

export default defineConfig({
  testDir: "./e2e",
  testMatch: "real-ready-stock.spec.ts",
  fullyParallel: false,
  retries: 0,
  reporter: "list",
  timeout: 60_000,
  use: {
    baseURL: "http://127.0.0.1:3101",
    trace: "retain-on-failure",
  },
  projects: [{ name: "chromium", use: { ...devices["Desktop Chrome"] } }],
  webServer: {
    command: "npm run dev -- --hostname 127.0.0.1 --port 3101",
    url: "http://127.0.0.1:3101",
    reuseExistingServer: false,
    env: {
      NEXT_DIST_DIR: ".next-playwright-real",
      NEXT_PUBLIC_SITE_URL: "http://127.0.0.1:3101",
      NEXT_PUBLIC_API_BASE_URL: apiBaseURL,
      API_BASE_URL: apiBaseURL,
    },
    timeout: 120_000,
  },
})
