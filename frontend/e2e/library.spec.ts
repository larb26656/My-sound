import { expect, test } from "@playwright/test";
import { LibraryPage } from "./LibraryPage";

test("home creates a playlist and opens its detail", async ({ page }) => {
	const library = new LibraryPage(page);
	await library.open("/");
	await expect(page.getByText("First Light")).toBeVisible();
	const request = page.waitForRequest((req) => req.method() === "POST" && new URL(req.url()).pathname === "/api/v1/playlists");
	await library.createPlaylist("Morning mix");
	expect((await request).postDataJSON()).toEqual({ name: "Morning mix" });
	await expect(page).toHaveURL(/\/playlist\/playlist-1$/);
	await expect(page.getByRole("heading", { name: "Morning mix" })).toBeVisible();
	await expect(page.getByText("0 sounds")).toBeVisible();
	const add = page.waitForRequest((req) => req.method() === "POST" && new URL(req.url()).pathname === "/api/v1/playlists/playlist-1/tracks");
	await library.addTrackToPlaylist("First Light");
	expect((await add).postDataJSON()).toEqual({ track_id: "track-1" });
	await expect(page.getByText("1 sound")).toBeVisible();
	await expect(page.getByRole("button", { name: "Play First Light" })).toBeVisible();
});

test("creates a show in collections", async ({ page }) => {
	const library = new LibraryPage(page);
	await library.open("/collections");
	await expect(page.getByText("No collections yet")).toBeVisible();
	const request = page.waitForRequest((req) => req.method() === "POST" && new URL(req.url()).pathname === "/api/v1/collections");
	await library.createShow("Night stories");
	expect((await request).postDataJSON()).toEqual({ type: "show", name: "Night stories", description: null });
	await expect(page.getByText('Show "Night stories" created.')).toBeVisible();
	await page.getByRole("link", { name: /Night stories/ }).click();
	await expect(page.getByRole("heading", { name: "Night stories" })).toBeVisible();
	await expect(page.getByRole("heading", { name: "Episodes" })).toBeVisible();
});

test("signs in, navigates to settings and signs out", async ({ page }) => {
	await page.goto("/tracks");
	await expect(page).toHaveURL(/\/login$/);
	await page.getByLabel("Username").fill("listener");
	await page.getByLabel("Password").fill("password");
	await page.getByRole("button", { name: "Sign in" }).click();
	await expect(page).toHaveURL(/\/$/);
	await page.getByRole("link", { name: "Settings" }).first().click();
	await expect(page.getByRole("heading", { name: "Settings" })).toBeVisible();
	await page.getByRole("button", { name: "Sign out" }).click();
	await expect(page).toHaveURL(/\/login$/);
});

test("keeps the selected track in the player across navigation", async ({ page }) => {
	await page.addInitScript(() => {
		HTMLMediaElement.prototype.play = function () {
			this.dispatchEvent(new Event("playing"));
			return Promise.resolve();
		};
	});
	const library = new LibraryPage(page);
	await library.open("/tracks");
	await library.playTrack("First Light");
	await expect(page.getByRole("button", { name: "Open player for First Light" })).toBeVisible();
	await page.getByRole("link", { name: "Collections" }).first().click();
	await expect(page).toHaveURL(/\/collections$/);
	await expect(page.getByRole("button", { name: "Open player for First Light" })).toBeVisible();
	await page.getByRole("button", { name: "Open player for First Light" }).click();
	await expect(page.getByText("Now playing")).toBeVisible();
	await page.getByRole("button", { name: "Close player" }).click();
	await expect(page.getByRole("button", { name: "Open player for First Light" })).toBeVisible();
});

test("shows validation and failed sign-in without leaving login", async ({ page }) => {
	await page.goto("/login");
	await page.getByRole("button", { name: "Sign in" }).click();
	await expect(page.getByText("Please enter a username")).toBeVisible();
	await page.getByLabel("Username").fill("listener");
	await page.getByLabel("Password").fill("wrong");
	await page.getByRole("button", { name: "Sign in" }).click();
	await expect(page.getByText("Invalid credentials")).toBeVisible();
	await expect(page).toHaveURL(/\/login$/);
});
