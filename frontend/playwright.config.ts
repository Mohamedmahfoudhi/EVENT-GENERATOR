import { defineConfig, devices } from "@playwright/test";

// The application must already be running, with `make up` or with the local commands of the readme.
export default defineConfig({
  testDir: "e2e",
  timeout: 45_000,
  workers: 3,
  fullyParallel: true,
  reporter: "list",
  use: {
    actionTimeout: 10_000,
    baseURL: process.env.E2E_BASE_URL ?? `http://localhost:${process.env.WEB_PORT ?? 3100}`,
    // For a production stack on this machine, whose certificate no browser knows.
    ignoreHTTPSErrors: process.env.E2E_SELF_SIGNED === "1",
    locale: "en-US",
    trace: "retain-on-failure",
  },
  projects: [{ name: "chromium", use: devices["Desktop Chrome"] }],
});
