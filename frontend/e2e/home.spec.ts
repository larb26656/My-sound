import { expect, test } from "@playwright/test";
import { HomePage } from "./HomePage";
import { PlaylistPage } from "./PlaylistPage";
import { openAuthenticated } from "./openAuthenticated";

test("home creates a playlist and opens its detail", async ({ page }) => {
	const home = new HomePage(page);
	const playlist = new PlaylistPage(page);
	await test.step("Create a playlist from Home", async () => {
		await openAuthenticated(page, "/");
		await expect(page.getByText("First Light")).toBeVisible();
		const request = page.waitForRequest(
			(req) =>
				req.method() === "POST" &&
				new URL(req.url()).pathname === "/api/v1/playlists",
		);
		await home.createPlaylist("Morning mix");
		expect((await request).postDataJSON()).toEqual({ name: "Morning mix" });
		await expect(page).toHaveURL(/\/playlist\/playlist-1$/);
		await expect(
			page.getByRole("heading", { name: "Morning mix" }),
		).toBeVisible();
		await expect(page.getByText("0 sounds")).toBeVisible();
	});
	await test.step("Add a track to the playlist", async () => {
		const add = page.waitForRequest(
			(req) =>
				req.method() === "POST" &&
				new URL(req.url()).pathname === "/api/v1/playlists/playlist-1/tracks",
		);
		await playlist.addTrack("First Light");
		expect((await add).postDataJSON()).toEqual({ track_id: "track-1" });
		await expect(page.getByText("1 sound")).toBeVisible();
		await expect(
			page.getByRole("button", { name: "Play First Light" }),
		).toBeVisible();
	});
	await test.step("Edit the playlist", async () => {
		const edit = page.waitForRequest(
			(req) =>
				req.method() === "PATCH" &&
				new URL(req.url()).pathname === "/api/v1/playlists/playlist-1",
		);
		await playlist.edit("Evening mix");
		expect((await edit).postDataJSON()).toEqual({
			name: "Evening mix",
			description: "",
		});
		await expect(
			page.getByRole("heading", { name: "Evening mix" }),
		).toBeVisible();
	});
});

test("home shows collections and opens its creation action", async ({ page }) => {
 await page.setViewportSize({ width: 390, height: 844 });
 await openAuthenticated(page, "/");
 await expect(page.getByRole("heading", { name: "Your Collections" })).toBeVisible();
 await expect(page.getByText("No collections yet")).toBeVisible();
 await page.getByRole("button", { name: "Add station" }).click();
 await expect(page.getByRole("dialog", { name: "Add radio station" })).toBeVisible();
 await page.keyboard.press("Escape");
 await page.getByRole("button", { name: "Add album or show" }).click();
 await page.getByLabel("Album name").fill("Home album");
 await page.getByRole("button", { name: "Create album" }).click();
 await expect(page.getByRole("link", { name: /Home album/ })).toBeVisible();
});

test("customizes Home sections and remembers them after reload", async ({ page }) => {
 await page.setViewportSize({ width: 390, height: 844 });
 await openAuthenticated(page, "/");
 await page.getByRole("button", { name: "Customize Home" }).click();
 const sheet = page.getByRole("dialog", { name: "Customize Home" });
 await expect(sheet).toBeVisible();
 const radioHandle = sheet.getByRole("button", { name: "Reorder Radio" });
 const continueHandle = sheet.getByRole("button", { name: "Reorder Continue" });
 await radioHandle.hover();
 const from = await radioHandle.boundingBox();
 const to = await continueHandle.boundingBox();
 if (!from || !to) throw new Error("Missing reorder handles");
 await page.mouse.move(from.x + from.width / 2, from.y + from.height / 2);
 await page.mouse.down();
 await page.mouse.move(to.x + to.width / 2, to.y + to.height / 2, { steps: 5 });
 await page.mouse.up();
 await expect(sheet.locator("[data-section-id]").first()).toHaveAttribute("data-section-id", "radio");
 // dnd-kit keeps a capture-phase click suppressor for 50ms after a drag.
 await page.waitForTimeout(100);
 const radioSwitch = sheet.getByRole("switch", { name: "Show Radio" });
 await radioSwitch.click();
 await expect(radioSwitch).not.toBeChecked();
 const collectionsHandle = sheet.getByRole("button", { name: "Reorder Your Collections" });
 await collectionsHandle.focus();
 await page.keyboard.press("ArrowUp");
 await page.keyboard.press("ArrowUp");
 await expect(sheet.locator("output")).toHaveText("Your Collections moved to position 3 of 5.");
 await sheet.getByRole("button", { name: "Done" }).click();
 await expect(page.getByRole("heading", { name: "Radio", exact: true })).toHaveCount(0);
 await expect(page.locator("main section > div h2[id]")).toHaveText(["Your Collections", "Recent Tracks", "Your Playlists"]);
 await page.reload();
 await expect(page.locator("main section > div h2[id]")).toHaveText(["Your Collections", "Recent Tracks", "Your Playlists"]);
 await page.getByRole("button", { name: "Customize Home" }).click();
 await expect(page.getByRole("switch", { name: "Show Radio" })).not.toBeChecked();
});

test("touch dragging reorders a section without dismissing the sheet", async ({ page }) => {
 await page.setViewportSize({ width: 390, height: 844 });
 await openAuthenticated(page, "/");
 await page.getByRole("button", { name: "Customize Home" }).click();
 const sheet = page.getByRole("dialog", { name: "Customize Home" });
 const fromHandle = sheet.getByRole("button", { name: "Reorder Radio" });
 const toHandle = sheet.getByRole("button", { name: "Reorder Continue" });
 await fromHandle.hover();
 const from = await fromHandle.boundingBox();
 const to = await toHandle.boundingBox();
 if (!from || !to) throw new Error("Missing reorder handles");
 const cdp = await page.context().newCDPSession(page);
 const x = from.x + from.width / 2;
 const startY = from.y + from.height / 2;
 const endY = to.y + to.height / 2;
 await cdp.send("Input.dispatchTouchEvent", { type: "touchStart", touchPoints: [{ x, y: startY }] });
 for (let step = 1; step <= 5; step++) {
  await cdp.send("Input.dispatchTouchEvent", { type: "touchMove", touchPoints: [{ x, y: startY + (endY - startY) * step / 5 }] });
 }
 await cdp.send("Input.dispatchTouchEvent", { type: "touchEnd", touchPoints: [] });
 await expect(sheet).toBeVisible();
 await expect(sheet.locator("[data-section-id]").first()).toHaveAttribute("data-section-id", "radio");
 await page.reload();
 await expect(page.locator("main section > div h2[id]").first()).toHaveText("Radio");
});

test("restores saved Home preferences and includes new sections", async ({ page }) => {
 await page.setViewportSize({ width: 390, height: 844 });
 await page.addInitScript(() => {
 if (!localStorage.getItem("my-sound.home.preferences")) localStorage.setItem("my-sound.home.preferences", JSON.stringify({ state: { preferences: [
  { id: "radio", visible: false },
  { id: "collections", visible: true },
  { id: "radio", visible: true },
  { id: "obsolete", visible: true },
 ] }, version: 0 }));
 });
 await openAuthenticated(page, "/");
 await expect(page.locator("main section > div h2[id]")).toHaveText(["Your Collections", "Recent Tracks", "Your Playlists"]);
 await page.getByRole("button", { name: "Customize Home" }).click();
 await page.getByRole("switch", { name: "Show Radio" }).click();
 await page.getByRole("button", { name: "Done" }).click();
 await page.reload();
 await expect(page.locator("main section > div h2[id]")).toHaveText(["Radio", "Your Collections", "Recent Tracks", "Your Playlists"]);
});

test("home leaves no empty gap when Continue has nothing to resume", async ({
	page,
}) => {
	await page.setViewportSize({ width: 390, height: 844 });
	await openAuthenticated(page, "/");
	await expect(page.getByRole("heading", { name: "Continue" })).toHaveCount(0);
	const recent = page.getByRole("heading", { name: "Recent Tracks" });
	const menu = page.getByRole("button", { name: "Open menu" });
	await expect(recent).toBeVisible();
	await expect(menu).toBeVisible();
	const menuBox = await menu.boundingBox();
	const recentBox = await recent.boundingBox();
	if (!menuBox || !recentBox) throw new Error("Missing Home layout boxes");
	expect(recentBox.y - (menuBox.y + menuBox.height)).toBeLessThan(48);
});
