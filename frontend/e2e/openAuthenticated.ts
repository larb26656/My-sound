import type { Page } from "@playwright/test";

export async function openAuthenticated(page: Page, path: string) {
 await page.addInitScript(() => localStorage.setItem("plot.access_token", "test-token"));
 await page.goto(path);
}
