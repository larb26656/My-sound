import { expect, test } from "@playwright/test";
import { CollectionsPage } from "./CollectionsPage";
import { openAuthenticated } from "./openAuthenticated";

test("creates a show in collections", async ({ page }) => {
	const library = new CollectionsPage(page);
	await test.step("Create a show", async () => {
		await openAuthenticated(page, "/collections");
		await expect(page.getByText("No collections yet")).toBeVisible();
		const request = page.waitForRequest(
			(req) =>
				req.method() === "POST" &&
				new URL(req.url()).pathname === "/api/v1/collections",
		);
		await library.createShow("Night stories");
		expect((await request).postDataJSON()).toEqual({
			type: "show",
			name: "Night stories",
			description: null,
		});
		await expect(page.getByText('Show "Night stories" created.')).toBeVisible();
	});
	await test.step("Open the show details", async () => {
		await page.getByRole("link", { name: /Night stories/ }).click();
		await expect(
			page.getByRole("heading", { name: "Night stories" }),
		).toBeVisible();
		await expect(page.getByRole("heading", { name: "About this show", level: 3 })).toHaveCount(0);
		await expect(page.getByRole("heading", { name: "Episodes", level: 3 })).toBeVisible();
		await page.getByRole("button", { name: "Add episodes" }).click();
		await expect(page.getByRole("dialog")).toBeVisible();
		await page.keyboard.press("Escape");
	});
});

test("adds, reorders and removes tracks in an album", async ({ page }) => {
	const library = new CollectionsPage(page);
	await test.step("Create and open an empty album", async () => {
		await openAuthenticated(page, "/collections");
		await library.createAlbum("Aster album");
		await page.getByRole("link", { name: /Aster album/ }).click();
		await expect(page.getByText("No tracks in this album")).toBeVisible();
	});
	await test.step("Add two tracks", async () => {
		const added: unknown[] = [];
		page.on("request", (req) => {
			if (
				req.method() === "POST" &&
				new URL(req.url()).pathname ===
					"/api/v1/collections/collection-1/tracks"
			)
				added.push(req.postDataJSON());
		});
		await library.addCollectionTracks(["First Light", "Evening Sky"]);
		await expect(
			page.getByText('Added 2 tracks to "Aster album".'),
		).toBeVisible();
		expect(added).toEqual([{ track_id: "track-1" }, { track_id: "track-2" }]);
	});
	await test.step("Reorder the tracks", async () => {
		await page.getByRole("button", { name: "Reorder" }).click();
		const reordered = page.waitForRequest(
			(req) =>
				req.method() === "PUT" &&
				new URL(req.url()).pathname ===
					"/api/v1/collections/collection-1/track-order",
		);
		await library.moveCollectionTrackUp("Evening Sky");
		expect((await reordered).postDataJSON()).toEqual({
			track_ids: ["track-2", "track-1"],
		});
		await expect(
			page.getByText('Moved "Evening Sky" to position 1. Order saved.'),
		).toBeVisible();
		await expect(
			page.getByRole("button", { name: /Move .* up/ }).first(),
		).toHaveAttribute("aria-label", "Move Evening Sky up");
		await page.getByRole("button", { name: "Done" }).click();
	});
	await test.step("Remove a track", async () => {
		const removed = page.waitForRequest(
			(req) =>
				req.method() === "DELETE" &&
				new URL(req.url()).pathname ===
					"/api/v1/collections/collection-1/tracks/track-2",
		);
		await library.removeCollectionTrack("Evening Sky");
		await removed;
		await expect(
			page.getByText('Removed "Evening Sky" from "Aster album".'),
		).toBeVisible();
		await expect(
			page.getByRole("button", { name: "Play Evening Sky" }),
		).toHaveCount(0);
	});
});

for (const width of [390, 1024]) {
 test(`collection actions open from the app bar menu at ${width}px`, async ({ page }) => {
  const library = new CollectionsPage(page);
  const action = (name: string) => page.getByRole(width < 768 ? "button" : "menuitem", { name, exact: true });
  await test.step("Create and open a show", async () => {
   await page.setViewportSize({ width, height: 844 });
   await openAuthenticated(page, "/collections");
   await library.createShow("Night stories");
   await page.getByRole("link", { name: /Night stories/ }).click();
  });
  await test.step("Open the edit dialog", async () => {
   await page.getByRole("button", { name: "Collection options" }).click();
   await expect(action("Edit show")).toBeVisible();
   await expect(action("Edit cover")).toBeVisible();
   await expect(action("Delete show")).toBeVisible();
   await action("Edit show").click();
   await expect(page.getByRole("dialog", { name: "Edit show" })).toBeVisible();
   await page.getByRole("button", { name: "Cancel" }).click();
  });
  await test.step("Open the cover dialog", async () => {
   await page.getByRole("button", { name: "Collection options" }).click();
   await action("Edit cover").click();
   await expect(page.getByRole("dialog")).toBeVisible();
   await page.keyboard.press("Escape");
  });
  await test.step("Open the delete dialog", async () => {
   await page.getByRole("button", { name: "Collection options" }).click();
   await action("Delete show").click();
   await expect(page.getByRole("dialog", { name: 'Delete "Night stories"?' })).toBeVisible();
  });
 });
}
