import { defineConfig, devices } from "@playwright/test";

export default defineConfig({
 testDir: "./e2e",
 testMatch: "loading.spec.ts",
 use: { baseURL: "http://127.0.0.1:4180", ...devices["Desktop Chrome"] },
 webServer: { command: "VITE_MSW=false pnpm exec vite --host 127.0.0.1 --port 4180 --strictPort", url: "http://127.0.0.1:4180" },
});
