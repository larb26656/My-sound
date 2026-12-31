import { expect, test } from "@playwright/test";
import { openAuthenticated } from "./openAuthenticated";

test.use({ serviceWorkers: "block" });

for (const scenario of [
 { name: "Home mobile", path: "/", viewport: { width: 390, height: 844 }, label: "Loading sounds", file: "home-mobile-loading.png" },
 { name: "Tracks desktop", path: "/library?tab=tracks", viewport: { width: 1440, height: 900 }, label: "Loading tracks", file: "tracks-desktop-loading.png" },
 { name: "Collection detail mobile", path: "/collections/collection-1", viewport: { width: 390, height: 844 }, label: "Loading collection", file: "collection-mobile-loading.png" },
]) {
 test(`${scenario.name} shows initial loading`, async ({ page }) => {
  await test.step("Hold API responses and open the page", async () => {
   await page.setViewportSize(scenario.viewport);
   await page.route("**/api/v1/**", async () => { await new Promise(() => {}); });
   await openAuthenticated(page, scenario.path);
  });
  await test.step("Check the loading state and capture it", async () => {
   await expect(page.getByText(`${scenario.label}...`)).toBeAttached();
   await expect(page.locator('[data-slot="skeleton"]').first()).toBeVisible();
   await page.screenshot({ path: `screenshots/${scenario.file}`, fullPage: true });
  });
 });
}
