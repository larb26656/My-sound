import { expect, test } from "@playwright/test";
import { openAuthenticated } from "./openAuthenticated";

test("mobile navigation shows the active destination and opens the menu", async ({
	page,
}) => {
	await page.setViewportSize({ width: 390, height: 844 });
	await test.step("Navigate from Home to Radio", async () => {
		await openAuthenticated(page, "/");
		const nav = page.getByRole("navigation", { name: "Main navigation" });
		await expect(nav.getByRole("link", { name: "Home" })).toHaveAttribute(
			"aria-current",
			"page",
		);
		await nav.getByRole("link", { name: "Radio" }).click();
		await expect(page).toHaveURL(/\/radio$/);
		await expect(nav.getByRole("link", { name: "Radio" })).toHaveAttribute(
			"aria-current",
			"page",
		);
		await expect(page.getByRole("heading", { name: "Radio", level: 1 })).toBeVisible();
		await expect(page.getByText("No radio stations yet")).toBeVisible();
	});
	await test.step("Open the menu and navigate to Settings", async () => {
		await page.getByRole("button", { name: "Open menu" }).click();
		await expect(
			page.getByRole("dialog", { name: "Navigation menu" }),
		).toBeVisible();
		await page
			.getByRole("dialog", { name: "Navigation menu" })
			.getByRole("link", { name: "Settings" })
			.click();
		await expect(page).toHaveURL(/\/settings$/);
		await expect(page.getByRole("heading", { name: "Settings" })).toBeVisible();
	});
});
