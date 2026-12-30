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
