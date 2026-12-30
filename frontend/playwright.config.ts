import { defineConfig, devices } from "@playwright/test";

export default defineConfig({
 testDir: "./e2e",
 use: { baseURL: "http://127.0.0.1:4179", ...devices["Desktop Chrome"] },
 webServer: { command: "VITE_MSW=true pnpm exec vite --host 127.0.0.1 --port 4179 --strictPort", url: "http://127.0.0.1:4179", reuseExistingServer: false },
});
