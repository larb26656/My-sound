import { expect, test } from "@playwright/test";
import { TracksPage } from "./TracksPage";
import { openAuthenticated } from "./openAuthenticated";

test("keeps the selected track in the player across navigation", async ({
	page,
}) => {
	await page.addInitScript(() => {
		// React sets the src attribute directly; prevent a real media load.
		const setAttribute = HTMLMediaElement.prototype.setAttribute;
		HTMLMediaElement.prototype.setAttribute = function (name, value) {
			if (name === "src") return;
			setAttribute.call(this, name, value);
		};
		HTMLMediaElement.prototype.play = function () {
			this.dispatchEvent(new Event("playing"));
			return Promise.resolve();
		};
		HTMLMediaElement.prototype.pause = () => {};
		HTMLMediaElement.prototype.load = () => {};
	});
	const mediaRequests: string[] = [];
	page.on("request", (request) => {
		if (new URL(request.url()).pathname === "/test-audio.mp3") mediaRequests.push(request.url());
	});
	const library = new TracksPage(page);
	await test.step("Select a track", async () => {
		await openAuthenticated(page, "/library");
		await library.playTrack("First Light");
		await expect(
			page.getByRole("button", { name: "Open player for First Light" }),
		).toBeVisible();
		await expect(
			page.getByRole("button", { name: "Pause", exact: true }),
		).toBeVisible();
		expect(mediaRequests).toEqual([]);
	});
	await test.step("Keep the player across navigation and open it", async () => {
		await page.getByRole("tab", { name: "Collections" }).click();
		await expect(page).toHaveURL(/\/library\?tab=collections$/);
		await expect(
			page.getByRole("heading", { name: "Collections", exact: true }),
		).toBeVisible();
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
