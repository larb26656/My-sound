import { expect, test } from "@playwright/test";

test("signs in, navigates to settings and signs out", async ({ page }) => {
	await test.step("Sign in after redirect from a protected page", async () => {
		await page.goto("/tracks");
		await expect(page).toHaveURL(/\/login$/);
		await page.getByLabel("Username").fill("listener");
		await page.getByLabel("Password").fill("password");
		await page.getByRole("button", { name: "Sign in" }).click();
		await expect(page).toHaveURL(/\/$/);
	});
	await test.step("Sign out from Settings", async () => {
		await page.getByRole("link", { name: "Settings" }).first().click();
		await expect(page.getByRole("heading", { name: "Settings" })).toBeVisible();
		await page.getByRole("button", { name: "Sign out" }).click();
		await expect(page).toHaveURL(/\/login$/);
	});
});

test("shows validation and failed sign-in without leaving login", async ({
	page,
}) => {
	await test.step("Show required field validation", async () => {
		await page.goto("/login");
		await page.getByRole("button", { name: "Sign in" }).click();
		await expect(page.getByText("Please enter a username")).toBeVisible();
	});
	await test.step("Reject invalid credentials", async () => {
		await page.getByLabel("Username").fill("listener");
		await page.getByLabel("Password").fill("wrong");
		await page.getByRole("button", { name: "Sign in" }).click();
		await expect(page.getByText("Invalid credentials")).toBeVisible();
		await expect(page).toHaveURL(/\/login$/);
	});
});
