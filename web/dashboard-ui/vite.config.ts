import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";

// https://vitejs.dev/config/
export default defineConfig({
  plugins: [react()],
  server: {
    host: "0.0.0.0",
    port: 3000,
    proxy: {
      "/dashboard.v1alpha1": {
        target: "http://localhost:8443",
      },
    },
  },
  test: {
    globals: true,
    environment: "jsdom",
    // the default of 5 s is short for the tests that type many values with
    // user-event (e.g. USER-04, WS-07, WS-12 and NET-15) on a busy machine
    testTimeout: 20_000,
    setupFiles: "./src/setupTests.ts",
    globalSetup: "./src/__tests__/global-setup.ts",
    coverage: {
      provider: "v8",
      exclude: [
        "src/__tests__/**",
        "src/proto/**",
        "src/services/DashboardServices.ts",
      ],
      //reporter: ['text', 'json', 'html'],
    },
  },
});
