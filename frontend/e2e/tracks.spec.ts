import { expect, test } from "@playwright/test";
import { TracksPage } from "./TracksPage";
import { openAuthenticated } from "./openAuthenticated";

test("keeps the selected track in the player across navigation", async ({
	page,
}) => {
	await page.addInitScript(() => {
		HTMLMediaElement.prototype.play = function () {
			this.dispatchEvent(new Event("playing"));
			return Promise.resolve();
		};
	});
	const library = new TracksPage(page);
	await test.step("Select a track", async () => {
		await openAuthenticated(page, "/tracks");
		await library.playTrack("First Light");
		await expect(
			page.getByRole("button", { name: "Open player for First Light" }),
		).toBeVisible();
	});
	await test.step("Keep the player across navigation and open it", async () => {
		await page.getByRole("link", { name: "Collections" }).first().click();
		await expect(page).toHaveURL(/\/collections$/);
		await expect(
			page.getByRole("button", { name: "Open player for First Light" }),
		).toBeVisible();
		await page
			.getByRole("button", { name: "Open player for First Light" })
			.click();
		await expect(page.getByText("Now playing")).toBeVisible();
		await page.getByRole("button", { name: "Close player" }).click();
		await expect(
			page.getByRole("button", { name: "Open player for First Light" }),
		).toBeVisible();
	});
});
