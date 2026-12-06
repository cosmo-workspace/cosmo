import { defineConfig, devices } from "@playwright/test";
import { dashboardURL, domain, lbAddr } from "./lib/env";

export default defineConfig({
  testDir: "./tests",
  // Each worker has its own users (fixtures.ts), and each test its own
  // workspaces, so the tests run in parallel on one cluster.
  // The tests that restart COSMO run after the others (the project "resilience").
  fullyParallel: true,
  workers: Number(process.env.E2E_WORKERS ?? 4),
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 1 : 0,
  timeout: 5 * 60 * 1000,
  expect: { timeout: 10 * 1000 },
  reporter: [
    ["list"],
    ...(process.env.CI ? [["html", { open: "never" }] as const] : []),
    // a test of a known issue fails at the expectation marked in its case, not for another reason
    ["./lib/known-issue-reporter.ts"],
    // the results shown by `make cases`: one file for each run
    ["json", { outputFile: `reports/results/${process.env.E2E_INSTALL ?? "default"}-${Date.now()}.json` }],
  ],
  globalSetup: "./global-setup.ts",
  use: {
    baseURL: dashboardURL,
    // Traefik of the test cluster serves its self-signed default certificate (no TLS is set up for the ingress)
    ignoreHTTPSErrors: true,
    actionTimeout: 30 * 1000,
    trace: "retain-on-failure",
    screenshot: "only-on-failure",
    launchOptions: {
      // the dashboard and workspaces are served on the k3d loadbalancer (E2E_LB_ADDR, 127.0.0.1 by default)
      args: [`--host-resolver-rules=MAP *.${domain} ${lbAddr}`],
    },
  },
  projects: [
    {
      name: "chromium",
      use: { ...devices["Desktop Chrome"] },
      testIgnore: [/resilience\.spec\.ts/, /install\//],
    },
    {
      // restart the components of COSMO, after the other tests
      name: "resilience",
      use: { ...devices["Desktop Chrome"] },
      testMatch: /resilience\.spec\.ts/,
      dependencies: ["chromium"],
    },
    {
      // need another install of COSMO: `make test-installs` (E2E_INSTALL selects the tests)
      name: "install",
      use: { ...devices["Desktop Chrome"] },
      testMatch: /install\/(?!upgrade).*\.spec\.ts/,
    },
    {
      // needs the release of COSMO installed and the images built: `make test-upgrade`
      name: "upgrade",
      use: { ...devices["Desktop Chrome"] },
      testMatch: /install\/upgrade\.spec\.ts/,
      // a retry would prepare the "old" data with the upgraded version, and hide a failure of the upgrade
      retries: 0,
      timeout: 15 * 60 * 1000,
    },
  ],
});
