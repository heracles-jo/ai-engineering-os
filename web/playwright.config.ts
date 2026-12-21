import { defineConfig, devices } from "@playwright/test";

// The browser tests. They are run by scripts/test-e2e.sh, which starts
// what they test: the real Control Plane with the console in it.
//
// No trace, video or screenshot is kept: the tests type a passphrase and
// read an enrollment code, and those would be in them.
export default defineConfig({
  testDir: "./e2e",
  fullyParallel: false,
  workers: 1,
  retries: 0,
  forbidOnly: true,
  timeout: 90_000,
  expect: { timeout: 15_000 },
  reporter: [["list"]],
  use: { trace: "off", video: "off", screenshot: "off" },
  projects: [{ name: "chromium", use: { ...devices["Desktop Chrome"] } }],
});
