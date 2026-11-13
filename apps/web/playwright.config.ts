import { defineConfig, devices } from "@playwright/test"

export default defineConfig({
  testDir: "./e2e",
  testIgnore: "real-ready-stock.spec.ts",
  fullyParallel: false,
  retries: 0,
  reporter: "list",
  use: {
    baseURL: "http://127.0.0.1:3100",
    trace: "retain-on-failure",
    launchOptions: process.env.PLAYWRIGHT_EXECUTABLE_PATH
      ? { executablePath: process.env.PLAYWRIGHT_EXECUTABLE_PATH }
      : undefined,
  },
  projects: [{ name: "chromium", use: { ...devices["Desktop Chrome"] } }],
  webServer: [
    { command: "node e2e/mock-api.mjs", url: "http://127.0.0.1:8181/health", reuseExistingServer: !process.env.CI },
    { command: "npm run dev -- --hostname 127.0.0.1 --port 3100", url: "http://127.0.0.1:3100", reuseExistingServer: !process.env.CI, env: { NEXT_DIST_DIR: ".next-playwright", NEXT_PUBLIC_API_BASE_URL: "http://127.0.0.1:8181", API_BASE_URL: "http://127.0.0.1:8181", NEXT_PUBLIC_SITE_URL: "http://127.0.0.1:3100" } },
  ],
})
