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
 const edit = page.waitForRequest((req) => req.method() === "PATCH" && new URL(req.url()).pathname === "/api/v1/playlists/playlist-1");
 await library.editPlaylist("Evening mix");
 expect((await edit).postDataJSON()).toEqual({ name: "Evening mix", description: "" });
 await expect(page.getByRole("heading", { name: "Evening mix" })).toBeVisible();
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


test("adds, reorders and removes tracks in an album", async ({ page }) => {
 const library = new LibraryPage(page);
 await library.open("/collections");
 await library.createAlbum("Aster album");
 await page.getByRole("link", { name: /Aster album/ }).click();
 await expect(page.getByText("No tracks in this album")).toBeVisible();
 const added: unknown[] = [];
 page.on("request", (req) => { if (req.method() === "POST" && new URL(req.url()).pathname === "/api/v1/collections/collection-1/tracks") added.push(req.postDataJSON()); });
 await library.addCollectionTracks(["First Light", "Evening Sky"]);
 await expect(page.getByText('Added 2 tracks to "Aster album".')).toBeVisible();
 expect(added).toEqual([{ track_id: "track-1" }, { track_id: "track-2" }]);
 await page.getByRole("button", { name: "Reorder" }).click();
 const reordered = page.waitForRequest((req) => req.method() === "PUT" && new URL(req.url()).pathname === "/api/v1/collections/collection-1/track-order");
 await library.moveCollectionTrackUp("Evening Sky");
 expect((await reordered).postDataJSON()).toEqual({ track_ids: ["track-2", "track-1"] });
 await expect(page.getByText('Moved "Evening Sky" to position 1. Order saved.')).toBeVisible();
 await expect(page.getByRole("button", { name: /Move .* up/ }).first()).toHaveAttribute("aria-label", "Move Evening Sky up");
 await page.getByRole("button", { name: "Done" }).click();
 const removed = page.waitForRequest((req) => req.method() === "DELETE" && new URL(req.url()).pathname === "/api/v1/collections/collection-1/tracks/track-2");
 await library.removeCollectionTrack("Evening Sky");
 await removed;
 await expect(page.getByText('Removed "Evening Sky" from "Aster album".')).toBeVisible();
 await expect(page.getByRole("button", { name: "Play Evening Sky" })).toHaveCount(0);
});

test("mobile navigation shows the active destination and opens the menu", async ({ page }) => {
 await page.setViewportSize({ width: 390, height: 844 });
 const library = new LibraryPage(page);
 await library.open("/");
 const nav = page.getByRole("navigation", { name: "Main navigation" });
 await expect(nav.getByRole("link", { name: "Home" })).toHaveAttribute("aria-current", "page");
 await nav.getByRole("link", { name: "Radio" }).click();
 await expect(page).toHaveURL(/\/radio$/);
 await expect(nav.getByRole("link", { name: "Radio" })).toHaveAttribute("aria-current", "page");
 await expect(page.getByText("No radio stations yet")).toBeVisible();
 await page.getByRole("button", { name: "Open menu" }).click();
 await expect(page.getByRole("dialog", { name: "Navigation menu" })).toBeVisible();
 await page.getByRole("dialog", { name: "Navigation menu" }).getByRole("link", { name: "Settings" }).click();
 await expect(page).toHaveURL(/\/settings$/);
 await expect(page.getByRole("heading", { name: "Settings" })).toBeVisible();
});
