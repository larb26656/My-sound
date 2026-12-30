import { expect, test } from "@playwright/test";
import { RadioPage } from "./RadioPage";

test("create, edit and delete a radio station", async ({ page }) => {
	const radio = new RadioPage(page);
	await test.step("Open the empty Radio page", async () => {
		const loaded = page.waitForResponse(
			(response) =>
				response.request().method() === "GET" &&
				new URL(response.url()).pathname === "/api/v1/radio-stations",
		);
		await radio.open();
		expect((await loaded).status()).toBe(200);
		await expect(page.getByText("No radio stations yet")).toBeVisible();
	});
	await test.step("Create a station", async () => {
		const created = page.waitForRequest(
			(request) =>
				request.method() === "POST" &&
				request.url().includes("/api/v1/radio-stations"),
		);
		await radio.create("Jazz FM", "https://example.com/live");
		expect((await created).postDataJSON()).toEqual({
			name: "Jazz FM",
			stream_url: "https://example.com/live",
		});
		await expect(page.getByText("Jazz FM")).toBeVisible();
	});
	await test.step("Edit the station", async () => {
		const edited = page.waitForRequest(
			(request) =>
				request.method() === "PUT" &&
				new URL(request.url()).pathname === "/api/v1/radio-stations/station-1",
		);
		await radio.edit("Jazz FM", "Jazz Radio");
		expect((await edited).postDataJSON()).toEqual({
			name: "Jazz Radio",
			stream_url: "https://example.com/live",
		});
		await expect(page.getByText("Jazz Radio")).toBeVisible();
	});
	await test.step("Delete the station", async () => {
		const deleted = page.waitForRequest(
			(request) =>
				request.method() === "DELETE" &&
				new URL(request.url()).pathname === "/api/v1/radio-stations/station-1",
		);
		await radio.remove("Jazz Radio");
		await deleted;
		await expect(page.getByText("No radio stations yet")).toBeVisible();
	});
});

test("recovers radio playback and keeps the station across navigation", async ({
	page,
}) => {
	await page.addInitScript(() => {
		Object.defineProperty(HTMLMediaElement.prototype, "src", {
			configurable: true,
			get() {
				return "";
			},
			set() {},
		});
		HTMLMediaElement.prototype.play = () => Promise.resolve();
		HTMLMediaElement.prototype.pause = () => {};
		HTMLMediaElement.prototype.load = () => {};
	});
	const radio = new RadioPage(page);
	await test.step("Create and play a station", async () => {
		await radio.open();
		await radio.create("Jazz FM", "https://example.com/live");
		await page.getByRole("button", { name: "Play Jazz FM" }).click();
		await expect(
			page.getByRole("button", { name: "Open player for Jazz FM" }),
		).toBeVisible();
		await expect(
			page.getByRole("button", { name: "Pause", exact: true }),
		).toBeVisible();
	});
	await test.step("Retry after a stream error", async () => {
		await page
			.locator("audio")
			.evaluate((audio) => audio.dispatchEvent(new Event("error")));
		await expect(page.getByRole("alert")).toContainText(
			"Could not play this radio station",
		);
		await page.getByRole("button", { name: "Try again" }).click();
		await expect(
			page.getByRole("button", { name: "Pause", exact: true }),
		).toBeVisible();
	});
	await test.step("Keep the station across navigation", async () => {
		const nav = page.getByRole("navigation", { name: "Main navigation" });
		await nav.getByRole("link", { name: "Library" }).click();
		await page.getByRole("tab", { name: "Collections" }).click();
		await expect(page).toHaveURL(/\/library\?tab=collections$/);
		await expect(
			page.getByRole("heading", { name: "Collections", exact: true }),
		).toBeVisible();
		await expect(
			page.getByRole("button", { name: "Open player for Jazz FM" }),
		).toBeVisible();
	});
});

test("shows station actions in a bottom sheet on mobile", async ({ page }) => {
	await page.setViewportSize({ width: 390, height: 844 });
	const radio = new RadioPage(page);
	await radio.open();
	await radio.create("Jazz FM", "https://example.com/live");
	await radio.openOptions("Jazz FM");
	const sheet = page.getByRole("dialog", { name: "Jazz FM" });
	await expect(sheet).toBeVisible();
	await sheet.getByRole("button", { name: "Edit station" }).click();
	await expect(page.getByRole("dialog", { name: "Edit radio station" })).toBeVisible();
});
