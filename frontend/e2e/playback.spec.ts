import { expect, test } from "@playwright/test";
import { openAuthenticated } from "./openAuthenticated";

async function stubTrackMedia(page: import("@playwright/test").Page) {
	await page.addInitScript(() => {
		let currentTime = 0;
		Object.defineProperty(HTMLMediaElement.prototype, "currentTime", {
			configurable: true,
			get() {
				return currentTime;
			},
			set(value: number) {
				currentTime = value;
			},
		});
		Object.defineProperty(HTMLMediaElement.prototype, "duration", {
			configurable: true,
			get() {
				return 180;
			},
		});
		const setAttribute = HTMLMediaElement.prototype.setAttribute;
		HTMLMediaElement.prototype.setAttribute = function (name, value) {
			if (name === "src") return;
			setAttribute.call(this, name, value);
		};
		HTMLMediaElement.prototype.play = function () {
			if (currentTime === 0) currentTime = 42;
			this.dispatchEvent(new Event("playing"));
			return Promise.resolve();
		};
		HTMLMediaElement.prototype.pause = function () {
			this.dispatchEvent(new Event("pause"));
		};
		HTMLMediaElement.prototype.load = () => {};
	});
}

test("saves playback, continues from Home, and discards it", async ({
	page,
}) => {
	await stubTrackMedia(page);
	await openAuthenticated(page, "/library");
	await page.getByRole("button", { name: "Play First Light" }).click();
	await expect(
		page.getByRole("button", { name: "Pause", exact: true }),
	).toBeVisible();
	const save = page.waitForRequest(
		(req) =>
			req.method() === "PUT" &&
			new URL(req.url()).pathname === "/api/v1/tracks/track-1/progress",
	);
	await page.getByRole("button", { name: "Pause", exact: true }).click();
	expect((await save).postDataJSON()).toEqual({ positionSeconds: 42 });

	await page.getByRole("link", { name: "Home" }).click();
	await expect(page.getByRole("heading", { name: "Continue" })).toBeVisible();
	await expect(
		page.getByRole("button", { name: "Continue First Light" }),
	).toBeVisible();
	await expect(
		page.getByRole("region", { name: "Continue" }).getByText("Aster"),
	).toBeVisible();

	const resume = page.waitForRequest(
		(req) =>
			req.method() === "GET" &&
			new URL(req.url()).pathname === "/api/v1/tracks/track-1/progress",
	);
	await page.getByRole("button", { name: "Continue First Light" }).click();
	await resume;
	await expect(
		page.getByRole("button", { name: "Open player for First Light" }),
	).toBeVisible();

	await page.getByRole("button", { name: "Pause", exact: true }).click();
	await page.getByRole("button", { name: "Discard First Light" }).click();
	await expect(
		page.getByRole("button", { name: "Continue First Light" }),
	).toHaveCount(0);
});
